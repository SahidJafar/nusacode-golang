package main

import (
	"os"

	"simple-user-api/tugas"
)

func main() {
	tugas.Tugas3()
	tugas.Tugas4()
	tugas.Tugas5()

	// Tugas #6 (optional): go run main.go serve
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		tugas.Tugas6(":8080")
	}
}
