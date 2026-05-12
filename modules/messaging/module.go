package messaging

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"github.com/ranakdinesh/spur-web/internal/auth"
	msgapi "github.com/ranakdinesh/spur-web/internal/messaging"
	"github.com/ranakdinesh/spur-web/internal/registry"
	"github.com/ranakdinesh/spur-web/internal/shell"
	"github.com/ranakdinesh/spur-web/internal/theme"
)

const (
	permAnalyticsRead = "messaging:analytics:read"

	permProvidersRead      = "messaging:providers:read"
	permProvidersWrite     = "messaging:providers:write"
	permProvidersTest      = "messaging:providers:test"
	permProviderCredential = permProvidersWrite

	permTemplatesRead   = "messaging:templates:read"
	permTemplatesWrite  = "messaging:templates:write"
	permTemplatesSubmit = "messaging:templates:submit"

	permContactsRead          = "messaging:contacts:read"
	permContactsWrite         = "messaging:contacts:write"
	permContactsImport        = "messaging:contacts:import"
	permContactsManageConsent = "messaging:contacts:manage_consent"

	permSegmentsRead  = "messaging:segments:read"
	permSegmentsWrite = "messaging:segments:write"

	permCampaignsRead    = "messaging:campaigns:read"
	permCampaignsWrite   = "messaging:campaigns:write"
	permCampaignsExecute = "messaging:campaigns:execute"

	permMessagesRead     = "messaging:messages:read"
	permMessagesSend     = "messaging:messages:send"
	permMessagesSendBulk = "messaging:messages:send_bulk"

	permConversationsRead   = "messaging:conversations:read"
	permConversationsWrite  = "messaging:conversations:write"
	permConversationsAssign = "messaging:conversations:assign"

	permWebhooksRead   = "messaging:webhooks:read"
	permWebhooksWrite  = "messaging:webhooks:write"
	permWebhooksTest   = "messaging:webhooks:test"
	permWebhooksReplay = "messaging:webhooks:replay"

	permBillingRead   = "messaging:billing:read"
	permBillingManage = "messaging:billing:manage"
)

type messagingPageData struct {
	Title       string
	Active      string
	Description string
	Permission  string
	Cards       []messagingCard
	Dashboard   messagingDashboardData
	WhatsApp    *whatsAppProfileData
}

type messagingCard struct {
	Title       string
	Description string
	Status      string
	Permission  string
}

type messagingDashboardData struct {
	Enabled          bool
	CurrentUser      *auth.CurrentUser
	Providers        []msgapi.ProviderConfig
	Templates        msgapi.ListResult[msgapi.Template]
	Contacts         msgapi.ListResult[msgapi.Contact]
	Campaigns        msgapi.ListResult[msgapi.Campaign]
	Messages         msgapi.ListResult[msgapi.Message]
	OverviewLoaded   bool
	WhatsAppProvider *msgapi.ProviderConfig
	Statuses         []messagingAPIStatus
	MissingAPIs      []messagingCard
}

type messagingAPIStatus struct {
	Title   string
	Message string
	Kind    string
}

type whatsAppProfileData struct {
	Form            whatsAppProfileForm
	Providers       []msgapi.ProviderConfig
	ErrorMessage    string
	SuccessMessage  string
	APIStatus       string
	ActiveProfile   *msgapi.ProviderConfig
	ReadPermission  string
	WritePermission string
}

