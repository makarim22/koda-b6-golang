package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"koda-b6-weekly/service"
)

func main () {

	restaurant := &service.Restaurant{
		OrderChan : make(chan service.Order),
	}

	restaurant.InitMenu()
	var currentOrder service.Order
	currentOrder.Items = []service.CartItem{}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("Selamat datang di Mie Gacoan!")
	fmt.Println("\n" + strings.Repeat("=", 50)) 
 
	for {
		fmt.Println("selamat datang di menu utama")
		fmt.Println("[1] Lihat Menu")
		fmt.Println("[2] Masukkan Id Product")
		fmt.Println("[3] ")
		

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
			case "1": 
			restaurant.DisplayMenu()
		    case "2":
            restaurant.DisplayMenu()
			fmt.Println("masukkan ke keranjang")
			idStr, err := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, err := strconv.Atoi(idStr)
			if err != nil || id < 1 || id > len(restaurant.Menu){
				fmt.Println("menu tidak valid")
				break
			}
			fmt.Println("masukkan jumlah: ")
			qtyStr, _ := reader.ReadString('\n')
			qtyStr = strings.TrimSpace(qtyStr)
			qty, err := strconv.Atoi(qtyStr)

			if err != nil || qty < 1 {
				fmt.Println("jumlah tidak valid!")
				break
			}
			currentOrder.AddItem(restaurant.Menu[id-1], qty)
			case "3":
	        currentOrder.DisplayCart()
	}

}

}