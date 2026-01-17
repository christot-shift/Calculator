package main

import (
	"fmt"
)

const (
	sum = "+"
	sub = "-"
	mul = "*"
	div = "/"
	rem = "%"
)

func main() {
	var a, b float32
	var c string
	fmt.Print("Калькулятор для подсчета чисел в терминале: ")
	for {
		fmt.Println("Введите первое число: ")
		fmt.Scan(&a)

		fmt.Println("Введите операцию на числом (+, -, *, /, %) или введите Q для окончания работы: ")
		fmt.Scan(&c)

		if string(c) == "Q" {
			fmt.Println("Завершение работы ...")
			break
		}
		fmt.Println("Введите второе число: ")
		fmt.Scan(&b)

		switch c {
		case sum:
			fmt.Println("Ответ:", a+b)
		case sub:
			fmt.Println("Ответ:", a-b)
		case mul:
			fmt.Println("Ответ:", a*b)
		case div:
			if b != 0 {
				fmt.Println("Ответ:", a/b)
			} else {
				fmt.Println("Делить на ноль нельзя!")
			}
		case rem:
			fmt.Println("Ответ:", int(a)%int(b))
		default:
			fmt.Println("Неверная операция, повторите еще раз")

		}
	}
}