type whatsAppProfileForm struct {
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

var messagingClient = msgapi.NewClientFromEnv()

func init() {
	registry.Register(registry.WebModule{
		Code:        "spur-messaging",
		Name:        "Messaging",
		Description: "Messaging channels, templates, contacts, campaigns, delivery reports, and analytics.",
		Group:       "business",
		BasePath:    "/messaging",
		Icon:        "mail",
		Order:       20,
		Permissions: []registry.Permission{
			{Key: permAnalyticsRead, Description: "Read messaging dashboards, campaign reports, and delivery analytics."},
			{Key: permProvidersRead, Description: "Read messaging provider configuration."},
			{Key: permProvidersWrite, Description: "Create and update messaging provider credentials."},
			{Key: permProvidersTest, Description: "Send provider test messages."},
			{Key: permTemplatesRead, Description: "Read WhatsApp and email templates."},
			{Key: permTemplatesWrite, Description: "Create and update WhatsApp and email templates."},
			{Key: permTemplatesSubmit, Description: "Submit WhatsApp templates for provider approval and sync review state."},
			{Key: permContactsRead, Description: "Read contacts, segments, consent, unsubscribe, and suppression data."},
			{Key: permContactsWrite, Description: "Create, update, and delete contacts."},
			{Key: permContactsImport, Description: "Import contacts in bulk."},
			{Key: permContactsManageConsent, Description: "Manage opt-in, opt-out, unsubscribe, and suppression state."},
			{Key: permSegmentsRead, Description: "Read audience segments and resolved segment contacts."},
			{Key: permSegmentsWrite, Description: "Create, update, and delete audience segments."},
			{Key: permCampaignsRead, Description: "Read campaign lists, status, and reporting."},
			{Key: permCampaignsWrite, Description: "Create and update campaigns."},
			{Key: permCampaignsExecute, Description: "Execute, pause, resume, and manage campaign runs."},
			{Key: permMessagesRead, Description: "Read message delivery logs."},
			{Key: permMessagesSend, Description: "Send individual messages and test sends."},
			{Key: permMessagesSendBulk, Description: "Send bulk messages."},
			{Key: permConversationsRead, Description: "Read conversation inbox threads, notes, assignment, and SLA state."},
			{Key: permConversationsWrite, Description: "Update conversation status, handoff state, tags, notes, priority, and SLA fields."},
			{Key: permConversationsAssign, Description: "Assign conversations to agents or teams."},
			{Key: permWebhooksRead, Description: "Read tenant webhook endpoints and delivery logs."},
			{Key: permWebhooksWrite, Description: "Create, update, disable, and delete tenant webhook endpoints."},
			{Key: permWebhooksTest, Description: "Send test events to tenant webhook endpoints."},
			{Key: permWebhooksReplay, Description: "Replay tenant webhook deliveries."},
			{Key: permBillingRead, Description: "Read wallet balances, usage charges, rate cards, and billing ledger entries."},
			{Key: permBillingManage, Description: "Create wallet credits, billing adjustments, and rate cards."},
		},
		NavItems: []registry.NavItem{
			{Label: "Overview", Path: "/messaging", Icon: "mail", RequiredPermission: permAnalyticsRead},
			{Label: "WhatsApp", Path: "/messaging/whatsapp-profile", Icon: "settings", RequiredPermission: permProvidersRead},
			{Label: "Providers", Path: "/messaging/providers", Icon: "settings", RequiredPermission: permProvidersRead},
			{Label: "Templates", Path: "/messaging/templates", Icon: "file-text", RequiredPermission: permTemplatesRead},
			{Label: "Contacts", Path: "/messaging/contacts", Icon: "users", RequiredPermission: permContactsRead},
			{Label: "Inbox", Path: "/messaging/inbox", Icon: "mail", RequiredPermission: permConversationsRead},
			{Label: "Campaigns", Path: "/messaging/campaigns", Icon: "bar-chart", RequiredPermission: permCampaignsRead},
			{Label: "Messages", Path: "/messaging/messages", Icon: "mail", RequiredPermission: permMessagesRead},
			{Label: "Webhooks", Path: "/messaging/webhooks", Icon: "webhook", RequiredPermission: permWebhooksRead},
			{Label: "Billing", Path: "/messaging/billing", Icon: "wallet", RequiredPermission: permBillingRead},
			{Label: "Analytics", Path: "/messaging/analytics", Icon: "bar-chart", RequiredPermission: permAnalyticsRead},
		},
		Mount: mountRoutes,
	})
}

func mountRoutes(r chi.Router) {
	r.Get("/", protected(permAnalyticsRead, handleOverview))
	r.Get("/whatsapp-profile", protected(permProvidersRead, handleWhatsAppProfile))
	r.Post("/whatsapp-profile/import", protected(permProvidersWrite, handleWhatsAppProfileImport))
	r.Get("/providers", protected(permProvidersRead, handleProviders))
	r.Get("/templates", protected(permTemplatesRead, handleTemplates))
	r.Get("/contacts", protected(permContactsRead, handleContacts))
	r.Get("/inbox", protected(permConversationsRead, handleInbox))
	r.Get("/campaigns", protected(permCampaignsRead, handleCampaigns))
	r.Get("/messages", protected(permMessagesRead, handleMessages))
	r.Get("/webhooks", protected(permWebhooksRead, handleWebhooks))
	r.Get("/billing", protected(permBillingRead, handleBilling))
	r.Get("/analytics", protected(permAnalyticsRead, handleAnalytics))
}

func handleWhatsAppProfile(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, loadWhatsAppProfilePage(r, whatsAppProfileForm{
		Provider: "meta_cloud",
		IsActive: true,
	}, "", ""))
}

func handleWhatsAppProfileImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderMessaging(w, r, loadWhatsAppProfilePage(r, whatsAppProfileForm{Provider: "meta_cloud", IsActive: true}, "Could not read the WhatsApp profile form.", ""))
		return
	}
	form := whatsAppProfileForm{
		Provider:      strings.TrimSpace(r.FormValue("provider")),
		BusinessID:    strings.TrimSpace(r.FormValue("business_id")),
		WABAID:        strings.TrimSpace(r.FormValue("waba_id")),
		PhoneNumberID: strings.TrimSpace(r.FormValue("phone_number_id")),
		DisplayPhone:  strings.TrimSpace(r.FormValue("display_phone")),
		AccessToken:   strings.TrimSpace(r.FormValue("access_token")),
		AppSecret:     strings.TrimSpace(r.FormValue("app_secret")),
		WebhookSecret: strings.TrimSpace(r.FormValue("webhook_secret")),
		IsActive:      r.FormValue("is_active") == "true",
	}
	if form.Provider == "" {
		form.Provider = "meta_cloud"
	}
	if form.WABAID == "" {
		renderMessaging(w, r, loadWhatsAppProfilePage(r, form, "WABA ID is required.", ""))
		return
	}
	if form.PhoneNumberID == "" {
		renderMessaging(w, r, loadWhatsAppProfilePage(r, form, "Phone number ID is required.", ""))
		return
	}
	_, err := messagingClient.ImportWhatsAppProfile(r.Context(), auth.AccessToken(r), msgapi.WhatsAppProfileImportInput{
		Provider:      form.Provider,
		BusinessID:    form.BusinessID,
		WABAID:        form.WABAID,
		PhoneNumberID: form.PhoneNumberID,
		DisplayPhone:  form.DisplayPhone,
		AccessToken:   form.AccessToken,
		AppSecret:     form.AppSecret,
		WebhookSecret: form.WebhookSecret,
		IsActive:      form.IsActive,
	})
	if err != nil {
		renderMessaging(w, r, loadWhatsAppProfilePage(r, form, err.Error(), ""))
		return
	}
	renderMessaging(w, r, loadWhatsAppProfilePage(r, whatsAppProfileForm{Provider: "meta_cloud", IsActive: true}, "", "WhatsApp profile imported."))
}

func protected(permission string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth.RequirePermission(permission)(handler).ServeHTTP(w, r)
	}
}

func handleOverview(w http.ResponseWriter, r *http.Request) {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	dashboard := loadMessagingDashboard(r, currentUser)
	renderMessaging(w, r, messagingPageData{
		Title:       "Messaging",
		Active:      "overview",
		Description: "Conversation cloud for WhatsApp, email, SMS, campaigns, contacts, provider configuration, and delivery analytics.",
		Permission:  permAnalyticsRead,
		Dashboard:   dashboard,
		Cards: []messagingCard{
			{"Provider setup", "Connect SendGrid, Mailgun, Postmark, MSG91, Twilio, or Meta WhatsApp provider credentials.", "API wired", permProvidersRead},
			{"Template operations", "Manage WhatsApp and email templates before campaigns or transactional sends use them.", "API wired", permTemplatesRead},
			{"Contacts and consent", "Import contacts, segment audiences, and manage unsubscribe or suppression records.", "API wired", permContactsRead},
			{"Campaign execution", "Create, pause, resume, and monitor campaign sends through the messaging worker.", "API wired", permCampaignsRead},
		},
	})
}

func handleProviders(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Providers", "providers", "Configure provider credentials and send test messages.", permProvidersRead, []messagingCard{
		{"WhatsApp profile import", "Connect a client WABA, phone number ID, business ID, webhook secret, and provider token.", "API wired", permProvidersWrite},
		{"Credential storage", "Provider credentials should stay encrypted in spur-messaging using MESSAGING_ENCRYPTION_KEY.", "Backend available", permProviderCredential},
		{"Provider testing", "Use the provider test endpoint after the credentials form is wired.", "Pending UI", "messaging:providers:test"},
	}))
}

func handleTemplates(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Templates", "templates", "Manage WhatsApp templates and reusable email templates.", permTemplatesRead, []messagingCard{
		{"WhatsApp templates", "Create, submit for approval, and sync template status.", "Pending UI", "messaging:templates:write"},
		{"Email templates", "Create, preview, duplicate, and send test email templates.", "Pending UI", "messaging:templates:write"},
	}))
}

