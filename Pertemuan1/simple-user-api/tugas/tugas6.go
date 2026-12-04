package tugas

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Tugas6 (optional) – HTTP server sederhana.
func Tugas6(addr string) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, users)
	})

	mux.HandleFunc("GET /users/{name}", func(w http.ResponseWriter, r *http.Request) {
		name, err := findUser(r.PathValue("name"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		for _, u := range users {
			if u.Nama == name {
				writeJSON(w, http.StatusOK, u)
				return
			}
		}
	})

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil || u.Nama == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"message": u.AddPushData()})
	})

	fmt.Println("\nserver jalan di http://localhost" + addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Println("error:", err)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
