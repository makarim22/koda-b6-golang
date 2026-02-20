package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"koda-b6-weekly/service"
)

func main () {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("Selamat datang di Mie Gacoan!")
	fmt.Println("\n" + strings.Repeat("=", 50))

	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)
 
	for {
		fmt.Println("selamat datang di menu utama")
		fmt.Println("[1] Lihat Menu")
		fmt.Println("[2] Masukkan keranjang")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
			case "1": 
			 service.DisplayMenu()
	}
}

}