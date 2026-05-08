# Demo Runbook

## Scenario rapide

1. Lancer Postgres + migration.
2. Lancer API Go.
3. Lancer ngrok et configurer le webhook Twilio Sandbox.
4. Envoyer `wifi` depuis WhatsApp.
5. Verifier reponse auto.
6. Ouvrir `/ops`, entrer dans la conversation.
7. Cliquer `Handoff humain`.
8. Envoyer un nouveau message WhatsApp -> pas de reponse auto.
9. Envoyer un message manuel agent depuis UI.
10. Si envoi sortant echoue (creds invalides), status `failed` puis `Retry` manuel.

## Verifications attendues

- Inbound persiste en `received`.
- Outbound auto/manuels en `sent` si Twilio OK.
- Outbound en `failed` si erreur transport.
- Handoff bloque l'auto-reponse.
- Retry cree un nouvel envoi.

## Meta verify stub

Tester:

```bash
curl "http://localhost:8080/webhooks/meta/verify?hub.mode=subscribe&hub.verify_token=change-me&hub.challenge=12345"
```

Reponse attendue: `12345`.
