package main

import (
	"bufio"
	"fmt"
	"go-tut/bill"
	"os"
	"strconv"
	"strings"
)

// promt input
func getInput(r *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	return strings.TrimSpace(input), err
}

// create bill
func createBill() bill.Bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput(reader, "Enter a new bill name: ")
	b := bill.NewBill(name)
	fmt.Println("Created the bill - ", name)
	return b
}

// prompt options
func promptOptions(b bill.Bill) {
	reader := bufio.NewReader(os.Stdin)
	option, _ := getInput(reader, "Choose an option: (a - add item, t - add tip, s - save bill): ")
	fmt.Println(option)
	switch option {
	case "a":
		name, _ := getInput(reader, "Enter the item name: ")
		price, _ := getInput(reader, "Enter the item price: ")
		priceFloat, err := strconv.ParseFloat(strings.TrimSpace(price), 64)
		if err != nil {
			fmt.Println("Invalid price")
			return
		}
		b.AddItem(name, priceFloat)
		fmt.Println("Added item:", name, price)
		promptOptions(b)
	case "t":
		tipAmount, _ := getInput(reader, "Enter the tip amount: ")
		tipFloat, err := strconv.ParseFloat(strings.TrimSpace(tipAmount), 64)
		if err != nil {
			fmt.Println("Invalid tip amount")
			return
		}
		b.AddTip(tipFloat)
		fmt.Println("Added tip:", tipFloat)
		promptOptions(b)
	case "s":
		// save bill
		b.Save()
		fmt.Println("You chose to save the bill", b)
	default:
		fmt.Println("Invalid option")
		promptOptions(b)
	}
}

func main() {
	mybill := createBill()
	fmt.Println(mybill)
	promptOptions(mybill)
}
