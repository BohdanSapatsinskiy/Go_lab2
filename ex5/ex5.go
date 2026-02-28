package main

import (
	"fmt"
	myMath "ex5/math"
)

func main() {
	fmt.Println("Мінімум:", myMath.FindMin(3, 7, 1))
	fmt.Println("Середнє:", myMath.FindAvg(3, 7, 1))

	x, err := myMath.FindRes(2, 4)
	if err != nil {
		fmt.Println("Помилка:", err)
	} else {
		fmt.Println("Розв’язок рівняння:", x)
	}
}