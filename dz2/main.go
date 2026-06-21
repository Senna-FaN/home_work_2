package main

import "fmt"

func main() {
	var a, b float64
	fmt.Print("Введите первое число: ")
	fmt.Scan(&a)
	fmt.Print("Введите второе число: ")
	fmt.Scan(&b)

	fmt.Println("Сумма =", a+b)
}
