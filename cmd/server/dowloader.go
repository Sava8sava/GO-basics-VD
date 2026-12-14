package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Downloader(url string, name string) error{
	output_path := filepath.Join("downloads",name+".%(ext)s")
	cmd := exec.Command("yt-dlp","-o",output_path, url)
	cmd.Stderr = os.Stderr
	err := cmd.Run()
		
	if err != nil{
		return fmt.Errorf("ytdlp falhou: %w", err)
	}
	
	fmt.Printf("Download do link:[%s] concluido",url)
	
	return nil 
}
