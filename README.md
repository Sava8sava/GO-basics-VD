# Video Downloader

Projeto de aprendizado em Go para construir uma API HTTP que coordena downloads
com `yt-dlp`.

## Estrutura

- `cmd/server/`: código do servidor HTTP e validação de URLs.
- `web/templates/`: templates HTML usados pelo servidor.
- `examples/`: exercícios e experimentos independentes em Go.
- `docs/ytdlp-help.md`: referência local da ajuda do `yt-dlp`.
- `mapa_projeto_go_ytdlp.md`: plano pessoal de desenvolvimento; mantido fora do Git.

## Executar o servidor

Com Go instalado, na raiz do repositório:

```sh
go run ./cmd/server
```

O servidor escuta na porta `8080`. A rota de saúde está em
`GET http://localhost:8080/health`.
