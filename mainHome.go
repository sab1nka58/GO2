package main

import "fmt"

func main() {

	var n int64
	var azo int64 = 1_000_000
	var paidPart int64
	user := true
	var commission int64

	fmt.Println("введите сумму перевода: ")
	fmt.Scan(&n)

	if user && n > azo {
		paidPart = n - azo
	} else if user {
		paidPart = 0
	} else {
		paidPart = n
	}
	commission = (paidPart * 45) / 10000
	fmt.Println("Сумма перевода:", n, "сум")
	fmt.Println("Бесплатно (Аъзо):", azo, "сум")
	fmt.Println("Платная часть: ", paidPart, "сум")
	fmt.Println("Комиссия:  ", commission, "сум")
	fmt.Println("Итого спишется ", n+commission, "сум")

}
