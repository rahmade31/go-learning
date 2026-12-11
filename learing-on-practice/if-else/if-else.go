package main

import "fmt"

func main() {
	// --- switch ---
	hari := "Minggu"
	switch hari {
	case "Senin":
		fmt.Println("Awal pekan")
	case "Sabtu", "Minggu":
		fmt.Println("Akhir pekan")
	default:
		fmt.Println("Hari biasa")
	}

	// --- switch ---
	hari := "Minggu"
	switch hari {
	case "Senin":
		fmt.Println("Awal pekan")
	case "Sabtu", "Minggu":
		fmt.Println("Akhir pekan")
	default:
		fmt.Println("Hari biasa")
	}
}
