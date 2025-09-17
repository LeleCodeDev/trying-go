package main

import (
	"fmt"
	"os"
)

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

func newBill(name string) bill {
	b := bill{
		name,
		map[string]float64{},
		0,
	}

	return b
}

func (b *bill) format() string {
	fs := "Bill breakdown: \n"
	total := 0.0

	for k, v := range b.items {
		fs += fmt.Sprintf("%-25v ...$%v \n", k+":", v)
		total += v
	}

	fs += fmt.Sprintf("%-25v ...$%0.2f \n", "tip:", b.tip)

	fs += fmt.Sprintf("%-25v ...$%0.2f", "total:", total+b.tip)

	return fs
}

func (b *bill) addTip(tip float64) {
	b.tip = tip
}

func (b *bill) addItems(name string, price float64) {
	b.items[name] = price
}

func (b *bill) save() {
	data := []byte(b.format())

	if err := os.WriteFile("bills/"+b.name+".txt", data, 0644); err != nil {
		fmt.Println("Error writing file: ", err)
	}

	fmt.Println("Bill saved!")
}
