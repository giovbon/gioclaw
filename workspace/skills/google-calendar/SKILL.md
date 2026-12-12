---
name: google-calendar
description: "Cria, consulta, move/remarca e exclui eventos e lembretes na Google Agenda do usuário. Use sempre que o usuário pedir para agendar, marcar compromisso, criar lembrete, ver a programação, mudar um evento de data/hora ou apagar um evento da agenda."
---

# Integração com Google Agenda

Use o script `skills/google-calendar/gcal.sh` via ferramenta de execução shell
(`exec`), rodando a partir da raiz do workspace. O fuso horário padrão é
`America/Sao_Paulo` (`-03:00`).

## Regras gerais

- Sempre verifique a data e hora atual do sistema antes de calcular termos
  relativos como "amanhã", "sexta-feira" ou "daqui a 2 horas".
- Para mover ou excluir, primeiro obtenha o `id` do evento com `list`.
- Confirme o sucesso apenas se o JSON retornado tiver `"ok":true`.
- Ao mover, **use `move`**; não crie uma cópia no destino e depois tente apagar
  a origem.

## 1. Criar evento ou lembrete

    sh skills/google-calendar/gcal.sh create "TÍTULO" "INÍCIO_ISO" "FIM_ISO" "DESCRIÇÃO" MINUTOS_NOTIFICAÇÃO

- **TÍTULO:** Nome claro do compromisso ou lembrete.
- **INÍCIO_ISO:** Data e hora no formato `YYYY-MM-DDTHH:MM:SS-03:00`
  (ex.: `2026-12-11T15:00:00-03:00`).
- **FIM_ISO:** Data e hora de término no mesmo formato. Para lembretes rápidos
  sem duração definida, passe `""` (o script/script do Google define 30
  minutos automaticamente).
- **DESCRIÇÃO:** Detalhes extras ou `""`.
- **MINUTOS_NOTIFICAÇÃO:** Antecedência da notificação no celular em minutos
  (`0` para avisar na hora exata, `15` para compromissos).

**Exemplos:**

```bash
# Compromisso com duração
sh skills/google-calendar/gcal.sh create "Reunião de Projeto" \
  "2026-12-11T15:00:00-03:00" "2026-12-11T16:00:00-03:00" \
  "Alinhamento semanal" 15

# Lembrete pontual (avisa na hora exata)
sh skills/google-calendar/gcal.sh create "Pagar fatura do cartão" \
  "2026-12-15T09:00:00-03:00" "" "" 0
```

## 2. Listar eventos

    sh skills/google-calendar/gcal.sh list "INÍCIO_ISO" "FIM_ISO"

- Para ver apenas **hoje**, passe `"" ""` ou omita as datas:
  `sh skills/google-calendar/gcal.sh list`
- Para ver um período (ex.: semana):
  `sh skills/google-calendar/gcal.sh list "2026-12-10T00:00:00-03:00" "2026-12-17T23:59:59-03:00"`

A resposta inclui, para cada evento:

```json
{
  "id": "abc123@google.com",
  "title": "Reunião",
  "start": "11/12/2026 15:00",
  "end": "11/12/2026 16:00",
  "start_iso": "2026-12-11T18:00:00.000Z",
  "end_iso": "2026-12-11T19:00:00.000Z",
  "all_day": false,
  "description": "..."
}
```

Guarde o `id` para usar em `move` ou `delete`.

## 3. Excluir evento

Por `id` (preferido):

```bash
sh skills/google-calendar/gcal.sh delete "EVENT_ID"
```

Se você não tiver o `id`, use título + início exato como fallback:

```bash
sh skills/google-calendar/gcal.sh delete-title "TÍTULO" "INÍCIO_ISO"
```

## 4. Mover/remarcar evento

Por `id` (preferido):

```bash
sh skills/google-calendar/gcal.sh move "EVENT_ID" "NOVO_INÍCIO_ISO" "NOVO_FIM_ISO"
```

- Se `NOVO_FIM_ISO` for omitido, a **duração atual do evento é mantida**:
  `sh skills/google-calendar/gcal.sh move "EVENT_ID" "2026-12-20T15:00:00-03:00"`
- Para mover para outro dia, basta informar o novo início.
- Se o evento mudar de dia e horário, informe também o novo fim.

Fallback por título + início atual:

```bash
sh skills/google-calendar/gcal.sh move-title "TÍTULO" \
  "INÍCIO_ATUAL_ISO" "NOVO_INÍCIO_ISO" "NOVO_FIM_ISO"
```

O `move` é uma operação única no Google Agenda (não copia o evento).

## Erros comuns

- `"ok":false,"error":"Evento não encontrado"`: o `id` está errado ou o par
  título+início não corresponde. Rode `list` no período e use o `id` retornado.
- `"ok":false,"error":"Mais de um evento corresponde..."`: use o `id` em vez de
  título+início.
- `"ok":false,"error":"Token inválido"`: confira `GCAL_TOKEN` em
  `config.env`.
- Se `delete`/`move` retornarem `"Ação desconhecida"`, o Apps Script publicado
  ainda é a versão antiga; publique uma nova versão (veja `instrucoes.txt`).
