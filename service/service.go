package service 

import (
	"time"
	"fmt"
	"strings"
)

type MenuItem struct {
	ID    int
	Name  string
	Price float64
}

type CartItem struct {
	MenuItem MenuItem
	Qty      int
}

type Order struct {
	Items     []CartItem
	Total     float64
	OrderID   string
	Status    string
	Timestamp time.Time
}

type Restaurant struct {
	Menu      []MenuItem
	Orders    []Order
	OrderChan chan Order
}

func (r *Restaurant) InitMenu() {
	r.Menu = []MenuItem{
		{ID: 1, Name: "Mie Hompimpa", Price: 15000},
		{ID: 2, Name: "Mie Suit", Price: 16000},
		{ID: 3, Name: "Mie Gacoan", Price: 19000},
		{ID: 4, Name: "Lumpia Udang", Price: 14000},
		{ID: 5, Name: "Udang Keju", Price: 17500},
		{ID: 6, Name: "Pangsit Goreng", Price: 10000},
		{ID: 7, Name: "Es Gobak Sodor", Price: 14000},
		{ID: 8, Name: "Thai Tea", Price: 10500},
		{ID: 9, Name: "Lemon Tea", Price: 7500},
		{ID: 10, Name: "Thai Green Tea", Price: 12500},
	}
}

func (r *Restaurant) DisplayMenu(){
fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("  Daftar Menu")
	fmt.Println(strings.Repeat("=", 50))
	for _, item := range r.Menu {
		fmt.Printf("[%d] %-20s Rp %.0f\n", item.ID, item.Name, item.Price)
	}
	fmt.Println(strings.Repeat("=", 50))
}

func (o *Order) AddItem(item MenuItem, qty int ){
	fmt.Println("\n" + strings.Repeat("=", 50))

	for i, cartItem := range o.Items {
		if cartItem.MenuItem.ID == item.ID{
			o.Items[i].Qty += qty
			fmt.Printf("%s ditambah %d (Total: %d)\n", item.Name, qty, o.Items[i].Qty)
			return
		}
	}
	o.Items = append(o.Items, CartItem{MenuItem: item, Qty: qty})
	fmt.Printf(" %s ditambahkan ke keranjang (%d)\n", item.Name, qty)
}


