# Channels

This build ships only the channels used by this deployment:

| Channel | Purpose |
|---|---|
| `telegram` | Primary chat interface (long polling; no inbound ports). |
| `mqtt` | ESP32/sensor messages and local integrations. |
| `pico` | Internal WebSocket channel used by the picoclaw launcher UI. |

Channel packages register themselves in `init()` and are imported from
`pkg/gateway/gateway.go`. To add a channel, restore its package and add the
blank import there.
