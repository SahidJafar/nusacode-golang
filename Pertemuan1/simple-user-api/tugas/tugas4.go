package tugas

import (
	"errors"
	"fmt"
	"strings"
)

// findUser mencari user berdasarkan nama.
func findUser(name string) (string, error) {
	for _, u := range users {
		if strings.EqualFold(u.Nama, name) {
			return u.Nama, nil
		}
	}
	return "", errors.New("user not found")
}

// Tugas4 – Function dan Error Handling
func Tugas4() {
	fmt.Println("\n=== Tugas #4 ===")

	user, err := findUser("Budi")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(user)

	user, err = findUser("Eko")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(user)
}
