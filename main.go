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
		fmt.Println("[2] Tambah Item ke keranjang: Masukkan Id Product")
		fmt.Println("[3] Lihat Keranjang")
		fmt.Println("[4] Hapus item dari keranjang: Masukkan Id product")
		fmt.Println("[5] Checkout product")

		

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
			case "1": 
			restaurant.DisplayMenu()
		    case "2":
            restaurant.DisplayMenu()
			fmt.Println("Pilih product: masukkan id")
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

			case "4":
			
			fmt.Println("hapus item dari keranjang")
			fmt.Println("masukkan nomor barang yang ingin dihapus")

			idNum , _ := reader.ReadString('\n')
			idNum = strings.TrimSpace(idNum)
			id, err := strconv.Atoi(idNum)
	        if err != nil{
				currentOrder.RemoveItem(id-1)
			}
			fmt.Println("berhasil menghapus item!")
		    case "5":
				if len(currentOrder.Items) < 1 {
					fmt.Println("keranjang belanja Anda kosong!")
					break
				}

			currentOrder.DisplayCart()
			fmt.Println("lanjutkan checkout? {ya/tidak}")

			confirm, _ := reader.ReadString('\n')
			confirm = strings.TrimSpace(confirm)

			if confirm == "YA" || confirm == "ya"{
               resultChan := make(chan string)

			   go restaurant.ProcessOrder(currentOrder, resultChan)

			   result := <- resultChan
			   fmt.Println(result)

			   currentOrder = service.Order{Items: []service.CartItem{}}
			}

	}

}

}