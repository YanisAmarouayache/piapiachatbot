# Hotel WhatsApp POC (Go)

POC WhatsApp hotel en Go, base sur Twilio WhatsApp Sandbox pour test immediat via webhook public.

## Prerequis

- Go 1.22+
- Docker + Docker Compose
- Compte Twilio avec WhatsApp Sandbox actif
- ngrok (ou tunnel equivalent)

## 1) Demarrer Postgres

```bash
docker compose -f infra/docker-compose.yml up -d
```

## 2) Configurer l'environnement

```bash
cp .env.example .env
```

Renseigner au minimum:

- `TWILIO_ACCOUNT_SID`
- `TWILIO_AUTH_TOKEN`
- `TWILIO_WHATSAPP_FROM` (sandbox par defaut: `whatsapp:+14155238886`)

## 3) Appliquer la migration DB

```bash
docker exec -i hotel_whatsapp_postgres psql -U postgres -d hotel_chat < migrations/001_init.sql
```

## 4) Lancer le backend

```bash
go run ./cmd/api
```

Le serveur ecoute sur `http://localhost:8080`.

## 5) Exposer l'URL en public (ngrok)

```bash
ngrok http 8080
```

Recuperer l'URL HTTPS publique, par exemple:

`https://abc123.ngrok-free.app`

## 6) Configurer Twilio Sandbox webhook

Dans Twilio Console > Messaging > Try it out > Send a WhatsApp message > Sandbox Settings:

- `When a message comes in` = `https://abc123.ngrok-free.app/webhooks/twilio/whatsapp`
- Methode = `HTTP POST`

## 7) Associer votre WhatsApp au Sandbox

Envoyer le message `join ...` indique dans la page Sandbox au numero Twilio Sandbox.

## 8) Tester un message entrant

Depuis WhatsApp, envoyer par exemple:

- `wifi`
- `petit dejeuner`
- `parking`
- `agent`

Le bot repond automatiquement (FAQ statique) sauf conversation en handoff.

## 9) Ouvrir l'UI staff

- Liste: [http://localhost:8080/ops](http://localhost:8080/ops)
- Detail: cliquer une conversation

Actions UI:

- Envoi manuel agent
- Handoff humain
- Retry manuel d'un message failed

## Endpoints

- `POST /webhooks/twilio/whatsapp`
- `GET /webhooks/meta/verify` (stub Meta verify)
- `GET /api/conversations`
- `GET /api/conversations/:id`
- `POST /api/conversations/:id/messages`
- `POST /api/conversations/:id/handoff`
- `POST /api/messages/:id/retry`
- `GET /ops`
- `GET /ops/conversations/:id`

## Notes

- Pas d'IA/RAG/media.
- Payload webhook entrant stocke brut (`messages.raw_payload`).
- Deduplication via index unique `(provider, provider_message_id)`.
- Validation signature Twilio activable via `TWILIO_SIGNATURE_VALIDATION=true`.


## Optional: Groq LLM fallback

You can enable a smarter fallback reply using Groq while keeping keyword intents first.

Env vars:

- `GROQ_ENABLED=true`
- `GROQ_API_KEY=...`
- `GROQ_MODEL=llama-3.1-8b-instant`

Behavior:

- Known intents (`wifi`, `parking`, etc.) still return static FAQ answers.
- Only `fallback` messages call Groq.
- If Groq fails, app falls back to static default response.