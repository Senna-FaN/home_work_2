package main

import "fmt"

func main() {

	number := 20

	number += 5

	number *= 10

	number /= 8

	number++
	number--

	text := "hello"
	text += " world"

	fmt.Println("общая входящая сумма:", number)
	fmt.Println("text:", text)

}
