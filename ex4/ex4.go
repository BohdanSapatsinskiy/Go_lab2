package main

import "fmt"

func main() {
	fmt.Println("Мінімум:", FindMin(3, 7, 1))
	fmt.Println("Середнє:", FindAvg(3, 7, 1))

	x, err := FindRes(2, 4)
	if err != nil {
		fmt.Println("Помилка:", err)
	} else {
		fmt.Println("Розв’язок рівняння:", x)
	}
}