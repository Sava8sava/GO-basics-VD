package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

//type Video struct{
//	Success bool `json:"success"`
//	Filepath string `json:"filepath"`
//}

//ET12 - função ""callback anonima"" para atualizar progress no job
func Downloader(url string, name string, onProgess func(float64)) (string,error){
	//var video Video  
	output_path := filepath.Join("downloads",name+".%(ext)s")
	//ET12 - adiciona o prefixo FILE para identificar a saida do arquivo no pipe 
	cmd := exec.Command("yt-dlp","--newline", "--progress", "--progress-template","download:PROGRESS %(progress._percent_str)s","--print","after_move:FILE %(filepath)s","-o",output_path, url)
	//cmd.Stderr = os.Stderr
	//ytdlpOutput,err := cmd.Output()
	
	//ET12 - troca o output pro um start e cria uma variavel que recebe o pipe stdout
	
	ytdlpOutput, err := cmd.StdoutPipe()
	if err != nil {
		return "",err 
	}
	
	err = cmd.Start()
	if err != nil{
		return "",err 
	}
	
	scanner := bufio.NewScanner(ytdlpOutput)// cria um scanner que le a saida de IO uma linha por vez 
	// Scan avança a scanner para o proximo token e caso encontre algum problema retornar erro 
	
	var path string
	for scanner.Scan(){
		linha := scanner.Text()// retornar o ultimo token gerado pelo scanner como string(a lib da opção de retornar como byte tambem
		fmt.Println(linha)
		if strings.HasPrefix(linha, "PROGRESS "){
			tmp:= strings.TrimPrefix(linha,"PROGRESS")//retira o progress
			tmp = strings.TrimSuffix(strings.TrimSpace(tmp),"%") //retira o % e espaços
			percent, err := strconv.ParseFloat(tmp,64)

			if err == nil && onProgess != nil{
				onProgess(percent)
			}
		}
		if strings.HasPrefix(linha, "FILE "){
			path = strings.TrimPrefix(linha, "FILE ")
		}
	}
	
	readErr := scanner.Err()
	
	if readErr != nil{
	_ = ytdlpOutput.Close()
	}

	processErr := cmd.Wait()

	if readErr != nil{
		return "",readErr
	}
	
	if processErr != nil{
		return "",processErr
	}

	if path == ""{
		return "", fmt.Errorf("yt-dlp não retornou o caminho do arquivo")
	}
	
	info, err := os.Stat(path)

	if err != nil{
		return "",fmt.Errorf("Arquivo não foi encontrado pelo OS: %w", err)	
	}
	// essa função verifica se o arquivo é um file normal com extensão e não uma pasta,bin...	
	if !info.Mode().IsRegular(){
		return "",fmt.Errorf("O caminho retornado não pertence a um arquivo regular")
	}
	//video.Success = true
	//video.Filepath = path 
	fmt.Printf("Download do link:[%s] concluido",url)
	
	return path,nil
}
