---
name: notediscovery
description: "Salva informações externas como notas Markdown no Inbox do NoteDiscovery. Somente escrita: não lê, não busca, não altera, não move e não apaga notas existentes."
---

# NoteDiscovery (write-only)

Esta skill serve **apenas para criar notas novas** no Inbox do NoteDiscovery.
Ela é intencionalmente *write-only*: você **não pode** ler, listar, buscar,
editar, mover ou apagar notas existentes.

## Onde salvar

Use a tool `write_file` com caminho relativo ao workspace:

```text
cloud-inbox/YYYY-MM-DD-slug.md
```

O container monta `cloud-inbox/` na pasta `Inbox/Cloud` do NoteDiscovery. O
NoteDiscovery indexa o arquivo automaticamente.

Não use a API REST do NoteDiscovery, `exec`, `nd.sh`, `curl` ou qualquer chamada
HTTP para o `noteclaw`. Não tente descobrir IDs nem ler notas existentes.

## Frontmatter

```markdown
---
source: <url ou "manual">
type: article | video | note
imported_by: gemini-free
created: YYYY-MM-DD
status: uncurated
---

# <título>

<conteúdo limpo>
```

## Fluxo

1. Identifique a URL de origem (se houver).
2. Se o usuário pedir para extrair o conteúdo, use `web_fetch` **somente** para
   URLs externas.
3. Limpe/resuma o texto o suficiente para salvar.
4. Grave com `write_file` em `cloud-inbox/YYYY-MM-DD-slug.md`.
5. Responda com o caminho salvo e um resumo curto.

## Regras

- Nunca leia, liste, busque, mova ou apague notas existentes.
- Nunca use a API do NoteDiscovery.
- Nunca sobrescreva um arquivo existente: use um nome único com data/hora ou
  escolha outro slug.
- Se o usuário pedir para consultar, editar, mover ou excluir uma nota
  existente, diga que esta skill é write-only e peça para ele fazer isso na
  interface do NoteDiscovery.
- O usuário vai revisar e organizar a nota depois, dentro do NoteDiscovery.