func handleContacts(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Contacts", "contacts", "Manage contacts, imports, opt-in, opt-out, segments, and suppression controls.", permContactsRead, []messagingCard{
		{"Contact directory", "List, create, update, delete, and import tenant contacts.", "Pending UI", "messaging:contacts:write"},
		{"Consent controls", "Manage unsubscribes, opt-out, opt-in, and suppression lists.", "Pending UI", "messaging:contacts:manage_consent"},
	}))
}

func handleInbox(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Inbox", "inbox", "Review inbound conversations, assignment, SLA state, tags, and internal notes.", permConversationsRead, []messagingCard{
		{"Conversation queue", "List open, pending, resolved, and closed threads with channel, recipient, assignee, priority, and tags.", "API wired", permConversationsRead},
		{"Agent workflow", "Update status, handoff state, priority, SLA due dates, tags, assignment, and internal notes.", "API wired", permConversationsWrite},
	}))
}

func handleCampaigns(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Campaigns", "campaigns", "Create and control messaging campaigns across enabled channels.", permCampaignsRead, []messagingCard{
		{"Campaign list", "List, create, update, delete, and inspect campaign stats.", "Pending UI", "messaging:campaigns:write"},
		{"Cost estimate", "Preview audience size, unit price, estimated spend, wallet availability, and launch readiness.", "API wired", permCampaignsRead},
		{"Execution controls", "Execute, pause, and resume campaigns through the worker queue.", "Pending UI", "messaging:campaigns:execute"},
	}))
}

func handleMessages(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Messages", "messages", "Send individual or bulk messages and inspect delivery records.", permMessagesRead, []messagingCard{
		{"Send message", "Send channel-specific messages with provider routing.", "Pending UI", "messaging:messages:send"},
		{"Delivery log", "Review message status, recipient, channel, provider IDs, and errors.", "Pending UI", permMessagesRead},
	}))
}

func handleWebhooks(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Webhooks", "webhooks", "Manage signed tenant callbacks, delivery logs, tests, retries, and replay.", permWebhooksRead, []messagingCard{
		{"Endpoint setup", "Create HTTPS endpoints with selected event subscriptions and per-endpoint signing secrets.", "API wired", permWebhooksWrite},
		{"Delivery operations", "Inspect delivery attempts, response status, retry state, signatures, and replay failed callbacks.", "API wired", permWebhooksReplay},
		{"Test events", "Send webhook.test payloads before enabling production event delivery.", "API wired", permWebhooksTest},
	}))
}

func handleBilling(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Billing", "billing", "Review wallet balance, usage ledger, rate cards, and billing adjustments.", permBillingRead, []messagingCard{
		{"Wallet balance", "Show current, reserved, and available balance by currency.", "API wired", permBillingRead},
		{"Usage ledger", "List message debits, credits, refunds, holds, releases, and adjustments.", "API wired", permBillingRead},
		{"Rate cards", "Configure country, channel, category, currency, and effective date pricing.", "API wired", permBillingManage},
	}))
}

func handleAnalytics(w http.ResponseWriter, r *http.Request) {
	renderMessaging(w, r, standardPage("Analytics", "analytics", "Review delivery, engagement, bounce, campaign, and email reputation reports.", permAnalyticsRead, []messagingCard{
		{"Overview", "Messaging dashboard and email overview endpoints are available in spur-messaging.", "Pending UI", permAnalyticsRead},
		{"Campaign reports", "Campaign, bounce, reputation, links, and engagement reports are exposed by the backend.", "Pending UI", permAnalyticsRead},
	}))
}

func standardPage(title string, active string, description string, permission string, cards []messagingCard) messagingPageData {
	return messagingPageData{
		Title:       title,
		Active:      active,
		Description: description,
		Permission:  permission,
		Cards:       cards,
	}
}

func loadWhatsAppProfilePage(r *http.Request, form whatsAppProfileForm, errorMessage string, successMessage string) messagingPageData {
	providers, apiStatus := loadWhatsAppProviders(r)
	return messagingPageData{
		Title:       "WhatsApp Profile",
		Active:      "whatsapp-profile",
		Description: "Import client WhatsApp Business profile details and keep the sender connection ready for templates, campaigns, and inbox routing.",
		Permission:  permProvidersRead,
		WhatsApp: &whatsAppProfileData{
			Form:            form,
			Providers:       providers,
			ErrorMessage:    errorMessage,
			SuccessMessage:  successMessage,
			APIStatus:       apiStatus,
			ActiveProfile:   firstWhatsAppProvider(providers),
			ReadPermission:  permProvidersRead,
			WritePermission: permProvidersWrite,
		},
	}
}

