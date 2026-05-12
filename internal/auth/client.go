package auth

import (
	"bytes"
	"context"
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

const (
	AccessCookieName  = "spur_access_token"
	RefreshCookieName = "spur_refresh_token"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type CurrentUser struct {
	ID           string   `json:"id"`
	FirstName    string   `json:"first_name"`
	LastName     string   `json:"last_name"`
	Email        string   `json:"email"`
	TenantID     string   `json:"tenant_id"`
	IsSuperAdmin bool     `json:"is_super_admin"`
	Roles        []string `json:"roles"`
	Permissions  []string `json:"permissions"`
}

type RegisterTenantInput struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	CompanyName string `json:"company_name"`
	Email       string `json:"email"`
	Mobile      string `json:"mobile,omitempty"`
	Password    string `json:"password"`
	AutoVerify  bool   `json:"auto_verify,omitempty"`
}

type RegisteredTenantResult struct {
	Tenant any `json:"Tenant"`
	User   any `json:"User"`
}

type IdentityUser struct {
	ID                         string `json:"id"`
	TenantID                   string `json:"tenant_id"`
	CreatedByUserID            string `json:"created_by_user_id,omitempty"`
	FirstName                  string `json:"first_name"`
	LastName                   string `json:"last_name"`
	Mobile                     string `json:"mobile"`
	Email                      string `json:"email"`
	IsSuperAdmin               bool   `json:"is_super_admin"`
	AuthzVersion               int    `json:"authz_version"`
	IsActive                   bool   `json:"is_active"`
	IsLocked                   bool   `json:"is_locked"`
	CreatedAt                  string `json:"created_at"`
	UpdatedAt                  string `json:"updated_at"`
	EmailVerifiedAt            string `json:"email_verified_at,omitempty"`
	MobileVerifiedAt           string `json:"mobile_verified_at,omitempty"`
	VerifiedAt                 string `json:"verified_at,omitempty"`
	VerificationGracePeriodEnd string `json:"verification_grace_period_end,omitempty"`
}

type CreateIdentityUserInput struct {
	TenantID  string   `json:"tenant_id,omitempty"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Email     string   `json:"email"`
	Mobile    string   `json:"mobile,omitempty"`
	Password  string   `json:"password"`
	Roles     []string `json:"roles,omitempty"`
}

type UpdateIdentityUserInput struct {
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Mobile    string   `json:"mobile,omitempty"`
	Roles     []string `json:"roles,omitempty"`
}

type IdentityRole struct {
	ID          string  `json:"id"`
	TenantID    string  `json:"tenant_id"`
	Name        string  `json:"name"`
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`
	IsSystem    bool    `json:"is_system"`
	CreatedAt   string  `json:"created_at"`
}

type IdentityTenant struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Kind             string `json:"kind"`
	SubscriptionPlan string `json:"subscription_plan,omitempty"`
	TrialEndsAt      string `json:"trial_ends_at,omitempty"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

type IdentityTenantStats struct {
	TotalUsers   int `json:"total_users"`
	ActiveUsers  int `json:"active_users"`
	LockedUsers  int `json:"locked_users"`
	TenantAdmins int `json:"tenant_admins"`
}

type IdentityModule struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type CreateIdentityTenantInput struct {
	Name string `json:"name"`
}

type CreateIdentityModuleInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateIdentityPermissionInput struct {
	ModuleID    string `json:"module_id"`
	Module      string `json:"module"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

type IdentityPermission struct {
	ID          string `json:"id"`
	ModuleID    string `json:"module_id"`
	Module      string `json:"module"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

type IdentityRoleTemplate struct {
	ID          string               `json:"id"`
	ModuleID    string               `json:"module_id"`
	ModuleCode  string               `json:"module_code"`
	Name        string               `json:"name"`
	Code        string               `json:"code"`
	Description string               `json:"description,omitempty"`
	CreatedAt   string               `json:"created_at"`
	Permissions []IdentityPermission `json:"permissions,omitempty"`
}

type CreateIdentityRoleInput struct {
	Name          string   `json:"name"`
	Code          *string  `json:"code,omitempty"`
	Description   *string  `json:"description,omitempty"`
	PermissionIDs []string `json:"permission_ids,omitempty"`
}

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func NewClientFromEnv() *Client {
	return NewClient(envOr("SPUR_IDENTITY_URL", envOr("IDENTITY_API_URL", "http://localhost:9090")))
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (c *Client) Login(ctx context.Context, identifier string, password string) (*TokenPair, error) {
	var result TokenPair
	err := c.doJSON(ctx, http.MethodPost, "/auth/login", "", map[string]string{
		"identifier": identifier,
		"password":   password,
	}, &result)
	if err != nil {
		return nil, err
	}
	if err := result.Validate(); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) RegisterTenant(ctx context.Context, input RegisterTenantInput) (*RegisteredTenantResult, error) {
	var result RegisteredTenantResult
	if err := c.doJSON(ctx, http.MethodPost, "/auth/register", "", input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) RequestPasswordReset(ctx context.Context, email string) error {
	return c.doJSON(ctx, http.MethodPost, "/auth/password/reset/request", "", map[string]string{
		"email": email,
	}, nil)
}

func (c *Client) ResetPassword(ctx context.Context, token string, password string) error {
	return c.doJSON(ctx, http.MethodPost, "/auth/password/reset/confirm", "", map[string]string{
		"token":    token,
		"password": password,
	}, nil)
}

func (c *Client) RequestOTP(ctx context.Context, identifier string, channel string) error {
	return c.doJSON(ctx, http.MethodPost, "/auth/otp/request", "", map[string]string{
		"identifier": identifier,
		"channel":    channel,
	}, nil)
}

func (c *Client) ResendOTP(ctx context.Context, identifier string, channel string) error {
	return c.doJSON(ctx, http.MethodPost, "/auth/otp/resend", "", map[string]string{
		"identifier": identifier,
		"channel":    channel,
	}, nil)
}

func (c *Client) VerifyOTP(ctx context.Context, identifier string, code string) (*TokenPair, error) {
	var result TokenPair
	if err := c.doJSON(ctx, http.MethodPost, "/auth/otp/verify", "", map[string]string{
		"identifier": identifier,
		"code":       code,
	}, &result); err != nil {
		return nil, err
	}
	if err := result.Validate(); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) RequestMagicLink(ctx context.Context, identifier string) error {
	return c.doJSON(ctx, http.MethodPost, "/auth/magic-link/request", "", map[string]string{
		"identifier": identifier,
	}, nil)
}

func (c *Client) VerifyMagicLink(ctx context.Context, token string) (*TokenPair, error) {
	var result TokenPair
	if err := c.doJSON(ctx, http.MethodGet, "/auth/magic-link/verify?token="+url.QueryEscape(token), "", nil, &result); err != nil {
		return nil, err
	}
	if err := result.Validate(); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CurrentUser(ctx context.Context, accessToken string) (*CurrentUser, error) {
	var result CurrentUser
	if err := c.doJSON(ctx, http.MethodGet, "/auth/me", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListUsers(ctx context.Context, accessToken string) ([]IdentityUser, error) {
	var result []IdentityUser
	if err := c.doJSON(ctx, http.MethodGet, "/users/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) ListTenants(ctx context.Context, accessToken string) ([]IdentityTenant, error) {
	var result []IdentityTenant
	if err := c.doJSON(ctx, http.MethodGet, "/tenants/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) CreateTenant(ctx context.Context, accessToken string, input CreateIdentityTenantInput) (*IdentityTenant, error) {
	var result IdentityTenant
	if err := c.doJSON(ctx, http.MethodPost, "/tenants/", accessToken, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTenantStats(ctx context.Context, accessToken string, tenantID string) (*IdentityTenantStats, error) {
	var result IdentityTenantStats
	if err := c.doJSON(ctx, http.MethodGet, "/tenants/"+url.PathEscape(tenantID)+"/stats", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CreateUser(ctx context.Context, accessToken string, input CreateIdentityUserInput) (*IdentityUser, error) {
	var result IdentityUser
	if err := c.doJSON(ctx, http.MethodPost, "/users/", accessToken, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateUser(ctx context.Context, accessToken string, userID string, input UpdateIdentityUserInput) error {
	return c.doJSON(ctx, http.MethodPut, "/users/"+url.PathEscape(userID)+"/", accessToken, input, nil)
}

func (c *Client) SetUserLock(ctx context.Context, accessToken string, userID string, locked bool) error {
	return c.doJSON(ctx, http.MethodPut, "/users/"+url.PathEscape(userID)+"/lock", accessToken, map[string]bool{
		"is_locked": locked,
	}, nil)
}

func (c *Client) UpdateUserPassword(ctx context.Context, accessToken string, userID string, password string) error {
	return c.doJSON(ctx, http.MethodPut, "/users/"+url.PathEscape(userID)+"/password", accessToken, map[string]string{
		"password": password,
	}, nil)
}

func (c *Client) ListModules(ctx context.Context, accessToken string) ([]IdentityModule, error) {
	var result []IdentityModule
	if err := c.doJSON(ctx, http.MethodGet, "/modules/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) CreateModule(ctx context.Context, accessToken string, input CreateIdentityModuleInput) (*IdentityModule, error) {
	var result IdentityModule
	if err := c.doJSON(ctx, http.MethodPost, "/modules/", accessToken, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CreatePermission(ctx context.Context, accessToken string, input CreateIdentityPermissionInput) (*IdentityPermission, error) {
	var result IdentityPermission
	if err := c.doJSON(ctx, http.MethodPost, "/permissions/", accessToken, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListTenantModules(ctx context.Context, accessToken string, tenantID string) ([]IdentityModule, error) {
	var result []IdentityModule
	if err := c.doJSON(ctx, http.MethodGet, "/tenants/"+url.PathEscape(tenantID)+"/modules/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) EnableTenantModule(ctx context.Context, accessToken string, tenantID string, moduleID string) error {
	return c.doJSON(ctx, http.MethodPost, "/tenants/"+url.PathEscape(tenantID)+"/modules/"+url.PathEscape(moduleID)+"/", accessToken, nil, nil)
}

func (c *Client) DisableTenantModule(ctx context.Context, accessToken string, tenantID string, moduleID string) error {
	return c.doJSON(ctx, http.MethodDelete, "/tenants/"+url.PathEscape(tenantID)+"/modules/"+url.PathEscape(moduleID)+"/", accessToken, nil, nil)
}

func (c *Client) ListRoles(ctx context.Context, accessToken string) ([]IdentityRole, error) {
	var result []IdentityRole
	if err := c.doJSON(ctx, http.MethodGet, "/roles/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) CreateRole(ctx context.Context, accessToken string, input CreateIdentityRoleInput) (*IdentityRole, error) {
	var result IdentityRole
	if err := c.doJSON(ctx, http.MethodPost, "/roles/", accessToken, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListPermissions(ctx context.Context, accessToken string) ([]IdentityPermission, error) {
	var result []IdentityPermission
	if err := c.doJSON(ctx, http.MethodGet, "/permissions/", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) ListTenantPermissions(ctx context.Context, accessToken string, tenantID string) ([]IdentityPermission, error) {
	var result []IdentityPermission
	if err := c.doJSON(ctx, http.MethodGet, "/tenants/"+url.PathEscape(tenantID)+"/permissions", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) ListTenantRoleTemplates(ctx context.Context, accessToken string, tenantID string) ([]IdentityRoleTemplate, error) {
	var result []IdentityRoleTemplate
	if err := c.doJSON(ctx, http.MethodGet, "/tenants/"+url.PathEscape(tenantID)+"/role-templates", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) InstantiateRoleTemplate(ctx context.Context, accessToken string, tenantID string, templateID string) (*IdentityRole, error) {
	var result IdentityRole
	if err := c.doJSON(ctx, http.MethodPost, "/tenants/"+url.PathEscape(tenantID)+"/role-templates/"+url.PathEscape(templateID)+"/instantiate", accessToken, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) doJSON(ctx context.Context, method string, path string, bearerToken string, body any, out any) error {
	target, err := url.JoinPath(c.baseURL, strings.TrimLeft(path, "/"))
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
		return fmt.Errorf("identity service unavailable: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return identityError(resp.StatusCode, data)
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("identity response was not valid JSON: %w", err)
	}
	return nil
}

func identityError(status int, data []byte) error {
	var parsed apiError
	if err := json.Unmarshal(data, &parsed); err == nil {
		if parsed.Message != "" {
			return errors.New(parsed.Message)
		}
		if parsed.Error != "" {
			return errors.New(parsed.Error)
		}
	}
	if len(data) > 0 {
		return fmt.Errorf("identity request failed (%d): %s", status, strings.TrimSpace(string(data)))
	}
	return fmt.Errorf("identity request failed (%d)", status)
}

func envOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (t *TokenPair) Validate() error {
	if t.AccessToken == "" || t.RefreshToken == "" {
		return errors.New("identity login did not return both access and refresh tokens")
	}
	if t.ExpiresIn <= 0 {
		t.ExpiresIn = 15 * 60
	}
	return nil
}
