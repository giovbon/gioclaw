# Build slim (Telegram + MQTT) e deploy estabilizado

Este guia descreve a configuração usada neste fork pessoal. O objetivo é manter o
**launcher/web console** para configuração, mas rodar o gateway com um binário menor,
apenas com os canais realmente usados. A imagem do launcher já contém os dois
binários e inicia o gateway sozinha, então o deploy usa **uma única imagem**.

## O que muda

Este fork foi fisicamente reduzido aos canais realmente usados:

- `telegram` (chat principal)
- `mqtt` (sensores/ESP32)
- `pico` (canal WebSocket interno do launcher, não é canal externo)

Foram removidos do repositório os canais Discord, Slack, WhatsApp, Feishu, WeCom,
Weixin, QQ, Matrix, LINE, IRC, VK, OneBot, DeltaChat, MaixCam e Teams, além de
ferramentas de hardware (I2C/SPI/serial), detecção de dispositivos USB,
auto-update, memória de longo prazo (`pkg/seahorse`) e o benchmark `membench`.
Também foram removidos os provedores que não são usados (Azure OpenAI, AWS
Bedrock, Anthropic nativo, OAuth/CLI Claude/Codex/Copilot) e a UI de credenciais
OAuth. Restam Gemini nativo e os provedores OpenAI-compatible via HTTP.
O launcher/interface web continua funcionando.

Resultado medido em `linux/arm64` com `CGO_ENABLED=0` e `-ldflags="-s -w"`:

| Build | Tamanho |
|---|---:|
| `make build` | ~17 MB |
| `make build-minimal` | ~17 MB (alias; não há mais canais extras) |

O contexto usa o gerenciador `legacy` (resumo/compressão de histórico). Não há
mais SQLite de memória; o dashboard do launcher ainda usa SQLite internamente
para autenticação, mas a ferramenta e a skill `sqlite` do agente foram removidas.

## Build local

```bash
# Gateway padrão (Telegram + MQTT + pico interno)
make build

# Alias mantido para compatibilidade
make build-minimal

# Launcher/web console (continua completo)
make build-launcher
```

O binário slim fica em `build/picoclaw-minimal`.

## Docker

O arquivo `docker/docker-compose.slim.yml` sobe **um único container**: o launcher
(interface web), que também inicia o gateway.

```bash
cd docker
cp .env.example .env
# edite .env: TZ e, se for usar Telegram/MQTT, os tokens/canais

docker compose -f docker-compose.slim.yml up -d --build
# UI em http://localhost:18800
```

Para o `notediscovery` write-only, monte a pasta de entrada do noteclaw no
workspace do picoclaw (veja a seção de extração/PKM abaixo).

Para usar os dados em um diretório específico do SSD:

```bash
mkdir -p /srv/picoclaw/data
cp ../config/config.minimal.example.json /srv/picoclaw/data/config.json
# edite o config.json e depois ajuste o volume no compose, se necessário
```

O compose usa `PICOCLAW_HOME=/data`, `PICOCLAW_CONFIG=/data/config.json` e
`PICOCLAW_AGENTS_DEFAULTS_WORKSPACE=/data/workspace`. O `entrypoint.sh` foi
ajustado para respeitar essas variáveis.

## Configuração

Use `config/config.minimal.example.json` como base. Ele já traz:

- Gemini nativo (`provider: gemini`)
- OpenRouter/OpenAI-compatible (`api_base` + `api_keys`)
- Ollama/local via endpoint OpenAI-compatible
- Telegram habilitado
- MQTT desabilitado (habilite se for usar)
- cron e heartbeat habilitados
- `devices`, `voice` e `evolution` desabilitados

### Segredos

Evite deixar chaves no `config.json`. O projeto aceita `.security.yml`:

```yaml
model_list:
  gemini:
    api_keys:
      - "sua-chave"
channel_list:
  telegram:
    token: "123456:ABC..."
```

Também é possível usar referências `file://` no campo `api_keys`, por exemplo
`"file://gemini.key"`, com o arquivo ao lado do `config.json`.

### Alertas com ntfy

A ferramenta `notify` publica em um tópico ntfy (`ntfy.sh` ou instância própria).
Ative em `tools.notify`:

```json
"notify": {
  "enabled": true,
  "url": "https://ntfy.sh",
  "topic": "meu-picoclaw",
  "token": "",
  "priority": 3,
  "default_tags": ["robot"]
}
```

O agente pode chamar `notify` em respostas, cron jobs e heartbeat. Para testar
sem o agente:

```bash
curl -d "teste" https://ntfy.sh/meu-picoclaw
```

