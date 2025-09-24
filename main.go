package main

import (
	"fmt"
	"time"
) //импортируем пакеты: fmt - для ввода/вывода, time - для работы с временем и датой

func calculate(x, y float64) (float64, float64) {
	return x + y, x - y
}

func calculateAverage(numbers []float64) float64 {
	summ := 0.0
	for _, num := range numbers {
		summ += num
	} //по каждому элементу массива numbers, _ - игнор индекс эл, num - текущее число в массиве
	return summ / float64(len(numbers))
}

func main() {
	fmt.Println("1.Текущее время и дата")
	time := time.Now()
	//Форматируем вывод времени:год,месяц,день,час,минуты,секунды
	fmt.Println("Сейчас:", time.Format("2006-01-02 15:04:05"))

	fmt.Println("\n2. Переменные различных типов")
	var age int = 20
	var height float64 = 165.5
	var name string = "Настя"
	var iswoman bool = true
	fmt.Printf("Возраст: %d, Рост: %.1f, Имя: %s, Студент: %t\n", age, height, name, iswoman)

	fmt.Println("\n3. Краткая форма объявления ")
	a1 := 42
	b1 := 99.99
	c1 := "Привет!"
	isActive := true
	fmt.Printf("Число: %d, Цена: %.2f, Сообщение: %s, Активно: %t\n", a1, b1, c1, isActive)

	fmt.Println("\n4. Арифметические операции ")
	a, b := 15, 4
	fmt.Printf("%d + %d = %d\n", a, b, a+b)
	fmt.Printf("%d - %d = %d\n", a, b, a-b)
	fmt.Printf("%d * %d = %d\n", a, b, a*b)
	fmt.Printf("%d / %d = %d\n", a, b, a/b)
	fmt.Printf("%d %% %d = %d\n", a, b, a%b)

	fmt.Println("\n5. Сумма и разность чисел с плавающей запятой")
	x, y := 10.5, 5.2
	sum, diff := calculate(x, y)
	fmt.Printf("%.1f + %.1f = %.1f\n", x, y, sum)
	fmt.Printf("%.1f - %.1f = %.1f\n", x, y, diff)

	fmt.Println("\n6. Среднее значение трех чисел ")
	nums := []float64{10.0, 20.0, 30.0}
	average := calculateAverage(nums)
	fmt.Printf("Среднее чисел %v = %.2f\n", nums, average)
}
