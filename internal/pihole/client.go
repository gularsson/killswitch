package pihole

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL  string
	password string
	group    string
	http     *http.Client
}

func New(baseURL, password, group string) *Client {
	return &Client{
		baseURL:  baseURL,
		password: password,
		group:    group,
		http:     &http.Client{Timeout: 10 * time.Second},
	}
}

type authResponse struct {
	Session struct {
		SID  string `json:"sid"`
		CSRF string `json:"csrf"`
		Valid bool   `json:"valid"`
	} `json:"session"`
}

func (c *Client) login() (sid, csrf string, err error) {
	body, _ := json.Marshal(map[string]string{"password": c.password})
	resp, err := c.http.Post(c.baseURL+"/api/auth", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", "", fmt.Errorf("pihole auth: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("pihole auth failed: status %d: %s", resp.StatusCode, b)
	}
	var ar authResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return "", "", fmt.Errorf("pihole auth decode: %w", err)
	}
	if !ar.Session.Valid {
		return "", "", fmt.Errorf("pihole auth: invalid session (wrong password?)")
	}
	return ar.Session.SID, ar.Session.CSRF, nil
}

func (c *Client) logout(sid string) {
	req, _ := http.NewRequest(http.MethodDelete, c.baseURL+"/api/auth/"+sid, nil)
	resp, err := c.http.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

func (c *Client) setGroupEnabled(enabled bool) error {
	sid, csrf, err := c.login()
	if err != nil {
		return err
	}
	defer c.logout(sid)

	body, _ := json.Marshal(map[string]bool{"enabled": enabled})
	req, err := http.NewRequest(http.MethodPut,
		fmt.Sprintf("%s/api/groups/%s", c.baseURL, c.group),
		bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("pihole patch request: %w", err)
	}
	// Pi-hole v6 uses sid as the CSRF token; csrf field may be absent in some builds.
	csrfToken := csrf
	if csrfToken == "" {
		csrfToken = sid
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-FTL-SID", csrfToken)
	req.AddCookie(&http.Cookie{Name: "SID", Value: sid})

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("pihole patch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("pihole patch failed: status %d: %s", resp.StatusCode, b)
	}
	return nil
}

func (c *Client) Enable() error  { return c.setGroupEnabled(true) }
func (c *Client) Disable() error { return c.setGroupEnabled(false) }
