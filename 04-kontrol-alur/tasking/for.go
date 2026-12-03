package main

import "fmt"

func main() {
	counter := 4

	for counter <= 9 {
		if counter  == 5 {
			break
		}
		fmt.Println("Looping data berikut", counter)
		counter++
	}

	if counter > 54 {
		fmt.Println("Sisa 1")
	} else {
		fmt.Println("Sisa 0")
	}

}
