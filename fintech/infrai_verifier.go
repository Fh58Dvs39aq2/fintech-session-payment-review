package fintech

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const infraiBaseURL = "https://api.infrai.cc"

type InfraiClient struct {
	key     string
	http    *http.Client
	sleep   func(time.Duration)
	retries int
}

func NewInfraiClient(key string, client *http.Client) *InfraiClient {
	return &InfraiClient{key: key, http: client, sleep: time.Sleep, retries: 3}
}

type captchaRequest struct {
	Token          string  `json:"token"`
	Vendor         string  `json:"vendor,omitempty"`
	IP             string  `json:"ip,omitempty"`
	Action         string  `json:"action,omitempty"`
	ScoreThreshold float64 `json:"score_threshold,omitempty"`
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func (c *InfraiClient) VerifyCaptcha(ctx context.Context, token, ip string) error {
	// infrai.captcha.verify keeps signup verification behind the same API credential.
	body, err := json.Marshal(captchaRequest{
		Token: token, Vendor: "turnstile", IP: ip, Action: "signup", ScoreThreshold: 0.7,
	})
	if err != nil {
		return err
	}

	for attempt := 0; attempt < c.retries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, infraiBaseURL+"/v1/captcha/verify", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if attempt+1 == c.retries {
				return errors.New("captcha verification rate limited")
			}
			c.sleep(retryDelay(resp.Header.Get("Retry-After"), attempt))
			continue
		}

		var result envelope
		err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("decode captcha response: %w", err)
		}
		if !result.OK {
			return fmt.Errorf("captcha verification rejected: %s", compactError(result.Error))
		}
		return nil
	}
	return errors.New("captcha verification exhausted retries")
}

func retryDelay(header string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	return time.Duration(1<<attempt) * 250 * time.Millisecond
}

func compactError(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "request was not accepted"
	}
	return string(raw)
}