Variáveis de ambiente equivalentes: `PICOCLAW_TOOLS_NOTIFY_ENABLED`,
`PICOCLAW_TOOLS_NOTIFY_URL`, `PICOCLAW_TOOLS_NOTIFY_TOPIC` e
`PICOCLAW_TOOLS_NOTIFY_TOKEN`.

### E-mail (IMAP + SMTP)

A ferramenta `email` lê mensagens por IMAP e envia por SMTP. O acesso é sempre
read-only na leitura (usa `EXAMINE`/`PEEK`, não marca como lido). Exemplo:

```json
"email": {
  "enabled": true,
  "imap": {
    "host": "imap.example.com",
    "port": 993,
    "username": "bot@example.com",
    "password": "sua-senha-ou-file://email.key",
    "tls": true
  },
  "smtp": {
    "host": "smtp.example.com",
    "port": 587,
    "username": "bot@example.com",
    "password": "sua-senha-ou-file://email.key",
    "starttls": true,
    "from": "bot@example.com"
  },
  "mailbox": "INBOX",
  "max_body_bytes": 32768,
  "read_only": false,
  "allowed_recipients": []
}
```

Ações disponíveis:

- `list` — mensagens recentes (uid, data, remetente, assunto, não lidas)
- `search` — busca por texto, `from`, `subject` e `since` (`YYYY-MM-DD`)
- `read` — corpo de uma mensagem por `uid`
- `mailboxes` — lista pastas
- `send` — envia texto puro (`to`, `cc`, `bcc`, `subject_send`, `body`)

Notas de segurança:

- O conteúdo de e-mails é marcado como dado não confiável no resultado da tool.
- `read_only: true` desabilita o envio.
- `allowed_recipients` restringe destinatários; deixe vazio para permitir todos.
- Para anexos, use `send_file` ou o canal Telegram; a tool `email` envia apenas
  corpo texto.

### MQTT e Ollama no host

Dentro do container, use `host.docker.internal`:

- MQTT: `tcp://host.docker.internal:1883`
- Ollama: `http://host.docker.internal:11434/v1`

O compose já adiciona `extra_hosts: host.docker.internal:host-gateway`.

### Interface web

O launcher é o próprio serviço `picoclaw` do compose. Ele gerencia o processo do
gateway e serve a UI em `http://localhost:18800`. Não exponha essa porta na
internet sem token e proxy/TLS.

### Extração de conteúdo e PKM

Duas skills novas acompanham o workspace:

- **`web-extract`**: usa `web_fetch` para artigos e a tool nativa
  `youtube_transcript` para legendas do YouTube. O texto limpo é salvo em
  `workspace/extracts/YYYY-MM-DD-slug.md` e resumido no chat; o transcript bruto
  não é despejado na conversa.
- **`notediscovery`**: **write-only**. Salva imports do agente como Markdown em
  `cloud-inbox/`, que é um bind mount para `noteclaw/data/Inbox/Cloud`. A skill
  não lê, não busca, não move e não apaga notas existentes. O picoclaw **não**
  recebe a URL nem a API key do noteclaw; a chave fica apenas no serviço
  `noteclaw`.

No compose, o serviço `picoclaw` precisa de um volume assim:

```yaml
volumes:
  - ./noteclaw/data/Inbox/Cloud:/root/.picoclaw/workspace/cloud-inbox
```

O agente grava `cloud-inbox/YYYY-MM-DD-slug.md`; o NoteDiscovery indexa o
arquivo. Depois o usuário revisa e organiza a nota na interface do NoteDiscovery.

> **Write-only de verdade:** sem a API key e sem o volume do vault inteiro, o
> agente não consegue ler as notas existentes. O conteúdo que ele salva continua
> indo para o modelo (Gemini free) — use apenas para informação externa que você
> controla.

## Operação

- Healthcheck: `GET http://127.0.0.1:18790/health`
- Logs do container com rotação (`10 MB`, 3 arquivos)
- `restart: unless-stopped` e `init: true`
- Backup: pare o container ou use `tar` do diretório `data/` em um cron do host.
  O workspace e o `config.json` são os dados importantes.

## Troubleshooting

**Canal antigo habilitado no `config.json`**

Este build só compila Telegram, MQTT e o canal interno `pico`. Se um config
antigo ainda habilita Discord/Slack/etc., o gateway registra um aviso no startup
(`Enabled channel ... is not compiled into this build`) e ignora o canal. Para
readicionar um canal, restaure o pacote correspondente e o import em
`pkg/gateway/gateway.go`.

**A UI do launcher mostra apenas Telegram e MQTT**

Isso é intencional: o catálogo de canais do backend reflete apenas os canais
compilados neste fork.
