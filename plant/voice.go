package plant

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Voice sends no plant data. Only a constrained choice of local flavor text
// crosses into the UI. This method never takes the simulation lock.
func (s *Session) Voice(endpoint, model string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || model == "" || len(model) > 128 {
		return ""
	}
	host := u.Hostname()
	if host != "127.0.0.1" && host != "::1" && host != "localhost" {
		return ""
	}
	if host == "localhost" {
		if u.Port() == "" {
			return ""
		}
		u.Host = "127.0.0.1:" + u.Port()
	}
	if u.Path != "/v1" && u.Path != "/v1/" {
		return ""
	}
	u.Path = "/v1/chat/completions"
	request, _ := json.Marshal(map[string]any{"model": model, "max_tokens": 8, "messages": []map[string]string{{"role": "user", "content": "Choose a shift manager voice for a factory game. Reply with exactly one word: steady, warm, or direct."}}})
	client := http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Post(u.String(), "application/json", bytes.NewReader(request))
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var reply struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&reply) != nil || len(reply.Choices) == 0 {
		return ""
	}
	return map[string]string{"steady": "One thing at a time.", "direct": "Here’s my read.", "warm": "Good to see you on the floor."}[strings.TrimSpace(reply.Choices[0].Message.Content)]
}