func loadWhatsAppProviders(r *http.Request) ([]msgapi.ProviderConfig, string) {
	result, err := messagingClient.ListProviders(r.Context(), auth.AccessToken(r))
	if err != nil {
		return nil, err.Error()
	}
	providers := make([]msgapi.ProviderConfig, 0, len(result.Items))
	for _, provider := range result.Items {
		if strings.EqualFold(provider.Channel, "whatsapp") {
			providers = append(providers, provider)
		}
	}
	return providers, ""
}

func loadMessagingDashboard(r *http.Request, currentUser *auth.CurrentUser) messagingDashboardData {
	token := auth.AccessToken(r)
	data := messagingDashboardData{
		Enabled:     true,
		CurrentUser: currentUser,
		MissingAPIs: []messagingCard{
			{"WhatsApp business profile health", "Expose phone verification, quality rating, messaging tier, throughput, and template restriction status for each WhatsApp provider.", "API needed", "messaging:providers:read"},
			{"Use case recommendations", "Expose tenant-aware popular use cases, recommended campaign recipes, and channel onboarding prompts.", "API needed", "messaging:analytics:read"},
			{"Project team invites", "Expose messaging project members and invite actions for tenant collaboration.", "API needed", "messaging:providers:write"},
		},
	}

	if providers, err := messagingClient.ListProviders(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Providers", err.Error(), "error"})
	} else {
		data.Providers = providers.Items
		data.WhatsAppProvider = firstWhatsAppProvider(providers.Items)
	}

	if templates, err := messagingClient.ListTemplates(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Templates", err.Error(), "error"})
	} else {
		data.Templates = templates
	}

	if contacts, err := messagingClient.ListContacts(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Contacts", err.Error(), "error"})
	} else {
		data.Contacts = contacts
	}

	if campaigns, err := messagingClient.ListCampaigns(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Campaigns", err.Error(), "error"})
	} else {
		data.Campaigns = campaigns
	}

	if messages, err := messagingClient.ListMessages(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Messages", err.Error(), "error"})
	} else {
		data.Messages = messages
	}

	if _, err := messagingClient.DashboardOverview(r.Context(), token); err != nil {
		data.Statuses = append(data.Statuses, messagingAPIStatus{"Analytics overview", err.Error(), "warning"})
	} else {
		data.OverviewLoaded = true
	}

	return data
}

func firstWhatsAppProvider(providers []msgapi.ProviderConfig) *msgapi.ProviderConfig {
	for i := range providers {
		if strings.EqualFold(providers[i].Channel, "whatsapp") {
			return &providers[i]
		}
	}
	return nil
}

func welcomeName(user *auth.CurrentUser) string {
	if user == nil {
		return "there"
	}
	if strings.TrimSpace(user.FirstName) != "" {
		return user.FirstName
	}
	if strings.TrimSpace(user.Email) != "" {
		return strings.Split(user.Email, "@")[0]
	}
	return "there"
}

func activeProviderCount(providers []msgapi.ProviderConfig) int {
	total := 0
	for _, provider := range providers {
		if provider.IsActive {
			total++
		}
	}
	return total
}

func approvedTemplateCount(templates []msgapi.Template) int {
	total := 0
	for _, template := range templates {
		if strings.EqualFold(template.Status, "approved") {
			total++
		}
	}
	return total
}

func runningCampaignCount(campaigns []msgapi.Campaign) int {
	total := 0
	for _, campaign := range campaigns {
		if strings.EqualFold(campaign.Status, "running") || strings.EqualFold(campaign.Status, "scheduled") {
			total++
		}
	}
	return total
}

func templateTotal(result msgapi.ListResult[msgapi.Template]) int {
	return listTotal(result.Meta, len(result.Items))
}

func contactTotal(result msgapi.ListResult[msgapi.Contact]) int {
	return listTotal(result.Meta, len(result.Items))
}

func campaignTotal(result msgapi.ListResult[msgapi.Campaign]) int {
	return listTotal(result.Meta, len(result.Items))
}

func messageTotal(result msgapi.ListResult[msgapi.Message]) int {
	return listTotal(result.Meta, len(result.Items))
}

func listTotal(meta msgapi.Pagination, visible int) int {
	if meta.Total > 0 {
		return meta.Total
	}
	return visible
}

