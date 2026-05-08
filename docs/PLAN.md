# Plan d'Execution POC WhatsApp Hotel (1 jour)

Ce document est la reference de pilotage pour livrer le POC demande.

## 1. Ordre impose (source prompt)

1. Repo structure
2. Config + `.env.example`
3. Docker Compose + Postgres
4. SQL migrations
5. Serveur HTTP Go minimal
6. Webhook entrant Twilio
7. Persistance DB
8. Transport sortant Twilio
9. Moteur d'intentions
10. UI ops minimale
11. Handoff humain
12. Retry manuel
13. Docs (`README`, `DEMO`, `ARCHITECTURE`) + stub Meta verify

## 2. Statut actuel

- [x] 1. Repo structure
- [x] 2. Config + `.env.example`
- [x] 3. Docker Compose + Postgres
- [x] 4. SQL migrations
- [x] 5. Serveur HTTP Go minimal
- [x] 6. Webhook entrant Twilio
- [x] 7. Persistance DB
- [x] 8. Transport sortant Twilio
- [x] 9. Moteur d'intentions
- [x] 10. UI ops minimale
- [x] 11. Handoff humain
- [x] 12. Retry manuel
- [x] 13. Docs + Meta verify stub

## 3. Prochaines etapes (execution terrain)

1. Lancer l'environnement local complet (Postgres + migration + API).
2. Exposer l'API en public avec ngrok.
3. Configurer l'URL webhook Twilio Sandbox (`/webhooks/twilio/whatsapp`).
4. Faire le `join ...` Sandbox depuis WhatsApp perso.
5. Executer le test E2E minimal:
   - inbound WhatsApp
   - reponse auto intent
   - affichage UI ops
   - handoff stop auto-reply
   - envoi manuel agent
   - echec outbound puis retry manuel
6. Capturer preuves de demo (logs + captures UI) et ajuster la FAQ.
7. Optionnel: petite passe de robustesse (timeouts, logs, validation signature activee en env de test).

## 4. Definition of Done

- Un message WhatsApp entrant arrive bien au webhook Twilio Sandbox.
- Message inbound persiste en base.
- Intent detecte parmi les 8 intents/fallback.
- Reponse FAQ sortante envoyee (ou `failed` persiste si erreur).
- UI ops permet consultation conversation + envoi manuel.
- Handoff bascule `handed_off` et bloque l'auto-reponse.
- Retry manuel d'un message `failed` fonctionne.
- `README` permet a un tiers de reproduire en local.
