# Gioclaw (PicoClaw slim)

Fork pessoal do [PicoClaw](https://github.com/sipeed/picoclaw), reduzido para o que
roda neste servidor: **Telegram**, **MQTT** e o canal interno do launcher.

## O que está incluído

- **Canais:** `telegram`, `mqtt` e `pico` (WebSocket interno do launcher).
- **Provedores:** Gemini nativo, OpenAI-compatible (OpenRouter, DeepSeek, Groq,
  Ollama, LiteLLM etc.) e os demais protocolos HTTP do upstream.
- **Ferramentas:** arquivos, `exec`, `web_search`, `web_fetch`, `youtube_transcript`,
  `cron`, `message`, `send_file`, `notify` (ntfy), `email` (IMAP/SMTP) e skills.
- **Skills de conteúdo:** `web-extract` (artigos + legendas do YouTube, salvas em
  Markdown) e `notediscovery` (salva imports no `Inbox/Cloud` do PKM, write-only).
- **Runtime Docker:** Alpine com `curl`, `bash`, `jq`, `tmux`, `ca-certificates`
  e `tzdata`.
- **Interface web:** launcher em `http://localhost:18800`; o mesmo container
  inicia o gateway automaticamente (imagem única).

Foram removidos os canais não usados (Discord, Slack, WhatsApp, Feishu, WeCom,
Weixin, QQ, Matrix, LINE, IRC, VK, OneBot, DeltaChat, MaixCam e Teams), ferramentas
de hardware (I2C/SPI/serial), detecção de dispositivos USB, auto-update e a memória
de longo prazo (`pkg/seahorse`).

## Build

```bash
make build            # binário principal (linux/amd64 por padrão)
make build-minimal    # alias de compatibilidade
make build-launcher   # launcher/interface web
```

Binário ARM64 estático e stripped:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -tags goolm,stdjson -ldflags="-s -w" -o picoclaw ./cmd/picoclaw
```

Tamanho típico: **~17 MB** (ARM64, stripped).

## Docker

Imagem única: o launcher já contém o gateway e a interface web, e inicia o
gateway sozinho no mesmo container.

```bash
cd docker
docker compose -f docker-compose.slim.yml up -d --build
# UI em http://localhost:18800
```

O workflow `.github/workflows/docker.yml` compila `linux/amd64` + `linux/arm64` e
publica **uma única imagem** (`latest` e `launcher`) no Docker Hub em pushes para
`main`, tags `v*` e execução manual.

### Secrets do GitHub

- `DOCKERHUB_USERNAME`
- `DOCKERHUB_TOKEN`
- opcional: variável `DOCKERHUB_REPOSITORY` (ex.: `usuario/gioclaw`)

## Configuração

Use `config/config.minimal.example.json` como base. Segredos podem ficar em
`.security.yml` ou em referências `file://` (ex.: `file://telegram.key`).

Variáveis principais do container:

```text
PICOCLAW_HOME=/data
PICOCLAW_CONFIG=/data/config.json
PICOCLAW_AGENTS_DEFAULTS_WORKSPACE=/data/workspace
```

Guia completo: [`docs/guides/slim-build.md`](docs/guides/slim-build.md).

## Testes

```bash
go test ./...
```

O frontend usa `pnpm`:

```bash
cd web/frontend
pnpm install --frozen-lockfile
pnpm build
```
