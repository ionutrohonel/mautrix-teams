package teamsconnector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Graph struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	BaseURL      string

	mu        sync.Mutex
	token     string
	expiresAt time.Time
	client    *http.Client
}

type tokenResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type graphMsgBody struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type graphSendMessageReq struct {
	Body graphMsgBody `json:"body"`
}

type graphMessage struct {
	ID               string    `json:"id"`
	CreatedDateTime  time.Time `json:"createdDateTime"`
	LastModifiedDate time.Time `json:"lastModifiedDateTime"`
}

func NewGraph(c Config) *Graph {
	base := c.GraphBaseURL
	if base == "" {
		base = "https://graph.microsoft.com"
	}
	return &Graph{TenantID: c.TenantID, ClientID: c.ClientID, ClientSecret: c.ClientSecret, BaseURL: base, client: &http.Client{Timeout: 15 * time.Second}}
}

func (g *Graph) Token(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if time.Until(g.expiresAt) > 60*time.Second && g.token != "" {
		return g.token, nil
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", g.ClientID)
	form.Set("client_secret", g.ClientSecret)
	form.Set("scope", "https://graph.microsoft.com/.default")
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://login.microsoftonline.com/"+g.TenantID+"/oauth2/v2.0/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token request failed: %s: %s", resp.Status, string(b))
	}
	var tr tokenResp
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}
	g.token = tr.AccessToken
	// Set expiry conservatively 30s earlier
	g.expiresAt = time.Now().Add(time.Duration(tr.ExpiresIn-30) * time.Second)
	return g.token, nil
}

func (g *Graph) SendMessage(ctx context.Context, chatID, text string) (id string, created time.Time, err error) {
	if chatID == "" {
		return "", time.Time{}, fmt.Errorf("chatID is empty")
	}
	tok, err := g.Token(ctx)
	if err != nil {
		return "", time.Time{}, err
	}
	body, _ := json.Marshal(graphSendMessageReq{Body: graphMsgBody{ContentType: "text", Content: text}})
	url := strings.TrimRight(g.BaseURL, "/") + "/v1.0/chats/" + url.PathEscape(chatID) + "/messages"
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(resp.Body)
		return "", time.Time{}, fmt.Errorf("send failed: %s: %s", resp.Status, string(b))
	}
	var gm graphMessage
	if err := json.NewDecoder(resp.Body).Decode(&gm); err != nil {
		return "", time.Time{}, err
	}
	return gm.ID, gm.CreatedDateTime, nil
}
