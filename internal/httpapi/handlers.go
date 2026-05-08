package httpapi

import (
	"context"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"

	"hotel-whatsapp-poc-go/internal/chat"
	"hotel-whatsapp-poc-go/internal/store"
	"hotel-whatsapp-poc-go/internal/transport/twilio"
)

type Sender interface {
	SendText(ctx context.Context, to, body string) (twilio.SendResult, error)
}

type Handler struct {
	Store                    *store.Store
	Chat                     *chat.Engine
	TwilioSender             Sender
	TwilioAuthToken          string
	TwilioSignatureValidation bool
	Templates                *template.Template
}

func NewHandler(st *store.Store, engine *chat.Engine, sender Sender, twilioAuthToken string, validate bool) (*Handler, error) {
	tpls, err := template.ParseGlob(filepath.Join("web", "templates", "*.html"))
	if err != nil {
		return nil, err
	}
	return &Handler{Store: st, Chat: engine, TwilioSender: sender, TwilioAuthToken: twilioAuthToken, TwilioSignatureValidation: validate, Templates: tpls}, nil
}

func (h *Handler) Router(metaVerifyHandler http.HandlerFunc) http.Handler {
	r := chi.NewRouter()
	r.Post("/webhooks/twilio/whatsapp", h.twilioWebhook)
	r.Get("/webhooks/meta/verify", metaVerifyHandler)

	r.Get("/api/conversations", h.apiListConversations)
	r.Get("/api/conversations/{id}", h.apiGetConversation)
	r.Post("/api/conversations/{id}/messages", h.apiSendMessage)
	r.Post("/api/conversations/{id}/handoff", h.apiHandoff)
	r.Post("/api/conversations/{id}/reopen", h.apiReopen)
	r.Post("/api/messages/{id}/retry", h.apiRetry)

	r.Get("/ops", h.opsList)
	r.Get("/ops/conversations/{id}", h.opsDetail)
	r.Post("/ops/conversations/{id}/messages", h.apiSendMessage)
	r.Post("/ops/conversations/{id}/handoff", h.apiHandoff)
	r.Post("/ops/conversations/{id}/reopen", h.apiReopen)
	r.Post("/ops/messages/{id}/retry", h.apiRetry)
	return r
}

