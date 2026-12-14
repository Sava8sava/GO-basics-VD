//go:build ignore

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func listFiles() {
	cmd := exec.Command("ls", "-a", ".")
	//cmd.Stdout = os.Stdout
	//cmd.Stderr = os.Stderr
	//err:= cmd.Run()

	lsOut, err := cmd.Output() // ao inves de redirecionar a saida do filho para stout de go retornarmos com a função output pra usar no código
	if err != nil {
		fmt.Printf("Error ao executar o Filho", err)
		os.Exit(1)
	}
	fmt.Printf("Output: %s\n", lsOut)
}

func catInput() {
	cmd := exec.Command("cat")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error ao executar o Filho", err)
		os.Exit(1)
	}

}

func testYTDLP(url string){
	cmd := exec.Command("yt-dlp","--print", "after_move:filepath",url)
	ytdlpOUT,err := cmd.Output()
	cmd.Stderr = os.Stderr
	
	if err != nil{
		fmt.Printf("Erro:%v\n",err)
		return 
	}
	
	fmt.Printf("Download do link:[%s] concluido",url)
	fmt.Println(string(ytdlpOUT))
}

func main() {
	//PID: Identificador do Processo
	fmt.Printf("PID: %d\n", os.Getpid())
	//PPID: identifica quem é o Processo PAI de um processo FILHO
	cmd := exec.Command("echo", "SO criou um processo filho") // essa função retorna a struc Cmd com os argumentos passados a ela

	//Stdout e Stderr são partes do CMD que dizem pra onde a saida do filho vai
	cmd.Stdout = os.Stdout //estamos dizendo que a saida do filho deve ir para saida padrão do go que por sua vez joga pro terminal
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Printf("Error ao executar o Filho: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Processo pai concluiu o filho")

	path, err := exec.LookPath("./OS") //busca o caminho do argumento passado, sem especificar a pasta do arquivo ele procura no PATH do sistema.
	if err != nil {
		log.Fatal("caminho não encontrado")
	}
	fmt.Printf("Caminho em: %s\n", path)

	//listFiles()
	//catInput()
	testYTDLP("https://youtu.be/vwOkXw43Lcc?si=MxR_hO8zK8DcJ8iu")
}
