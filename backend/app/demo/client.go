// Package demo runs JongMe without a Facebook app.
//
// Client stands in for the Facebook Graph API: it answers the OAuth, user and
// page calls with a fixed demo user and page, and keeps every message the bot
// sends in an in-memory outbox instead of delivering it to Messenger. The chat
// simulator in the frontend reads that outbox.
package demo

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"jongme/app/network"
)

const (
	UserID        = "demo-owner"
	UserName      = "Demo Owner"
	UserToken     = "demo-user-token"
	PageID        = "100000000000001"
	PageName      = "JongMe Demo Salon"
	PageToken     = "demo-page-token"
	CustomerPSID  = "demo-customer"
	graphEndpoint = "graph.facebook.com"
)

// OutboxMessage is one message the bot sent, as Messenger would have received it.
type OutboxMessage struct {
	Seq       int                    `json:"seq"`
	Recipient string                 `json:"recipient"`
	Message   map[string]interface{} `json:"message"`
	SentAt    time.Time              `json:"sent_at"`
}

type Client struct {
	mu     sync.Mutex
	outbox []OutboxMessage
}

func NewClient() *Client {
	return &Client{}
}

// Messages returns the messages sent to recipient with a sequence number above after.
func (c *Client) Messages(recipient string, after int) []OutboxMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []OutboxMessage{}
	for _, m := range c.outbox {
		if m.Recipient == recipient && m.Seq > after {
			out = append(out, m)
		}
	}
	return out
}

func (c *Client) Get(url string) network.Response {
	path := graphPath(url)
	switch {
	case strings.HasPrefix(path, "oauth/access_token"):
		return ok(map[string]interface{}{"access_token": UserToken})
	case strings.HasPrefix(path, "me/accounts"):
		return ok(map[string]interface{}{
			"data": []interface{}{map[string]interface{}{"id": PageID, "name": PageName}},
		})
	case strings.HasPrefix(path, "me?"):
		return ok(map[string]interface{}{"id": UserID, "name": UserName})
	case strings.HasPrefix(path, PageID):
		return ok(map[string]interface{}{"id": PageID, "name": PageName, "access_token": PageToken})
	}
	return network.Response{Err: fmt.Errorf("demo client: unhandled GET %s", path)}
}

func (c *Client) Post(body interface{}, url string) network.Response {
	if strings.HasPrefix(graphPath(url), "me/messages") {
		return c.record(body)
	}
	// subscribed_apps and messenger_profile: nothing to set up without Facebook.
	return ok(map[string]interface{}{"success": true})
}

func (c *Client) PostJSON(body interface{}, url string) network.Response { return c.Post(body, url) }

func (c *Client) PostFormData(body interface{}, url string) network.Response {
	return c.Post(body, url)
}

func (c *Client) NewRequest(url, method string, header map[string]string) network.Response {
	if method == "POST" {
		return c.Post(nil, url)
	}
	return c.Get(url)
}

func (c *Client) GetWithoutJSON(url string) ([]byte, error) {
	return nil, fmt.Errorf("demo client: unhandled GET %s", url)
}

func (c *Client) record(body interface{}) network.Response {
	// Round-trip through JSON so the outbox holds exactly what Messenger would receive.
	raw, err := json.Marshal(body)
	if err != nil {
		return network.Response{Err: err}
	}
	var msg struct {
		Recipient struct {
			ID string `json:"id"`
		} `json:"recipient"`
		Message map[string]interface{} `json:"message"`
	}
	if err := json.Unmarshal(raw, &msg); err != nil {
		return network.Response{Err: err}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	seq := len(c.outbox) + 1
	c.outbox = append(c.outbox, OutboxMessage{
		Seq:       seq,
		Recipient: msg.Recipient.ID,
		Message:   msg.Message,
		SentAt:    time.Now(),
	})
	return ok(map[string]interface{}{"recipient_id": msg.Recipient.ID, "message_id": fmt.Sprintf("demo-mid-%d", seq)})
}

// graphPath strips the Graph API host and version: ".../v5.0/me/accounts?x" -> "me/accounts?x".
func graphPath(url string) string {
	i := strings.Index(url, graphEndpoint)
	if i < 0 {
		return url
	}
	rest := strings.TrimLeft(url[i+len(graphEndpoint):], "/")
	if slash := strings.Index(rest, "/"); slash >= 0 && strings.HasPrefix(rest, "v") {
		rest = rest[slash+1:]
	}
	return strings.TrimLeft(rest, "/")
}

func ok(body map[string]interface{}) network.Response {
	return network.Response{Response: body}
}
