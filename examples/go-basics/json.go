package main

import (
	"encoding/json"
	"fmt"
)

type Requisition struct {
	Title string
	Body  string
}

func main() {
	r := Requisition{Title: "teste", Body: "esse é o corpo de teste"}

	data, err := json.Marshal(r)
	if err != nil {
		fmt.Println("erro no Marshal")
	}

	fmt.Printf("%T\n", data)
	fmt.Println(string(data))
}
