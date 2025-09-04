package main

import "fmt"

type TinyMarket struct {
	category map[string]int
}

func (t TinyMarket) IncomeCalculate() int {
	total := 0
	for _, v := range t.category {
		total += v
	}
	return total
}

func (t TinyMarket) Print() {
	for k, v := range t.category {
		fmt.Printf("%s:  $%d\n", k, v)
	}
}

func main() {
	// Stage 1
	fmt.Println("--------------------Stage 1------------------")
	fmt.Println("REVENUE:")
	fmt.Println("Product sales: $4500")

	fmt.Println()
	fmt.Println("EXPENSES:")
	fmt.Println("Rent: $1500")
	fmt.Println("Utilities: $500")
	fmt.Println("Salaries: $1200")

	// Stage 2
	fmt.Println("--------------------Stage 2------------------")

	categoryMap := map[string]int{
		"bubblegum":     202,
		"toffee":        118,
		"iceCream":      2250,
		"milkChocolate": 1680,
		"doughnut":      1075,
		"pancake":       80,
	}

	myShop := TinyMarket{category: categoryMap}

	fmt.Println("Earned amount:")
	myShop.Print()
	revenue := myShop.IncomeCalculate()
	fmt.Printf("Income: $%d\n", revenue)

	// Stage 3
	fmt.Println("--------------------Stage 3------------------")
	var staff int
	fmt.Printf("Staff expenses: ")
	fmt.Scanf("%d", &staff)

	var other int
	fmt.Printf("Other expenses: ")
	fmt.Scanf("%d", &other)

	net := revenue - staff - other
	fmt.Printf("Net income: $%d\n", net)
}