func (h *Handler) twilioWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	in, err := twilio.ParseIncoming(r)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if h.TwilioSignatureValidation {
		sig := r.Header.Get("X-Twilio-Signature")
		fullURL := "https://" + r.Host + r.URL.Path
		if !twilio.ValidateSignature(fullURL, h.TwilioAuthToken, sig, r.PostForm) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	}

	conv, err := h.Store.EnsureGuestAndConversation(ctx, in.From)
	if err != nil {
		log.Printf("ensure conversation: %v", err)
		w.WriteHeader(http.StatusOK)
		return
	}

	_, duplicate, err := h.Store.SaveInboundIfNew(ctx, conv.ID, in)
	if err != nil {
		log.Printf("save inbound: %v", err)
		w.WriteHeader(http.StatusOK)
		return
	}
	if duplicate {
		w.WriteHeader(http.StatusOK)
		return
	}

	if conv.Status == "handed_off" {
		w.WriteHeader(http.StatusOK)
		return
	}

	_, decision := h.Chat.HandleInbound(ctx, in.Text)
	if decision.Action == "handoff" {
		_ = h.Store.SetHandoff(ctx, conv.ID, "reception")
	}
	if decision.Action != "reply" && decision.Action != "handoff" {
		w.WriteHeader(http.StatusOK)
		return
	}

	result, sendErr := h.TwilioSender.SendText(ctx, in.From, decision.Text)
	if sendErr != nil {
		errorCode := result.ErrorCode
		errorMsg := result.ErrorMessage
		if errorMsg == "" {
			errorMsg = sendErr.Error()
		}
		_, _ = h.Store.SaveOutbound(ctx, conv.ID, decision.Text, "failed", "", strPtr(errorCode), strPtr(errorMsg))
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = h.Store.SaveOutbound(ctx, conv.ID, decision.Text, "sent", result.ProviderMessageID, nil, nil)
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) apiListConversations(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListConversations(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) apiGetConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, msgs, err := h.Store.GetConversation(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	writeJSON(w, map[string]any{"conversation": c, "messages": msgs})
}

func (h *Handler) apiSendMessage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, _, err := h.Store.GetConversation(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	body := strings.TrimSpace(r.FormValue("text"))
	if body == "" {
		var payload struct{ Text string `json:"text"` }
		_ = json.NewDecoder(r.Body).Decode(&payload)
		body = strings.TrimSpace(payload.Text)
	}
	if body == "" {
		http.Error(w, "text required", 400)
		return
	}

	res, sendErr := h.TwilioSender.SendText(r.Context(), c.GuestPhone, body)
	if sendErr != nil {
		errorCode := res.ErrorCode
		errorMsg := res.ErrorMessage
		if errorMsg == "" {
			errorMsg = sendErr.Error()
		}
		id, _ := h.Store.SaveOutbound(r.Context(), c.ID, body, "failed", "", strPtr(errorCode), strPtr(errorMsg))
		if strings.HasPrefix(r.URL.Path, "/ops/") {
			http.Redirect(w, r, "/ops/conversations/"+c.ID, http.StatusSeeOther)
			return
		}
		writeJSON(w, map[string]any{"status": "failed", "message_id": id})
		return
	}
	id, _ = h.Store.SaveOutbound(r.Context(), c.ID, body, "sent", res.ProviderMessageID, nil, nil)
	if strings.HasPrefix(r.URL.Path, "/ops/") {
		http.Redirect(w, r, "/ops/conversations/"+c.ID, http.StatusSeeOther)
		return
	}
	writeJSON(w, map[string]any{"status": "sent", "message_id": id})
}

func (h *Handler) apiHandoff(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	assigned := strings.TrimSpace(r.FormValue("assigned_to"))
	if assigned == "" {
		assigned = "reception"
	}
	if err := h.Store.SetHandoff(r.Context(), id, assigned); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/ops/") {
		http.Redirect(w, r, "/ops/conversations/"+id, http.StatusSeeOther)
		return
	}
	writeJSON(w, map[string]any{"status": "ok"})
}

func (h *Handler) apiReopen(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.Store.ReopenConversation(r.Context(), id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/ops/") {
		http.Redirect(w, r, "/ops/conversations/"+id, http.StatusSeeOther)
		return
	}
	writeJSON(w, map[string]any{"status": "ok"})
}

func (h *Handler) apiRetry(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	m, c, err := h.Store.GetMessageForRetry(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	res, sendErr := h.TwilioSender.SendText(r.Context(), c.GuestPhone, m.Body)
	if sendErr != nil {
		errorCode := res.ErrorCode
		errorMsg := res.ErrorMessage
		if errorMsg == "" {
			errorMsg = sendErr.Error()
		}
		_, _ = h.Store.SaveOutbound(r.Context(), c.ID, m.Body, "failed", "", strPtr(errorCode), strPtr(errorMsg))
	} else {
		_, _ = h.Store.SaveOutbound(r.Context(), c.ID, m.Body, "sent", res.ProviderMessageID, nil, nil)
	}
	if strings.HasPrefix(r.URL.Path, "/ops/") {
		http.Redirect(w, r, "/ops/conversations/"+c.ID, http.StatusSeeOther)
		return
	}
	writeJSON(w, map[string]any{"status": "ok"})
}

func (h *Handler) opsList(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListConversations(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = h.Templates.ExecuteTemplate(w, "ops_list.html", map[string]any{"Conversations": items})
}

func (h *Handler) opsDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, msgs, err := h.Store.GetConversation(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = h.Templates.ExecuteTemplate(w, "ops_detail.html", map[string]any{"Conversation": c, "Messages": msgs})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func strPtr(v string) *string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return &v
}

