# Build slim (Telegram + MQTT) e deploy estabilizado

Este guia descreve a configuração usada neste fork pessoal. O objetivo é manter o
**launcher/web console** para configuração, mas rodar o gateway com um binário menor,
apenas com os canais realmente usados.

## O que muda

O build padrão continua igual: todos os canais e provedores do upstream são
compilados. O build `minimal` liga apenas:

- `telegram`
- `mqtt`

O código dos demais canais continua no repositório, então o launcher e a interface
web continuam funcionando. A diferença é que o binário do gateway não linka os SDKs
desses canais.

Resultado medido em `linux/arm64` com `CGO_ENABLED=0` e `-ldflags="-s -w"`:

| Build | Tamanho |
|---|---:|
| padrão | ~34 MB |
| `-tags minimal` | ~23 MB |

O build `minimal` também deixa de linkar a memória de longo prazo (`pkg/seahorse`,
SQLite). O contexto continua funcionando com o gerenciador `legacy` (resumo e
compressão de histórico). Se um dia quiser a memória de longo prazo, use o build
padrão (sem a tag `minimal`); os arquivos do seahorse usam `//go:build !minimal`.

## Build local

```bash
# Gateway completo (comportamento upstream)
make build

# Gateway apenas com Telegram + MQTT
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

2. **CLI `sqlite3`, `bash` e `jq` no container:** A imagem Docker já inclui `sqlite3`, `bash`, `jq` e `curl`. O agente pode encadear comandos no terminal via ferramenta `exec`:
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

## Operação

- Healthcheck: `GET http://127.0.0.1:18790/health`
- Logs do container com rotação (`10 MB`, 3 arquivos)
- `restart: unless-stopped` e `init: true`
- Backup: pare o container ou use `sqlite3 .backup`/`tar` do diretório `data/`
  em um cron do host. O workspace e o `config.json` são os dados importantes.

## Troubleshooting

**`factory not registered` ao habilitar um canal**

O binário slim só registra Telegram e MQTT. Use o build padrão ou adicione o canal
em `pkg/gateway/channels_minimal.go`.

**Erro de compilação do `libolm`/`olm.h`**

Sempre compile com as tags padrão do projeto:

```bash
go build -tags goolm,stdjson ./cmd/picoclaw
```

**O launcher mostra canais que o gateway slim não suporta**

Isso é esperado: a UI é completa. Para configurar outro canal, use o build padrão
(`make build`) ou compile o gateway com a tag `minimal` removida.
