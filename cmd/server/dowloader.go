package main

import (
	"fmt"
	"os"
	//"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//type Video struct{
//	Success bool `json:"success"`
//	Filepath string `json:"filepath"`
//}

func Downloader(url string, name string) (string,error){
	//var video Video  
	output_path := filepath.Join("downloads",name+".%(ext)s")
	cmd := exec.Command("yt-dlp","--print","after_move:filepath","-o",output_path, url)
	//cmd.Stderr = os.Stderr
	ytdlpOutput,err := cmd.Output()
		
	if err != nil{
		return "",fmt.Errorf("ytdlp falhou: %w", err)	
	}
	
	path := strings.TrimSpace(string(ytdlpOutput))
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
