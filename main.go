package main

import "fmt"

func main() {
	var e float64

	fmt.Print("Введите сумму в EUR: ")
	fmt.Scanln(&e)

	eur := 14079.98

	uzs := e * eur

	fmt.Println("Сумма в UZS:", uzs)

	//  ДОП ЗАДАНИЕ

	var c float64
	fmt.Print("Введите сумму ")
	fmt.Scanln(&c)
	var cur string
	fmt.Print("Введите Валюту: USD/EUR/RUB ")
	fmt.Scanln(&cur)

	var uzc float64

	if cur == "USD" || cur == "usd" {
		uzc = c * 12142.10
	} else if cur == "EUR" || cur == "eur" {
		uzc = c * 14079.98
	} else if cur == "RUB" || cur == "rub" {
		uzc = c * 150.53
	} else {
		fmt.Println("Неизвестная валюта")
		return
	}
	fmt.Printf("Сумма в UZS: %.2f\n", uzc)

}
