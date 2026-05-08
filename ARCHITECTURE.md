# Architecture

## But

POC 1 jour, monolithe Go lisible, transport WhatsApp decouple du moteur metier pour migration future vers Meta.

## Modules

- `cmd/api`: bootstrap HTTP
- `internal/domain`: types metier
- `internal/chat`: intents rules + decision
- `internal/store`: acces Postgres (pgx)
- `internal/transport/twilio`: webhook parsing + sender REST API Twilio
- `internal/transport/meta`: stub verify `hub.challenge`
- `internal/httpapi`: handlers API et pages ops
- `web/templates`: UI SSR staff minimale
- `data/*.json`: FAQ seeds
- `migrations/`: schema SQL

## Flux entrant Twilio

1. `POST /webhooks/twilio/whatsapp`
2. Parse payload (`MessageSid`, `From`, `To`, `Body`)
3. Ensure guest + conversation
4. Insert message inbound `received` (dedup unique)
5. Si `handed_off`: stop auto-reply
6. Intent detection rules
7. Si `reply`: envoi sortant Twilio
8. Persist outbound `sent` ou `failed`
9. Retour HTTP 200

## Flux handoff

- API/UI appelle `POST /api/conversations/:id/handoff`
- Status conversation passe a `handed_off`
- Webhook n'envoie plus de reponse auto sur cette conversation

## Flux retry

- API/UI appelle `POST /api/messages/:id/retry`
- Recharge message failed
- Retente l'envoi via Twilio
- Persiste un nouveau message `sent` ou `failed`

## Decouplage transport

Le moteur `chat` manipule seulement `InboundMessage` et `ChatDecision` (domain), sans dependance Twilio. Twilio et Meta restent des adaptateurs webhook/REST.
