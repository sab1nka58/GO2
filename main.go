package main

import "fmt"

func main() {
	var a int = 258
	var b int8 = 127
	c := 2_005_568_810
	var d string = "Hello, Alif"
	var e bool = true
	var f uint = 1_00_000_000
	var flo float64 = 10.25

	println(a, b, c, d, e, f, flo)

	//Задание 2: Операторы
	//Объяви два числа и выполни все 5 операций: + - * / %
	var num1 int8
	var num2 int8
	var answer int8
	var operations string
	var result bool

	fmt.Println("Введите num1=")
	fmt.Scan(&num1)

	fmt.Println("Введите num2=")
	fmt.Scan(&num2)

	fmt.Println("Введите команду '+' '-' '*' '/' '%'")
	fmt.Scan(&operations)

	switch operations {
	case "+":
		answer = num1 + num2
	case "-":
		answer = num1 - num2
	case "*":
		answer = num1 * num2
	case "/":
		answer = num1 / num2
	case "%":
		answer = num1 % num2

	}

	println(answer)
	//	Сравни их используя все 6 операторов: == != < > <= >=
	// Сохрани результат сравнения в переменную типа bool и выведи её
	var com string

	fmt.Println("Введите команду\n eq-'num1 == num2'\n neq-'num1 != num2'\n less-'num1 < num2'\n greater-'num1 > num2'\n le-'num1 <= num2'\n ge-'num1 меньше равен ли num2'\n")

	fmt.Scan(&com)

	switch com {
	case "eq":
		result = num1 == num2
	case "neq":
		result = num1 != num2
	case "less":
		result = num1 < num2
	case "greater":
		result = num1 > num2
	case "ge":
		result = num1 >= num2
	case "le":
		result = num1 <= num2
	}

	fmt.Println(result)
}
