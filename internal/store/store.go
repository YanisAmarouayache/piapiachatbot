package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotel-whatsapp-poc-go/internal/domain"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dbURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) UpsertFAQFromFile(ctx context.Context, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var entries []domain.FAQEntry
	if err := json.Unmarshal(b, &entries); err != nil {
		return err
	}
	for _, e := range entries {
		_, err := s.pool.Exec(ctx, `
		insert into faq_entries(id, slug, language, question, answer, enabled)
		values($1,$2,$3,$4,$5,true)
		on conflict (slug) do update set
		language=excluded.language, question=excluded.question, answer=excluded.answer, enabled=true
		`, uuid.NewString(), e.Slug, e.Language, e.Question, e.Answer)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) FAQByLanguage(ctx context.Context, language string) ([]domain.FAQEntry, error) {
	rows, err := s.pool.Query(ctx, `select slug, language, question, answer from faq_entries where enabled=true and language=$1`, language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.FAQEntry
	for rows.Next() {
		var e domain.FAQEntry
		if err := rows.Scan(&e.Slug, &e.Language, &e.Question, &e.Answer); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) EnsureGuestAndConversation(ctx context.Context, phone string) (domain.Conversation, error) {
	guestID := ""
	err := s.pool.QueryRow(ctx, `select id from guests where phone_e164=$1`, phone).Scan(&guestID)
	if err != nil {
		if err == pgx.ErrNoRows {
			guestID = uuid.NewString()
			_, err = s.pool.Exec(ctx, `insert into guests(id, phone_e164) values($1,$2)`, guestID, phone)
			if err != nil {
				return domain.Conversation{}, err
			}
		} else {
			return domain.Conversation{}, err
		}
	}

	var c domain.Conversation
	err = s.pool.QueryRow(ctx, `
	select c.id, c.guest_id, g.phone_e164, c.status, coalesce(c.assigned_to,''), c.created_at, c.updated_at
	from conversations c
	join guests g on g.id = c.guest_id
	where c.guest_id=$1 and c.status in ('open','handed_off')
	order by c.updated_at desc
	limit 1`, guestID).Scan(&c.ID, &c.GuestID, &c.GuestPhone, &c.Status, &c.AssignedTo, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		return c, nil
	}
	if err != pgx.ErrNoRows {
		return domain.Conversation{}, err
	}

	c.ID = uuid.NewString()
	c.GuestID = guestID
	c.GuestPhone = phone
	c.Status = "open"
	now := time.Now().UTC()
	c.CreatedAt, c.UpdatedAt = now, now
	_, err = s.pool.Exec(ctx, `insert into conversations(id, guest_id, status, created_at, updated_at) values($1,$2,'open',now(),now())`, c.ID, guestID)
	if err != nil {
		return domain.Conversation{}, err
	}
	return c, nil
}

func (s *Store) SaveInboundIfNew(ctx context.Context, conversationID string, in domain.InboundMessage) (string, bool, error) {
	id := uuid.NewString()
	var payload any
	if len(in.RawPayload) > 0 {
		_ = json.Unmarshal(in.RawPayload, &payload)
	}
	cmd, err := s.pool.Exec(ctx, `
	insert into messages(id, conversation_id, direction, provider, provider_message_id, body, status, raw_payload)
	values($1,$2,'inbound',$3,$4,$5,'received',$6)
	on conflict (provider, provider_message_id) where provider_message_id is not null do nothing
	`, id, conversationID, in.Provider, in.ProviderMessageID, in.Text, payload)
	if err != nil {
		return "", false, err
	}
	if cmd.RowsAffected() == 0 {
		return "", true, nil
	}
	_, _ = s.pool.Exec(ctx, `update conversations set updated_at=now() where id=$1`, conversationID)
	return id, false, nil
}

func (s *Store) SaveOutbound(ctx context.Context, conversationID, body, status, providerMsgID string, errCode, errMsg *string) (string, error) {
	id := uuid.NewString()
	_, err := s.pool.Exec(ctx, `
	insert into messages(id, conversation_id, direction, provider, provider_message_id, body, status, error_code, error_message)
	values($1,$2,'outbound','twilio',$3,$4,$5,$6,$7)
	`, id, conversationID, nullable(providerMsgID), body, status, errCode, errMsg)
	if err != nil {
		return "", err
	}
	_, _ = s.pool.Exec(ctx, `update conversations set updated_at=now() where id=$1`, conversationID)
	return id, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *Store) ListConversations(ctx context.Context) ([]domain.Conversation, error) {
	rows, err := s.pool.Query(ctx, `
	select c.id, c.guest_id, g.phone_e164, c.status, coalesce(c.assigned_to,''), c.created_at, c.updated_at
	from conversations c join guests g on g.id = c.guest_id
	order by c.updated_at desc limit 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Conversation
	for rows.Next() {
		var c domain.Conversation
		if err := rows.Scan(&c.ID, &c.GuestID, &c.GuestPhone, &c.Status, &c.AssignedTo, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetConversation(ctx context.Context, id string) (domain.Conversation, []domain.Message, error) {
	var c domain.Conversation
	err := s.pool.QueryRow(ctx, `
	select c.id, c.guest_id, g.phone_e164, c.status, coalesce(c.assigned_to,''), c.created_at, c.updated_at
	from conversations c join guests g on g.id=c.guest_id where c.id=$1`, id).
		Scan(&c.ID, &c.GuestID, &c.GuestPhone, &c.Status, &c.AssignedTo, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return domain.Conversation{}, nil, err
	}
	rows, err := s.pool.Query(ctx, `
	select id, conversation_id, direction, provider, provider_message_id, coalesce(body,''), status, error_code, error_message, created_at
	from messages where conversation_id=$1 order by created_at asc`, id)
	if err != nil {
		return domain.Conversation{}, nil, err
	}
	defer rows.Close()
	msgs := []domain.Message{}
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Direction, &m.Provider, &m.ProviderMessageID, &m.Body, &m.Status, &m.ErrorCode, &m.ErrorMessage, &m.CreatedAt); err != nil {
			return domain.Conversation{}, nil, err
		}
		msgs = append(msgs, m)
	}
	return c, msgs, rows.Err()
}

func (s *Store) SetHandoff(ctx context.Context, conversationID, assignedTo string) error {
	_, err := s.pool.Exec(ctx, `update conversations set status='handed_off', assigned_to=$2, updated_at=now() where id=$1`, conversationID, assignedTo)
	return err
}

func (s *Store) ReopenConversation(ctx context.Context, conversationID string) error {
	_, err := s.pool.Exec(ctx, `update conversations set status='open', assigned_to=null, updated_at=now() where id=$1`, conversationID)
	return err
}

func (s *Store) GetMessageForRetry(ctx context.Context, messageID string) (domain.Message, domain.Conversation, error) {
	var m domain.Message
	var c domain.Conversation
	err := s.pool.QueryRow(ctx, `
	select m.id,m.conversation_id,m.direction,m.provider,m.provider_message_id,coalesce(m.body,''),m.status,m.error_code,m.error_message,m.created_at,
	       c.id,c.guest_id,g.phone_e164,c.status,coalesce(c.assigned_to,''),c.created_at,c.updated_at
	from messages m
	join conversations c on c.id = m.conversation_id
	join guests g on g.id = c.guest_id
	where m.id=$1`, messageID).
		Scan(&m.ID, &m.ConversationID, &m.Direction, &m.Provider, &m.ProviderMessageID, &m.Body, &m.Status, &m.ErrorCode, &m.ErrorMessage, &m.CreatedAt,
			&c.ID, &c.GuestID, &c.GuestPhone, &c.Status, &c.AssignedTo, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return domain.Message{}, domain.Conversation{}, err
	}
	if m.Status != "failed" {
		return domain.Message{}, domain.Conversation{}, fmt.Errorf("message is not failed")
	}
	return m, c, nil
}
