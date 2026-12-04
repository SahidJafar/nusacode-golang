package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// =====================================================================
// Model
// =====================================================================

// Product adalah data yang dikelola oleh API.
type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

// ProductInput adalah body request untuk POST dan PUT.
type ProductInput struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

// Response adalah format standar seluruh response JSON.
type Response struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    any               `json:"data,omitempty"`
	Meta    *Meta             `json:"meta,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// Meta berisi informasi pagination.
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// =====================================================================
// Penyimpanan in-memory ([]Product)
// =====================================================================

var (
	products = []Product{
		{ID: 1, Name: "Laptop Asus", Category: "elektronik", Price: 8500000, Stock: 10},
		{ID: 2, Name: "Mouse Logitech", Category: "elektronik", Price: 150000, Stock: 50},
		{ID: 3, Name: "Kopi Arabika", Category: "makanan", Price: 75000, Stock: 100},
		{ID: 4, Name: "Buku Golang", Category: "buku", Price: 120000, Stock: 25},
		{ID: 5, Name: "Keyboard Mechanical", Category: "elektronik", Price: 650000, Stock: 15},
	}
	nextID = 6
	mu     sync.RWMutex // melindungi products & nextID dari akses bersamaan
)

// findIndexByID mengembalikan index product di slice, atau -1 jika tidak ada.
// Pemanggil wajib memegang lock.
func findIndexByID(id int) int {
	for i, p := range products {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// =====================================================================
// Helper response & error
// =====================================================================

func writeJSON(w http.ResponseWriter, status int, body Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("gagal encode response: %v", err)
	}
}

func writeSuccess(w http.ResponseWriter, status int, message string, data any, meta *Meta) {
	writeJSON(w, status, Response{Success: true, Message: message, Data: data, Meta: meta})
}

func writeError(w http.ResponseWriter, status int, message string, errs map[string]string) {
	writeJSON(w, status, Response{Success: false, Message: message, Errors: errs})
}

// parseID mengambil {id} dari path dan memastikan berupa angka positif.
func parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("id harus berupa angka positif")
	}
	return id, nil
}

// decodeJSON membaca body request ke dst dengan pesan error yang jelas.
func decodeJSON(r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		return errors.New("Content-Type harus application/json")
	}

	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // batas 1 MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.Is(err, io.EOF):
			return errors.New("body request tidak boleh kosong")
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("format JSON tidak valid (body terpotong)")
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("format JSON tidak valid (posisi %d)", syntaxErr.Offset)
		case errors.As(err, &typeErr):
			return fmt.Errorf("field '%s' harus bertipe %s", typeErr.Field, jsonTypeName(typeErr.Type.Kind().String()))
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			return fmt.Errorf("field tidak dikenal: %s", strings.TrimPrefix(err.Error(), "json: unknown field "))
		default:
			return fmt.Errorf("body request tidak valid: %v", err)
		}
	}
	if dec.More() {
		return errors.New("body hanya boleh berisi satu objek JSON")
	}
	return nil
}

// jsonTypeName menerjemahkan nama tipe Go ke nama tipe JSON.
func jsonTypeName(kind string) string {
	switch {
	case strings.HasPrefix(kind, "int"), strings.HasPrefix(kind, "uint"), strings.HasPrefix(kind, "float"):
		return "number"
	case kind == "string":
		return "string"
	case kind == "bool":
		return "boolean"
	default:
		return kind
	}
}

// =====================================================================
// Validasi
// =====================================================================

func validateProduct(in *ProductInput) map[string]string {
	errs := map[string]string{}

	in.Name = strings.TrimSpace(in.Name)
	in.Category = strings.ToLower(strings.TrimSpace(in.Category))

	switch {
	case in.Name == "":
		errs["name"] = "name wajib diisi"
	case len(in.Name) < 3:
		errs["name"] = "name minimal 3 karakter"
	case len(in.Name) > 100:
		errs["name"] = "name maksimal 100 karakter"
	}

	if in.Price <= 0 {
		errs["price"] = "price harus lebih besar dari 0"
	}

	if in.Stock < 0 {
		errs["stock"] = "stock tidak boleh negatif"
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

// =====================================================================
// Handlers
// =====================================================================

// GET /products?name=&category=&min_price=&max_price=&page=&limit=
func getProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// --- parse query parameter ---
	queryErrs := map[string]string{}

	parseFloat := func(key string) (float64, bool) {
		v := q.Get(key)
		if v == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 {
			queryErrs[key] = key + " harus berupa angka >= 0"
			return 0, false
		}
		return f, true
	}
	parseInt := func(key string, def, max int) int {
		v := q.Get(key)
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > max {
			queryErrs[key] = fmt.Sprintf("%s harus berupa angka 1 - %d", key, max)
			return def
		}
		return n
	}

	name := strings.ToLower(strings.TrimSpace(q.Get("name")))
	category := strings.ToLower(strings.TrimSpace(q.Get("category")))
	minPrice, hasMin := parseFloat("min_price")
	maxPrice, hasMax := parseFloat("max_price")
	page := parseInt("page", 1, 1_000_000)
	limit := parseInt("limit", 10, 100)

	if hasMin && hasMax && minPrice > maxPrice {
		queryErrs["min_price"] = "min_price tidak boleh lebih besar dari max_price"
	}
	if len(queryErrs) > 0 {
		writeError(w, http.StatusBadRequest, "query parameter tidak valid", queryErrs)
		return
	}

	// --- filtering ---
	mu.RLock()
	filtered := make([]Product, 0, len(products))
	for _, p := range products {
		if name != "" && !strings.Contains(strings.ToLower(p.Name), name) {
			continue
		}
		if category != "" && p.Category != category {
			continue
		}
		if hasMin && p.Price < minPrice {
			continue
		}
		if hasMax && p.Price > maxPrice {
			continue
		}
		filtered = append(filtered, p)
	}
	mu.RUnlock()

	// --- pagination ---
	total := len(filtered)
	totalPages := (total + limit - 1) / limit
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	meta := &Meta{Page: page, Limit: limit, TotalItems: total, TotalPages: totalPages}
	writeSuccess(w, http.StatusOK, "berhasil mengambil data product", filtered[start:end], meta)
}

// GET /products/{id}
func getProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	idx := findIndexByID(id)
	if idx == -1 {
		writeError(w, http.StatusNotFound, fmt.Sprintf("product dengan id %d tidak ditemukan", id), nil)
		return
	}
	writeSuccess(w, http.StatusOK, "berhasil mengambil product", products[idx], nil)
}

// POST /products
func createProduct(w http.ResponseWriter, r *http.Request) {
	var in ProductInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if errs := validateProduct(&in); errs != nil {
		writeError(w, http.StatusUnprocessableEntity, "validasi gagal", errs)
		return
	}

	mu.Lock()
	p := Product{ID: nextID, Name: in.Name, Category: in.Category, Price: in.Price, Stock: in.Stock}
	products = append(products, p)
	nextID++
	mu.Unlock()

	w.Header().Set("Location", fmt.Sprintf("/products/%d", p.ID))
	writeSuccess(w, http.StatusCreated, "product berhasil dibuat", p, nil)
}

// PUT /products/{id}
func updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var in ProductInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if errs := validateProduct(&in); errs != nil {
		writeError(w, http.StatusUnprocessableEntity, "validasi gagal", errs)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	idx := findIndexByID(id)
	if idx == -1 {
		writeError(w, http.StatusNotFound, fmt.Sprintf("product dengan id %d tidak ditemukan", id), nil)
		return
	}
	products[idx] = Product{ID: id, Name: in.Name, Category: in.Category, Price: in.Price, Stock: in.Stock}
	writeSuccess(w, http.StatusOK, "product berhasil diperbarui", products[idx], nil)
}

// DELETE /products/{id}
func deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	idx := findIndexByID(id)
	if idx == -1 {
		writeError(w, http.StatusNotFound, fmt.Sprintf("product dengan id %d tidak ditemukan", id), nil)
		return
	}
	deleted := products[idx]
	products = append(products[:idx], products[idx+1:]...)
	writeSuccess(w, http.StatusOK, "product berhasil dihapus", deleted, nil)
}

// =====================================================================
// Middleware
// =====================================================================

// statusRecorder menyimpan status code untuk logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// jsonFallbackWriter mengubah response 404/405 bawaan ServeMux (plain text)
// menjadi JSON. Response dari handler kita sudah JSON, jadi tidak diubah.
type jsonFallbackWriter struct {
	http.ResponseWriter
	r           *http.Request
	intercepted bool
}

func (j *jsonFallbackWriter) WriteHeader(code int) {
	isJSON := strings.HasPrefix(j.Header().Get("Content-Type"), "application/json")
	if !isJSON && (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) {
		j.intercepted = true
		msg := fmt.Sprintf("route %s %s tidak ditemukan", j.r.Method, j.r.URL.Path)
		if code == http.StatusMethodNotAllowed {
			msg = fmt.Sprintf("method %s tidak diizinkan untuk %s", j.r.Method, j.r.URL.Path)
		}
		j.Header().Del("X-Content-Type-Options")
		j.Header().Set("Content-Type", "application/json")
		j.ResponseWriter.WriteHeader(code)
		_ = json.NewEncoder(j.ResponseWriter).Encode(Response{Success: false, Message: msg})
		return
	}
	j.ResponseWriter.WriteHeader(code)
}

func (j *jsonFallbackWriter) Write(b []byte) (int, error) {
	if j.intercepted {
		return len(b), nil // buang body plain text bawaan
	}
	return j.ResponseWriter.Write(b)
}

// withMiddleware: recover panic -> JSON 500, 404/405 JSON, dan logging request.
func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v", err)
				writeError(rec, http.StatusInternalServerError, "terjadi kesalahan pada server", nil)
			}
			log.Printf("%s %s -> %d (%s)", r.Method, r.URL.RequestURI(), rec.status, time.Since(start))
		}()

		next.ServeHTTP(&jsonFallbackWriter{ResponseWriter: rec, r: r}, r)
	})
}

// =====================================================================
// Main
// =====================================================================

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /products", getProducts)
	mux.HandleFunc("GET /products/{id}", getProductByID)
	mux.HandleFunc("POST /products", createProduct)
	mux.HandleFunc("PUT /products/{id}", updateProduct)
	mux.HandleFunc("DELETE /products/{id}", deleteProduct)

	addr := ":8080"
	log.Printf("Server berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, withMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
