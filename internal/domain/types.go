package domain

import "time"

type InboundMessage struct {
	Provider          string
	ProviderMessageID string
	From              string
	To                string
	Timestamp         time.Time
	Type              string
	Text              string
	RawPayload        []byte
}

type OutboundMessage struct {
	ConversationID string
	To             string
	Text           string
	IdempotencyKey string
}

type ChatDecision struct {
	Action string
	Text   string
	Reason string
}

type Conversation struct {
	ID         string
	GuestID    string
	GuestPhone string
	Status     string
	AssignedTo string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Message struct {
	ID                string
	ConversationID    string
	Direction         string
	Provider          string
	ProviderMessageID *string
	Body              string
	Status            string
	ErrorCode         *string
	ErrorMessage      *string
	CreatedAt         time.Time
}

type FAQEntry struct {
	Slug     string `json:"slug"`
	Language string `json:"language"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
