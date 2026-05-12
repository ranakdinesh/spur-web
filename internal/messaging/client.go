package messaging

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type ProviderConfig struct {
	ID            string `json:"ID"`
	Channel       string `json:"Channel"`
	Provider      string `json:"Provider"`
	IsActive      bool   `json:"IsActive"`
	PhoneNumberID string `json:"PhoneNumberID"`
	WABAID        string `json:"WABAID"`
	BusinessID    string `json:"BusinessID"`
	DisplayPhone  string `json:"DisplayPhone"`
	FromEmail     string `json:"FromEmail"`
	FromName      string `json:"FromName"`
	ReplyToEmail  string `json:"ReplyToEmail"`
	SMSSenderID   string `json:"SMSSenderID"`
	CreatedAt     string `json:"CreatedAt"`
	UpdatedAt     string `json:"UpdatedAt"`
}

type WhatsAppProfileImportInput struct {
	Provider      string
	BusinessID    string
	WABAID        string
	PhoneNumberID string
	DisplayPhone  string
	AccessToken   string
	AppSecret     string
	WebhookSecret string
	IsActive      bool
}

type Template struct {
	ID        string `json:"ID"`
	Channel   string `json:"Channel"`
	Name      string `json:"Name"`
	Language  string `json:"Language"`
	Category  string `json:"Category"`
	Status    string `json:"Status"`
	CreatedAt string `json:"CreatedAt"`
}

type Contact struct {
	ID        string   `json:"ID"`
	Phone     *string  `json:"Phone"`
	Email     *string  `json:"Email"`
	Name      *string  `json:"Name"`
	Tags      []string `json:"Tags"`
	CreatedAt string   `json:"CreatedAt"`
}

type Campaign struct {
	ID        string `json:"ID"`
	Name      string `json:"Name"`
	Channel   string `json:"Channel"`
	Status    string `json:"Status"`
	CreatedAt string `json:"CreatedAt"`
}

type Message struct {
	ID           string  `json:"ID"`
	Channel      string  `json:"Channel"`
	Direction    string  `json:"Direction"`
	Recipient    string  `json:"Recipient"`
	Sender       string  `json:"Sender"`
	MessageType  string  `json:"MessageType"`
	TemplateName *string `json:"TemplateName"`
	Status       string  `json:"Status"`
	CreatedAt    string  `json:"CreatedAt"`
}

type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ListResult[T any] struct {
	Items []T
	Meta  Pagination
}

type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Meta    *Pagination     `json:"meta"`
	Error   *apiErrorDetail `json:"error"`
}

type apiErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

func NewClientFromEnv() *Client {
	base := envOr("SPUR_MESSAGING_URL", "")
	if base == "" {
		base = strings.TrimRight(envOr("SPUR_API_URL", envOr("SPUR_IDENTITY_URL", envOr("IDENTITY_API_URL", "http://localhost:9090"))), "/") + "/messaging"
	}
	return NewClient(base)
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (c *Client) ListProviders(ctx context.Context, accessToken string) (ListResult[ProviderConfig], error) {
	return listJSON[ProviderConfig](c, ctx, accessToken, "/providers")
}

func (c *Client) ImportWhatsAppProfile(ctx context.Context, accessToken string, input WhatsAppProfileImportInput) (*ProviderConfig, error) {
	provider := strings.TrimSpace(input.Provider)
	if provider == "" {
		provider = "meta_cloud"
	}
	credentials := map[string]string{}
	if strings.TrimSpace(input.AccessToken) != "" {
		credentials["access_token"] = strings.TrimSpace(input.AccessToken)
	}
	if strings.TrimSpace(input.AppSecret) != "" {
		credentials["app_secret"] = strings.TrimSpace(input.AppSecret)
	}
	credentialBytes, err := json.Marshal(credentials)
	if err != nil {
		return nil, err
	}
	req := map[string]any{
		"Channel":       "whatsapp",
		"Provider":      provider,
		"Credentials":   base64.StdEncoding.EncodeToString(credentialBytes),
		"WebhookSecret": strings.TrimSpace(input.WebhookSecret),
		"IsActive":      input.IsActive,
		"PhoneNumberID": strings.TrimSpace(input.PhoneNumberID),
		"WABAID":        strings.TrimSpace(input.WABAID),
		"BusinessID":    strings.TrimSpace(input.BusinessID),
		"DisplayPhone":  strings.TrimSpace(input.DisplayPhone),
	}
	var result ProviderConfig
	if err := c.doJSON(ctx, http.MethodPost, "/providers", accessToken, req, &result, nil); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListTemplates(ctx context.Context, accessToken string) (ListResult[Template], error) {
	return listJSON[Template](c, ctx, accessToken, "/templates?per_page=5")
}

func (c *Client) ListContacts(ctx context.Context, accessToken string) (ListResult[Contact], error) {
	return listJSON[Contact](c, ctx, accessToken, "/contacts?per_page=5")
}

func (c *Client) ListCampaigns(ctx context.Context, accessToken string) (ListResult[Campaign], error) {
	return listJSON[Campaign](c, ctx, accessToken, "/campaigns?per_page=5")
}

func (c *Client) ListMessages(ctx context.Context, accessToken string) (ListResult[Message], error) {
	return listJSON[Message](c, ctx, accessToken, "/messages?per_page=5")
}

func (c *Client) DashboardOverview(ctx context.Context, accessToken string) (map[string]any, error) {
	var result map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/analytics/overview", accessToken, nil, &result, nil); err != nil {
		return nil, err
	}
	return result, nil
}

func listJSON[T any](c *Client, ctx context.Context, accessToken string, path string) (ListResult[T], error) {
	var items []T
	var meta Pagination
	if err := c.doJSON(ctx, http.MethodGet, path, accessToken, nil, &items, &meta); err != nil {
		return ListResult[T]{}, err
	}
	return ListResult[T]{Items: items, Meta: meta}, nil
}

func (c *Client) doJSON(ctx context.Context, method string, path string, bearerToken string, body any, out any, meta *Pagination) error {
	target, err := c.targetURL(path)
	if err != nil {
		return err
	}

	var payload io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("messaging service unavailable: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(data) == 0 {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("messaging request failed (%d): empty response", resp.StatusCode)
		}
		return nil
	}

	var envelope apiResponse
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("messaging response was not valid JSON: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !envelope.Success {
		return messagingError(resp.StatusCode, envelope)
	}
	if meta != nil && envelope.Meta != nil {
		*meta = *envelope.Meta
	}
	if out == nil || len(envelope.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return fmt.Errorf("messaging data shape changed: %w", err)
	}
	return nil
}

func (c *Client) targetURL(path string) (string, error) {
	if strings.Contains(path, "?") {
		parts := strings.SplitN(path, "?", 2)
		target, err := url.JoinPath(c.baseURL, strings.TrimLeft(parts[0], "/"))
		if err != nil {
			return "", err
		}
		return target + "?" + parts[1], nil
	}
	return url.JoinPath(c.baseURL, strings.TrimLeft(path, "/"))
}

func messagingError(status int, response apiResponse) error {
	if response.Error != nil {
		if response.Error.Field != "" && response.Error.Message != "" {
			return fmt.Errorf("%s: %s", response.Error.Field, response.Error.Message)
		}
		if response.Error.Message != "" {
			return errors.New(response.Error.Message)
		}
		if response.Error.Code != "" {
			return errors.New(response.Error.Code)
		}
	}
	return fmt.Errorf("messaging request failed (%d)", status)
}

func envOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
