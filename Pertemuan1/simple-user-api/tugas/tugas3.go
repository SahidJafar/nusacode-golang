package tugas

import "fmt"

// Tugas3 – Variable, Tipe Data, Conditional, dan Loop
func Tugas3() {
	fmt.Println("=== Tugas #3 ===")

	data := []string{"Andi", "Budi", "Citra", "Dewi"}
	for i, ls := range data {
		fmt.Printf("%d. %s\n", i+1, ls)
	}

	status := "active"
	if status == "active" {
		fmt.Println("status: user aktif")
	} else {
		fmt.Println("status: user tidak aktif")
	}

	var umur int = 20
	switch {
	case umur < 17:
		fmt.Println("kategori: remaja")
	case umur < 60:
		fmt.Println("kategori: dewasa")
	default:
		fmt.Println("kategori: lansia")
	}
}
