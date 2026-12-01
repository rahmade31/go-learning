package main

import "fmt"

func main() {
	counter := 4

	for counter <= 9 {
		fmt.Println("Looping data berikut", counter)
		counter++
	}

	if counter > 54 {
		fmt.Println("Sisa 1")
	} else {
		fmt.Println("Sisa 0")
	}
cd
}
