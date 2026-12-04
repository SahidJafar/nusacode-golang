package tugas

import "fmt"

type User struct {
	Nama    string `json:"nama"`
	Alamat  string `json:"alamat"`
	Email   string `json:"email"`
	Telepon string `json:"telepon"`
	Gender  string `json:"gender"`
}

// users adalah data user (in-memory).
var users = []User{
	{Nama: "Andi", Alamat: "Bandung", Email: "andi@mail.com", Telepon: "081111111111", Gender: "L"},
	{Nama: "Budi", Alamat: "Jakarta", Email: "budi@mail.com", Telepon: "082222222222", Gender: "L"},
	{Nama: "Citra", Alamat: "Surabaya", Email: "citra@mail.com", Telepon: "083333333333", Gender: "P"},
}

// GetName mengembalikan nama user.
func (u User) GetName() string {
	return u.Nama
}

// AddPushData menambahkan user ke slice users dan mengembalikan pesan.
func (u User) AddPushData() string {
	users = append(users, u)
	return fmt.Sprintf("user %s berhasil ditambahkan (total: %d)", u.Nama, len(users))
}

// ChangeEmail mengubah email user (pointer receiver agar perubahan tersimpan).
func (u *User) ChangeEmail(email string) {
	u.Email = email
}

// Tugas5 – Struct dan Method
func Tugas5() {
	fmt.Println("\n=== Tugas #5 ===")

	u := User{Nama: "Dewi", Alamat: "Bogor", Email: "dewi@mail.com", Telepon: "084444444444", Gender: "P"}
	fmt.Println("nama:", u.GetName())
	u.ChangeEmail("dewi.baru@mail.com")
	fmt.Println("email baru:", u.Email)
	fmt.Println(u.AddPushData())
}
