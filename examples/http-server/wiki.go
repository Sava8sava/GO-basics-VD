//go:build ignore

package main

import (
	"fmt"
	"os"
)

type Page struct {
	Title string
	Body  []byte
}

// esse metodo chamado save tem "receiver(funciona semelhante ao this de c++)" que aponta para para p. não recebe parametros  e retorna um valor do tipo erro
func (p *Page) save() error {
	filename := p.Title + ".txt"
	// a função retorna erro por que esse é o padrão da função WriteFile
	// o 600 são as permissões em padrão octal(rw-------)
	return os.WriteFile(filename, p.Body, 0600)
}

// recebe como parametro o nome da pagina e retorna um ponteiro para a estrutura da pagina
// ou caso der errado retorna erro
func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func main() {
	p1 := &Page{Title: "Test_Page", Body: []byte("essa mensagem foi convertida para bytes")}
	p1.save()
	p2, _ := loadPage("Test_Page")
	fmt.Println(string(p2.Body))
}
