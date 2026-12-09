//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Carta struct {
	Remetente    string `json:"remetente"` // sttuct tag avisa ao go que o nome do campo no json deve ser esse, caso não usar ele salva o nome definido no campo
	Destinatario string
	Corpo        string
	Local_Data   string
}

func toJson(carta Carta) []byte {
	//data, err := json.Marshal(carta)//função Marshal transformar um struct em um json e retorna a data em bytes

	data, err := json.MarshalIndent(carta, "", "   ") // essa faz a mesma coisa do marshal mas permite colocar uma identação no json, nesse caso temos 3 espaços como prefixo pra cada linha
	if err != nil {
		fmt.Println("erro ao criar o Json:", err)
		return nil
	}
	return data
}

func createJson() {
	carta := Carta{Remetente: "Macaxeira", Destinatario: "espaco", Corpo: "direto pro espaço", Local_Data: "Ponta Grossa, 6/7/1969"}

	data := toJson(carta)
	if data == nil {
		return
	}

	err := os.WriteFile("Carta.json", data, 0644)
	println(err)
}

func getJson(fileName string) {
	jsonFile, err := os.Open(fileName)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer jsonFile.Close()

	byteValue, err := io.ReadAll(jsonFile)

	if err != nil {
		fmt.Println(err)
		return
	}

	//em go não podemos iniciar uma variavel na forma ID TIPO, nesse caso usamos o var para dizer :"inice essa variavel do tipo carta com o equivalente do zero desse tipo" nesse casp seria a mesma coisa de escrever carta := Carta{}
	var carta Carta

	err = json.Unmarshal(byteValue, &carta)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(carta)
}

func main() {
	getJson("Carta.json")
}
