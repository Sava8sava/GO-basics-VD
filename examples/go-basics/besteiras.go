//go:build ignore

package main

import "fmt"

func main() {
	//lingaugem statica e fortemente tipada
	var a int16 = 32767

	var b float32 = 67.69

	var c = b + float32(a)
	fmt.Println(c)

	fmt.Print(2 % 4)

	var myString string = "teste"
	fmt.Println(myString)

	// declarações curtas e inferencia de tipo
	d := 67 //go sabe que d é um int e associa a ele o numero 67
	e := "string da silva"
	fmt.Println(d, e)

	//for loops
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	sum := 1

	//go não tem while apenas for, mas pode tirar as duas outras partes incluindo as semicolunas
	for sum < 1000 {
		sum += sum
	}

	fmt.Println(sum)
	//laço infinito for{}

	if sum > 0 {
		fmt.Println("garoto if")
	} else {
		fmt.Println("string da silva")
	}
}
