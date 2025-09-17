package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	input = strings.TrimSpace(input)

	return input, err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)

	name, _ := getInput("Create a new bill name: ", reader)

	b := newBill(name)
	fmt.Println("Created the bill -", b.name)

	return b
}

func printOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)

	running := true
	for running {

		opt, _ := getInput("Choose option (a - add item, s - save bill, t - add tip): ", reader)

		switch opt {
		case "a":
			name, _ := getInput("Item name: ", reader)
			price, _ := getInput("Item price: ", reader)

			p, err := strconv.ParseFloat(price, 64)
			if err != nil {
				fmt.Println("Price must be a number!")
				fmt.Println("")
				continue
			}

			b.addItems(name, p)
			fmt.Println("Added item -", name, p)
			fmt.Println("")
		case "t":
			tip, _ := getInput("Enter a tip amount ($): ", reader)

			t, err := strconv.ParseFloat(tip, 64)
			if err != nil {
				fmt.Println("Price must be a number!")
				fmt.Println("")
				continue
			}

			b.addTip(t)
			fmt.Println("Added tip -", tip)
			fmt.Println("")
		case "s":
			b.save()
			fmt.Println("You have saved the bill")
			fmt.Println("")

			running = false
		default:
			fmt.Println("That was not a valid option...")
			fmt.Println("")
		}
	}
}

func main() {
	myBill := createBill()
	printOptions(myBill)
}
