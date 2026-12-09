package main

import (
	"errors"
	"net/url"
)

func checkUrl(rawURL string) error {
	dominios := map[string]bool{
		"youtube.com":     true,
		"www.youtube.com": true,
		"youtu.be":        true,
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return errors.New("Erro durante o parser da URL")
	}

	if u.Scheme != "https" {
		return errors.New("Protocolo não é HTTPS")
	}

	if !dominios[u.Hostname()] {
		return errors.New("Error: dominio desconhecido")
	}

	if u.Port() != "" && u.Port() != "443" {
		return errors.New("Porta Inesperada")
	}

	if u.User != nil {
		return errors.New("Usuario na URL")
	}
	return nil
}
