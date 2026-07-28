package bill

import (
	"fmt"
	"os"
)

type Bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// make new bill
func NewBill(name string) Bill {
	return Bill{
		name:  name,
		items: make(map[string]float64),
		// items: map[string]float64{
		// 	"tea":    3.0,
		// 	"coffee": 5.0,
		// 	"salad":  10.0,
		// },
		tip: 0,
	}
}

// format the bill
func (b *Bill) Format() string {
	fs := "Bill breakdown\n"
	fs += "----------------\n"
	var total float64 = 0

	for item, price := range b.items {
		fs += fmt.Sprintf("%-20v ---- $%.2f\n", item, price)
		total += price
	}

	fs += fmt.Sprintf("%-20v ---- $%.2f\n", "tip", b.tip)
	fs += fmt.Sprintf("%-20v ---- $%.2f\n", "total", total+b.tip)
	return fs
}

// add item
func (b *Bill) AddItem(name string, price float64) {
	b.items[name] = price
}

// add tip
func (b *Bill) AddTip(tip float64) {
	b.tip += tip
}

// save bill in bills folder
func (b *Bill) Save() string {
	// create folder bills
	_ = os.Mkdir("bills", 0755)

	data := []byte(b.Format())

	file, err := os.Create("bills/" + b.name + ".txt")
	if err != nil {
		return "could not create file"
	}

	_, err = file.Write(data)
	if err != nil {
		return "could not write file"
	}

	err = file.Close()
	if err != nil {
		return "could not close file"
	}

	return "bill saved"
}
