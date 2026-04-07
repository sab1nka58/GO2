package main

import "fmt"

func main() {
	var n int64
	var service int64
	var nasiya int64

	fmt.Println("Введите сумму оплаты: ")
	fmt.Scan(&n)

	if n >= 2000 {
		service = (n * 22) / 1000
	} else {
		service = 0
	}
	nasiya = n / 1000
	fmt.Println("Кешбэк за сервисы (2.2%):", service, "сум")
	fmt.Println("Кешбэк за рассрочку (0.1%): ", nasiya, "cум")
}
