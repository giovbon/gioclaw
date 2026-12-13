---
name: notediscovery
description: "Salva notas Markdown, PDFs e imagens no Inbox do NoteDiscovery. Use quando o usuário pedir para salvar, arquivar ou importar um texto, link, PDF, foto, print ou anexo no NoteDiscovery/PKM. Somente escrita: não lê, busca, altera, move nem apaga notas existentes."
---

# NoteDiscovery (write-only)

Esta skill cria **notas novas** no Inbox do NoteDiscovery. Ela é intencionalmente
*write-only*: você **não pode** ler, listar, buscar, editar, mover ou apagar
notas existentes.

## Onde salvar

Use caminhos relativos ao workspace:

```text
cloud-inbox/YYYY-MM-DD-slug.md          # nota
cloud-inbox/_attachments/<arquivo>      # PDFs e imagens
```

O container monta `cloud-inbox/` na pasta `Inbox/Cloud` do NoteDiscovery. O
NoteDiscovery indexa notas `.md` e arquivos de mídia automaticamente.

Não use a API REST do NoteDiscovery, `nd.sh`, `curl` ou qualquer chamada HTTP
para o `noteclaw`. Não tente descobrir IDs nem ler notas existentes.

## Anexos vindos do chat (PDF e imagem)

Quando o usuário envia um arquivo, a mensagem chega com um tag de caminho local:

- Imagem: `[image:/tmp/picoclaw_media/<arquivo>]`
- PDF: `[file:/tmp/picoclaw_media/<arquivo>.pdf]`

O arquivo é temporário, mas já está legível em disco. **Não** use `read_file`
em PDF (é binário). Para imagens, use `load_image` somente quando o usuário
pedir descrição, análise ou OCR.

### Fluxo para PDF ou imagem

1. Extraia o caminho do tag `[image:...]` ou `[file:...]`.
2. Copie o anexo para `cloud-inbox/_attachments/` com um nome único. Use a
   tool `exec` **somente** para isso:

   ```bash
   sh skills/notediscovery/scripts/save-attachment.sh "/tmp/picoclaw_media/<arquivo>" "<slug>"
   ```

   O script valida a extensão, gera um nome com data/hora, nunca sobrescreve e
   imprime o caminho relativo salvo, por exemplo
   `cloud-inbox/_attachments/2026-12-13-143000-foto.jpg`.

3. Crie a nota com `write_file` em `cloud-inbox/YYYY-MM-DD-HHMMSS-<slug>.md`
   (use o mesmo timestamp do anexo para evitar colisão), embutindo o anexo:

   ```markdown
   ---
   source: attachment:<nome-original>
   type: image | pdf
   imported_by: gemini-free
   created: YYYY-MM-DD
   status: uncurated
   attachment: cloud-inbox/_attachments/<arquivo>
   ---

   # <título>

   ![[<arquivo>]]

   <legenda do usuário ou descrição curta>
   ```

   Use **somente o nome do arquivo** dentro de `![[...]]` (sem
   `_attachments/`). O NoteDiscovery resolve mídia pelo nome.

4. Se você analisou a imagem com `load_image`, inclua a descrição no corpo da
   nota. Se não analisou, não invente conteúdo: use a legenda do usuário ou uma
   linha neutra como "Imagem importada do chat."
5. Responda com o caminho da nota e o caminho do anexo.

Para vários anexos na mesma mensagem, copie todos e embuta todos na mesma nota
quando fizer sentido; se forem assuntos diferentes, crie uma nota por arquivo.

## Fluxo para texto ou link (sem anexo)

1. Identifique a URL de origem (se houver).
2. Se o usuário pedir para extrair o conteúdo, use `web_fetch` **somente** para
   URLs externas.
3. Limpe/resuma o texto o suficiente para salvar.
4. Grave com `write_file` em `cloud-inbox/YYYY-MM-DD-slug.md`.
5. Responda com o caminho salvo e um resumo curto.

## Frontmatter

```markdown
---
source: <url | "manual" | attachment:<arquivo>>
type: article | video | note | image | pdf
imported_by: gemini-free
created: YYYY-MM-DD
status: uncurated
---

# <título>

<conteúdo limpo ou embed do anexo>
```

## Regras

- Nunca leia, liste, busque, mova ou apague notas existentes.
- Nunca use a API do NoteDiscovery nem chamadas HTTP para o noteclaw.
- Nunca sobrescreva um arquivo existente: use nome único com data/hora.
- Use `exec` apenas para rodar `save-attachment.sh`. Não use `exec` para ler,
  listar ou inspecionar o vault.
- Para PDFs, apenas copie e crie a nota com o embed. Não prometa extração de
  texto do PDF; o NoteDiscovery exibe o arquivo no visualizador.
- O usuário vai revisar e organizar a nota depois, dentro do NoteDiscovery.
