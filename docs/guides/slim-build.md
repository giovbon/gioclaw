# Build slim (Telegram + MQTT) e deploy estabilizado

Este guia descreve a configuração usada neste fork pessoal. O objetivo é manter o
**launcher/web console** para configuração, mas rodar o gateway com um binário menor,
apenas com os canais realmente usados.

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
mais SQLite de memória; o SQLite continua disponível para o dashboard do launcher
e para a ferramenta `sqlite` do agente.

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

O arquivo `docker/docker-compose.slim.yml` sobe o gateway slim e, opcionalmente,
o launcher para configuração:

```bash
cd docker
cp .env.example .env
# edite .env: NOTEDISCOVERY_API_KEY e, se quiser, NOTEDISCOVERY_URL

# Gateway (Telegram + MQTT)
docker compose -f docker-compose.slim.yml up -d --build

# Gateway + interface web em http://localhost:18800
docker compose -f docker-compose.slim.yml --profile launcher up -d --build
```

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

### Banco de Dados SQLite (.db)

O agente tem suporte completo para criar e manipular arquivos SQLite (`.db`), tanto
via ferramenta nativa quanto via CLI no container:

1. **Ferramenta nativa `sqlite`:** Permite que o LLM crie arquivos `.db` automaticamente,
   execute DDL/DML e faça consultas que retornam arrays JSON estruturados:
   - `action: "execute"`: executa `CREATE TABLE`, `INSERT`, `UPDATE`, `DELETE`, etc. Cria o arquivo `.db` e diretórios automaticamente se não existirem.
   - `action: "query"`: executa `SELECT` e retorna JSON.
   - `action: "tables"`: lista as tabelas do banco.
   - `action: "schema"`: inspeciona o DDL de uma tabela ou do banco inteiro.

2. **CLI `sqlite3`, `bash` e `jq` no container:** A imagem Docker já inclui `sqlite3`, `bash`, `jq`, `tmux` e `curl`. O agente pode encadear comandos no terminal via ferramenta `exec`:
   - Baixar e importar: `curl ... | jq ... | sqlite3 banco.db ".import ..."`
   - Backup a quente: `sqlite3 banco.db ".backup backup.db"`
   - Exportação: `sqlite3 -json banco.db "SELECT ..."`

3. **Skill `workspace/skills/sqlite/`:** O agente possui instruções nativas de boas práticas (como habilitar modo WAL via `PRAGMA journal_mode=WAL;`, índices e transações).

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

O launcher continua disponível no profile `launcher`. Ele gerencia o processo do
gateway e serve a UI em `http://localhost:18800`. Não exponha essa porta na
internet sem token e proxy/TLS.

### Extração de conteúdo e PKM

Duas skills novas acompanham o workspace:

- **`web-extract`**: usa `web_fetch` para artigos e a tool nativa
  `youtube_transcript` para legendas do YouTube. O texto limpo é salvo em
  `workspace/extracts/YYYY-MM-DD-slug.md` e resumido no chat; o transcript bruto
  não é despejado na conversa.
- **`notediscovery`**: lê, busca, cria e acrescenta notas no
  [NoteDiscovery](https://github.com/gamosoft/NoteDiscovery) via **API REST**
  (`curl` + `jq`), sem MCP e sem Python.

Variáveis usadas pela skill do NoteDiscovery:

```yaml
environment:
  NOTEDISCOVERY_URL: https://noteclaw.giobon.uk
  NOTEDISCOVERY_API_KEY: ""   # preencha se a autenticação estiver ativa
```

Se o NoteDiscovery estiver no mesmo compose, troque a URL pelo nome do serviço
(ex.: `http://notediscovery:8000`). A chave deve ser a mesma configurada no
NoteDiscovery em `authentication.api_key` (ou `AUTHENTICATION_API_KEY`).

No `noteclaw` atual, `/health` responde sem chave, mas `/api/*` retorna
`Not authenticated` enquanto `NOTEDISCOVERY_API_KEY` estiver vazio. Pegue a chave
no `config.yaml` do noteclaw (ou na variável `AUTHENTICATION_API_KEY`) e coloque
em `docker/.env`.

## Operação

- Healthcheck: `GET http://127.0.0.1:18790/health`
- Logs do container com rotação (`10 MB`, 3 arquivos)
- `restart: unless-stopped` e `init: true`
- Backup: pare o container ou use `sqlite3 .backup`/`tar` do diretório `data/`
  em um cron do host. O workspace e o `config.json` são os dados importantes.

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