func whatsAppNumber(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider == nil {
		return "No WhatsApp number connected"
	}
	if dashboard.WhatsAppProvider.DisplayPhone != "" {
		return dashboard.WhatsAppProvider.DisplayPhone
	}
	if dashboard.WhatsAppProvider.PhoneNumberID != "" {
		return dashboard.WhatsAppProvider.PhoneNumberID
	}
	return "WhatsApp provider connected"
}

func whatsAppProviderName(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider == nil || dashboard.WhatsAppProvider.Provider == "" {
		return "Meta WhatsApp"
	}
	return strings.ReplaceAll(dashboard.WhatsAppProvider.Provider, "_", " ")
}

func whatsAppStateLabel(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider == nil {
		return "Setup needed"
	}
	if dashboard.WhatsAppProvider.IsActive {
		return "Live"
	}
	return "Inactive"
}

func whatsAppStateClass(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider != nil && dashboard.WhatsAppProvider.IsActive {
		return "badge badge-success"
	}
	return "badge badge-warning"
}

func providerDisplayLabel(provider msgapi.ProviderConfig) string {
	if strings.TrimSpace(provider.DisplayPhone) != "" {
		return provider.DisplayPhone
	}
	if strings.TrimSpace(provider.PhoneNumberID) != "" {
		return provider.PhoneNumberID
	}
	if strings.TrimSpace(provider.WABAID) != "" {
		return provider.WABAID
	}
	return "WhatsApp sender"
}

func providerName(provider string) string {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return "Meta Cloud"
	}
	return strings.ReplaceAll(provider, "_", " ")
}

func providerStateLabel(provider msgapi.ProviderConfig) string {
	if provider.IsActive {
		return "Active"
	}
	return "Inactive"
}

func providerStateClass(provider msgapi.ProviderConfig) string {
	if provider.IsActive {
		return "badge badge-success"
	}
	return "badge badge-outline"
}

func fallbackText(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func latestCampaignName(campaigns []msgapi.Campaign) string {
	if len(campaigns) == 0 {
		return "No campaign yet"
	}
	return campaigns[0].Name
}

func latestTemplateName(templates []msgapi.Template) string {
	if len(templates) == 0 {
		return "No template yet"
	}
	return templates[0].Name
}

func statusBadgeClass(status string) string {
	switch strings.ToLower(status) {
	case "approved", "completed", "delivered", "sent", "read":
		return "badge badge-success"
	case "running", "scheduled", "pending", "queued":
		return "badge badge-info"
	case "failed", "rejected":
		return "badge badge-error"
	case "draft", "":
		return "badge badge-ghost"
	default:
		return "badge badge-outline"
	}
}

func apiStatusSummary(statuses []messagingAPIStatus) string {
	if len(statuses) == 0 {
		return ""
	}
	names := make([]string, 0, len(statuses))
	for _, status := range statuses {
		names = append(names, status.Title)
	}
	return strings.Join(names, ", ")
}

func analyticsMetricValue(loaded bool) string {
	if loaded {
		return "Connected"
	}
	return "Needs data"
}

func analyticsMetricTone(loaded bool) string {
	if loaded {
		return "success"
	}
	return "warning"
}

func sendAbilityValue(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider != nil && dashboard.WhatsAppProvider.IsActive {
		return "Healthy"
	}
	return "Setup needed"
}

func sendAbilityTone(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider != nil && dashboard.WhatsAppProvider.IsActive {
		return "success"
	}
	return "warning"
}

func sendAbilityNote(dashboard messagingDashboardData) string {
	if dashboard.WhatsAppProvider != nil && dashboard.WhatsAppProvider.IsActive {
		return "From active provider configuration"
	}
	return "Connect an active WhatsApp provider first"
}

func quickActionClass(active bool) string {
	if active {
		return "flex items-center gap-3 rounded-lg bg-secondary/10 px-4 py-3 text-sm font-semibold text-secondary"
	}
	return "flex items-center gap-3 rounded-lg px-4 py-3 text-sm font-semibold text-base-content/65 hover:bg-base-200/70"
}

func renderMessaging(w http.ResponseWriter, r *http.Request, data messagingPageData) {
	page := messagingPage(data)
	pageTitle := theme.PageTitle(data.Title)
	if r.Header.Get("HX-Request") == "true" {
		shell.SetHTMXTitle(w, pageTitle)
		page.Render(r.Context(), w)
		return
	}
	ctx := templ.WithChildren(r.Context(), page)
	shell.Layout(pageTitle, registry.VisibleForContext(r.Context())).Render(ctx, w)
}
