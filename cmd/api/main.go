package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"hotel-whatsapp-poc-go/internal/chat"
	"hotel-whatsapp-poc-go/internal/config"
	"hotel-whatsapp-poc-go/internal/httpapi"
	"hotel-whatsapp-poc-go/internal/store"
	"hotel-whatsapp-poc-go/internal/transport/meta"
	"hotel-whatsapp-poc-go/internal/transport/twilio"
)

func main() {
	_ = godotenv.Overload()
	cfg := config.Load()
	ctx := context.Background()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db init: %v", err)
	}
	defer st.Close()

	if err := st.UpsertFAQFromFile(ctx, "data/faq.fr.json"); err != nil {
		log.Fatalf("seed fr faq: %v", err)
	}

	faq, err := st.FAQByLanguage(ctx, "fr")
	if err != nil {
		log.Fatalf("load faq: %v", err)
	}

	var llm chat.LLM
	if cfg.GroqEnabled {
		llm = &chat.GroqClient{APIKey: cfg.GroqAPIKey, Model: cfg.GroqModel}
	}
	engine := chat.NewEngine(faq, "fr", llm)

	sender := &twilio.Sender{
		AccountSID: cfg.TwilioAccountSID,
		AuthToken:  cfg.TwilioAuthToken,
		From:       cfg.TwilioWhatsAppFrom,
	}

	h, err := httpapi.NewHandler(st, engine, sender, cfg.TwilioAuthToken, cfg.TwilioSignatureValidation)
	if err != nil {
		log.Fatalf("handlers: %v", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h.Router(meta.VerifyHandler(cfg.MetaVerifyToken)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
