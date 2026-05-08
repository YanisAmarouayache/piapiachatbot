package chat

import (
	"context"
	"regexp"
	"strings"

	"hotel-whatsapp-poc-go/internal/domain"
)

var punctuation = regexp.MustCompile(`[^\p{L}\p{N}\s-]`)

type LLM interface {
	Reply(ctx context.Context, userText string) (string, error)
}

type Engine struct {
	faqBySlug map[string]string
	llm       LLM
}

func NewEngine(faq []domain.FAQEntry, language string, llm LLM) *Engine {
	m := map[string]string{}
	for _, e := range faq {
		if e.Language == language {
			m[e.Slug] = e.Answer
		}
	}
	return &Engine{faqBySlug: m, llm: llm}
}

func (e *Engine) HandleInbound(ctx context.Context, text string) (intent string, decision domain.ChatDecision) {
	intent = detectIntent(text)
	if intent == "human" {
		return intent, domain.ChatDecision{Action: "handoff", Text: e.answerFor(intent), Reason: "guest_requested_human"}
	}
	if intent == "fallback" {
		if e.llm != nil {
			if out, err := e.llm.Reply(ctx, text); err == nil && strings.TrimSpace(out) != "" {
				return intent, domain.ChatDecision{Action: "reply", Text: out, Reason: "llm_fallback"}
			}
		}
		return intent, domain.ChatDecision{Action: "reply", Text: "Je peux vous aider pour le Wi-Fi, le parking, le check-in/check-out ou joindre la reception.", Reason: "fallback"}
	}
	return intent, domain.ChatDecision{Action: "reply", Text: e.answerFor(intent), Reason: "faq_match"}
}

func (e *Engine) answerFor(slug string) string {
	if a, ok := e.faqBySlug[slug]; ok {
		return a
	}
	return "Merci pour votre message. Notre equipe vous repondra rapidement."
}

func detectIntent(raw string) string {
	text := normalize(raw)
	checks := []struct {
		intent   string
		keywords []string
	}{
		{"wifi", []string{"wifi", "wi-fi", "internet"}},
		{"breakfast_hours", []string{"petit dejeuner", "petit-déjeuner", "breakfast"}},
		{"parking", []string{"parking", "garer"}},
		{"checkin_checkout", []string{"check in", "check-in", "check out", "check-out", "arrival", "departure"}},
		{"late_checkout", []string{"late checkout", "late check out"}},
		{"housekeeping", []string{"serviette", "menage", "ménage", "housekeeping"}},
		{"maintenance", []string{"clim", "tv", "broken", "maintenance"}},
		{"human", []string{"reception", "human", "someone", "agent"}},
	}
	for _, c := range checks {
		for _, k := range c.keywords {
			if strings.Contains(text, normalize(k)) {
				return c.intent
			}
		}
	}
	return "fallback"
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = punctuation.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}
