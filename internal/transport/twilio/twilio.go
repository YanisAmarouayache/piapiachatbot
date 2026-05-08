package twilio

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"hotel-whatsapp-poc-go/internal/domain"
)

func ParseIncoming(r *http.Request) (domain.InboundMessage, error) {
	if err := r.ParseForm(); err != nil {
		return domain.InboundMessage{}, err
	}
	payload := r.PostForm.Encode()
	msg := domain.InboundMessage{
		Provider:          "twilio",
		ProviderMessageID: r.PostForm.Get("MessageSid"),
		From:              r.PostForm.Get("From"),
		To:                r.PostForm.Get("To"),
		Timestamp:         time.Now().UTC(),
		Type:              "text",
		Text:              r.PostForm.Get("Body"),
		RawPayload:        []byte(payload),
	}
	return msg, nil
}

type Sender struct {
	AccountSID string
	AuthToken  string
	From       string
	Client     *http.Client
}

type SendResult struct {
	ProviderMessageID string
	ErrorCode         string
	ErrorMessage      string
}

func (s *Sender) SendText(ctx context.Context, to, body string) (SendResult, error) {
	if s.Client == nil {
		s.Client = &http.Client{Timeout: 10 * time.Second}
	}
	form := url.Values{}
	form.Set("To", to)
	form.Set("From", s.From)
	form.Set("Body", body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twilio.com/2010-04-01/Accounts/"+s.AccountSID+"/Messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return SendResult{}, err
	}
	req.SetBasicAuth(s.AccountSID, s.AuthToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.Client.Do(req)
	if err != nil {
		return SendResult{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	type twilioResp struct {
		SID     string `json:"sid"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	parsed := twilioResp{}
	_ = json.Unmarshal(b, &parsed)

	if resp.StatusCode >= 300 {
		return SendResult{ErrorCode: intToString(parsed.Code), ErrorMessage: parsed.Message}, io.ErrUnexpectedEOF
	}
	return SendResult{ProviderMessageID: parsed.SID}, nil
}

func intToString(v int) string {
	if v == 0 {
		return ""
	}
	return strconv.Itoa(v)
}

func ValidateSignature(fullURL, authToken, signature string, form url.Values) bool {
	if signature == "" || authToken == "" {
		return false
	}
	var keys []string
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	base := fullURL
	for _, k := range keys {
		base += k + form.Get(k)
	}
	mac := hmac.New(sha1.New, []byte(authToken))
	mac.Write([]byte(base))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
