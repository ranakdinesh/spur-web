package identity

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"github.com/ranakdinesh/spur-web/internal/auth"
	"github.com/ranakdinesh/spur-web/internal/registry"
	"github.com/ranakdinesh/spur-web/internal/shell"
	"github.com/ranakdinesh/spur-web/internal/theme"
)

var identityClient = auth.NewClientFromEnv()

type usersPageData struct {
	CurrentUser     *auth.CurrentUser
	Users           []auth.IdentityUser
	CreateData      userCreatePageData
	Query           string
	ErrorMessage    string
	SuccessMessage  string
	CreateModalOpen bool
}

type tenantsPageData struct {
	CurrentUser    *auth.CurrentUser
	Tenants        []auth.IdentityTenant
	Modules        []auth.IdentityModule
	TenantModules  map[string][]auth.IdentityModule
	TenantStats    map[string]auth.IdentityTenantStats
	Query          string
	ErrorMessage   string
	SuccessMessage string
}

type tenantForm struct {
	Name      string
	FirstName string
	LastName  string
	Email     string
	Mobile    string
	Password  string
}

type modulesPageData struct {
	CurrentUser    *auth.CurrentUser
	Modules        []moduleCatalogItem
	Query          string
	ErrorMessage   string
	SuccessMessage string
}

type moduleCatalogItem struct {
	Code                  string
	Name                  string
	Description           string
	Group                 string
	ID                    string
	CreatedAt             string
	PermissionCount       int
	SyncedPermissionCount int
	Synced                bool
}

type userForm struct {
	ID          string
	Mode        string
	TenantID    string
	RoleCodes   []string
	RoleText    string
	CompanyName string
	FirstName   string
	LastName    string
	Email       string
	Mobile      string
}

type userCreatePageData struct {
	CurrentUser    *auth.CurrentUser
	Form           userForm
	Tenants        []auth.IdentityTenant
	Roles          []auth.IdentityRole
	ErrorMessage   string
	SuccessMessage string
}

type rolesPageData struct {
	CurrentUser     *auth.CurrentUser
	Roles           []auth.IdentityRole
	CreateData      roleFormPageData
	Query           string
	ErrorMessage    string
	SuccessMessage  string
	CreateModalOpen bool
}

type roleForm struct {
	Name          string
	Code          string
	Description   string
	PermissionIDs []string
}

type roleFormPageData struct {
	CurrentUser    *auth.CurrentUser
	Form           roleForm
	Permissions    []auth.IdentityPermission
	Templates      []auth.IdentityRoleTemplate
	ErrorMessage   string
	SuccessMessage string
}

type permissionsPageData struct {
	CurrentUser    *auth.CurrentUser
	Permissions    []auth.IdentityPermission
	ErrorMessage   string
	SuccessMessage string
}

type permissionGroup struct {
	Module      string
	Permissions []auth.IdentityPermission
}

type moduleSyncResult struct {
	CreatedModules     int
	CreatedPermissions int
}

type pendingItem struct {
	Title       string
	Description string
}

func init() {
	registry.Register(registry.WebModule{
		Code:        "identity",
		Name:        "Administration",
		Description: "Tenant, user, role, permission, module, and session administration.",
		Group:       "core",
		BasePath:    "/identity",
		Icon:        "shield",
		Order:       10,
		Permissions: []registry.Permission{
			{Key: "identity.users.list", Description: "List users visible to the current administrator."},
			{Key: "identity.users.view", Description: "View user profile, role, permission, session, and MFA state."},
			{Key: "identity.users.create", Description: "Create users in the allowed tenant context."},
			{Key: "identity.users.update", Description: "Update users, reset passwords, lock accounts, and assign roles."},
			{Key: "identity.users.delete", Description: "Delete users when policy allows it."},
			{Key: "identity.tenants.list", Description: "List tenants visible to the current administrator."},
			{Key: "identity.tenants.view", Description: "View tenant details, modules, users, and statistics."},
			{Key: "identity.tenants.create", Description: "Create tenants from the administration console."},
			{Key: "identity.tenants.update", Description: "Update tenants and enable or disable assigned modules."},
			{Key: "identity.tenants.delete", Description: "Delete tenants when policy allows it."},
			{Key: "identity.roles.list", Description: "List roles visible to the current administrator."},
			{Key: "identity.roles.view", Description: "View roles, role permissions, and role users."},
			{Key: "identity.roles.create", Description: "Create roles with selected module permissions."},
			{Key: "identity.roles.update", Description: "Update roles and assign or remove role permissions."},
			{Key: "identity.roles.delete", Description: "Delete roles when no users depend on them."},
			{Key: "identity.permissions.list", Description: "List permissions exposed by modules."},
			{Key: "identity.permissions.view", Description: "View individual permissions."},
			{Key: "identity.permissions.create", Description: "Create permissions during module manifest sync."},
			{Key: "identity.permissions.update", Description: "Update permission metadata."},
			{Key: "identity.permissions.delete", Description: "Delete obsolete permissions."},
			{Key: "identity.apikeys.list", Description: "List API key metadata."},
			{Key: "identity.apikeys.create", Description: "Create API keys."},
			{Key: "identity.apikeys.delete", Description: "Revoke API keys."},
		},
		NavItems: []registry.NavItem{
			{Label: "Users", Path: "/identity/users", Icon: "users"},
			{Label: "Tenants", Path: "/identity/tenants", Icon: "shield"},
			{Label: "Modules", Path: "/identity/modules", Icon: "shield"},
			{Label: "Roles", Path: "/identity/roles", Icon: "key"},
			{Label: "Permissions", Path: "/identity/permissions", Icon: "shield"},
			{Label: "Sessions", Path: "/identity/sessions", Icon: "shield"},
		},
		Mount: mountRoutes,
	})
}

func mountRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/identity/users", http.StatusFound)
	})
	r.Get("/users", handleUsers)
	r.Get("/users/new", handleNewUser)
	r.Post("/users/new", handleCreateUser)
	r.Get("/users/{id}/edit", handleEditUser)
	r.Post("/users/{id}/edit", handleUpdateUser)
	r.Get("/users/{id}/reset-password", handleResetUserPassword)
	r.Post("/users/{id}/reset-password", handleResetUserPasswordSubmit)
	r.Post("/users/{id}/lock", handleUserLock)
	r.Post("/users/{id}/password", handleUserPassword)
	r.Get("/tenants", handleTenants)
	r.Post("/tenants/new", handleCreateTenant)
	r.Post("/tenants/{tenantID}/modules/{moduleID}/toggle", handleTenantModuleToggle)
	r.Get("/modules", handleModules)
	r.Post("/modules/sync", handleSyncModules)
	r.Get("/roles", handleRoles)
	r.Get("/roles/new", handleNewRole)
	r.Post("/roles/new", handleCreateRole)
	r.Post("/roles/templates/{templateID}/instantiate", handleInstantiateRoleTemplate)
	r.Get("/permissions", handlePermissions)
	r.Get("/sessions", handlePending("Sessions", "Session management is waiting for the user session APIs to be implemented in Identity.", []pendingItem{
		{"List user sessions", "GET /users/{id}/sessions currently returns not implemented."},
		{"Revoke user sessions", "DELETE /users/{id}/sessions is routed, but the handler is still pending."},
		{"Refresh-token renewal", "/auth/refresh is routed but not implemented yet."},
	}))
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	data := loadUsersPageData(r, "", "")
	renderUsers(w, r, data)
}

func handleNewUser(w http.ResponseWriter, r *http.Request) {
	renderCreateUser(w, r, loadUserCreatePageData(r, userForm{}, "", ""))
}

func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	returnToUsers := r.FormValue("return_to") == "users" || r.Header.Get("HX-Target") == "identity-users-page"
	if err := r.ParseForm(); err != nil {
		if returnToUsers {
			renderUsers(w, r, loadUsersPageDataWithCreate(r, "Could not read the new-user form.", "", userForm{}, "Could not read the new-user form.", true))
			return
		}
		renderCreateUser(w, r, loadUserCreatePageData(r, userForm{}, "Could not read the new-user form.", ""))
		return
	}
	form := userFormFromRequest(r)
	password := r.FormValue("password")
	if form.FirstName == "" || form.LastName == "" || form.Email == "" || password == "" {
		if returnToUsers {
			renderUsers(w, r, loadUsersPageDataWithCreate(r, "", "", form, "First name, last name, email, and password are required.", true))
			return
		}
		renderCreateUser(w, r, loadUserCreatePageData(r, form, "First name, last name, email, and password are required.", ""))
		return
	}
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	form = normalizeCreateUserForm(form, currentUser)
	if currentUser != nil && currentUser.IsSuperAdmin && form.Mode == "tenant_user" && form.TenantID != "" && form.TenantID != currentUser.TenantID {
		if returnToUsers {
			renderUsers(w, r, loadUsersPageDataWithCreate(r, "", "", form, "Creating users inside another tenant is waiting for a tenant-scoped create API. The current Identity API overwrites tenant_id with the logged-in token tenant.", true))
			return
		}
		renderCreateUser(w, r, loadUserCreatePageData(r, form, "Creating users inside another tenant is waiting for a tenant-scoped create API. The current Identity API overwrites tenant_id with the logged-in token tenant.", ""))
		return
	}

	_, err := identityClient.CreateUser(r.Context(), auth.AccessToken(r), auth.CreateIdentityUserInput{
		TenantID:  form.TenantID,
		FirstName: form.FirstName,
		LastName:  form.LastName,
		Email:     form.Email,
		Mobile:    form.Mobile,
		Password:  password,
		Roles:     safeRoleCodes(append(form.RoleCodes, splitRoleCodes(form.RoleText)...)),
	})
	if err != nil {
		if returnToUsers {
			renderUsers(w, r, loadUsersPageDataWithCreate(r, "", "", form, err.Error(), true))
			return
		}
		renderCreateUser(w, r, loadUserCreatePageData(r, form, err.Error(), ""))
		return
	}
	message := "User created."
	if len(safeRoleCodes(append(form.RoleCodes, splitRoleCodes(form.RoleText)...))) == 0 {
		message = "User created. Identity assigned the default member role."
	}
	if returnToUsers {
		renderUsers(w, r, loadUsersPageData(r, "", message))
		return
	}
	renderCreateUser(w, r, loadUserCreatePageData(r, userForm{}, "", message))
}

func handleEditUser(w http.ResponseWriter, r *http.Request) {
	user, ok, err := loadManageableUser(r, chi.URLParam(r, "id"))
	if err != nil {
		renderUsers(w, r, loadUsersPageData(r, err.Error(), ""))
		return
	}
	if !ok {
		renderUsers(w, r, loadUsersPageData(r, "User was not found in the current Identity scope.", ""))
		return
	}
	renderEditUser(w, r, userFormFromUser(user), "", "")
}

func handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderEditUser(w, r, userForm{ID: chi.URLParam(r, "id")}, "Could not read the edit form.", "")
		return
	}
	form := userFormFromRequest(r)
	form.ID = chi.URLParam(r, "id")
	if form.FirstName == "" || form.LastName == "" {
		renderEditUser(w, r, form, "First name and last name are required.", "")
		return
	}
	if err := identityClient.UpdateUser(r.Context(), auth.AccessToken(r), form.ID, auth.UpdateIdentityUserInput{
		FirstName: form.FirstName,
		LastName:  form.LastName,
		Mobile:    form.Mobile,
	}); err != nil {
		renderEditUser(w, r, form, err.Error(), "")
		return
	}
	renderUsers(w, r, loadUsersPageData(r, "", "User profile updated."))
}

func handleResetUserPassword(w http.ResponseWriter, r *http.Request) {
	user, ok, err := loadManageableUser(r, chi.URLParam(r, "id"))
	if err != nil {
		renderUsers(w, r, loadUsersPageData(r, err.Error(), ""))
		return
	}
	if !ok {
		renderUsers(w, r, loadUsersPageData(r, "This user cannot be managed with the current backend tenant context.", ""))
		return
	}
	renderResetUserPassword(w, r, user, "", "")
}

func handleResetUserPasswordSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok, err := loadManageableUser(r, chi.URLParam(r, "id"))
	if err != nil {
		renderUsers(w, r, loadUsersPageData(r, err.Error(), ""))
		return
	}
	if !ok {
		renderUsers(w, r, loadUsersPageData(r, "This user cannot be managed with the current backend tenant context.", ""))
		return
	}
	if err := r.ParseForm(); err != nil {
		renderResetUserPassword(w, r, user, "Could not read the password reset form.", "")
		return
	}
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	if password == "" {
		renderResetUserPassword(w, r, user, "Enter a new password.", "")
		return
	}
	if password != confirmPassword {
		renderResetUserPassword(w, r, user, "Passwords do not match.", "")
		return
	}
	if err := identityClient.UpdateUserPassword(r.Context(), auth.AccessToken(r), user.ID, password); err != nil {
		renderResetUserPassword(w, r, user, err.Error(), "")
		return
	}
	renderResetUserPassword(w, r, user, "", "Password reset for "+fullName(user)+".")
}

func handleUserLock(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderUsers(w, r, loadUsersPageData(r, "Could not read the lock request.", ""))
		return
	}
	userID := chi.URLParam(r, "id")
	locked := r.FormValue("is_locked") == "true"
	if err := identityClient.SetUserLock(r.Context(), auth.AccessToken(r), userID, locked); err != nil {
		renderUsers(w, r, loadUsersPageData(r, err.Error(), ""))
		return
	}
	message := "User unlocked."
	if locked {
		message = "User locked."
	}
	renderUsers(w, r, loadUsersPageData(r, "", message))
}

func handleUserPassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderUsers(w, r, loadUsersPageData(r, "Could not read the password reset request.", ""))
		return
	}
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	if password == "" {
		renderUsers(w, r, loadUsersPageData(r, "Enter a new password.", ""))
		return
	}
	if password != confirmPassword {
		renderUsers(w, r, loadUsersPageData(r, "Passwords do not match.", ""))
		return
	}
	if err := identityClient.UpdateUserPassword(r.Context(), auth.AccessToken(r), chi.URLParam(r, "id"), password); err != nil {
		renderUsers(w, r, loadUsersPageData(r, err.Error(), ""))
		return
	}
	renderUsers(w, r, loadUsersPageData(r, "", "Password reset for the selected user."))
}

func handleTenants(w http.ResponseWriter, r *http.Request) {
	renderTenants(w, r, loadTenantsPageData(r, "", ""))
}

func handleCreateTenant(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderTenants(w, r, loadTenantsPageData(r, "Could not read the tenant form.", ""))
		return
	}
	form := tenantFormFromRequest(r)
	if form.Name == "" || form.FirstName == "" || form.LastName == "" || form.Email == "" || form.Password == "" {
		renderTenants(w, r, loadTenantsPageData(r, "Tenant name, admin name, admin email, and temporary password are required.", ""))
		return
	}
	_, err := identityClient.RegisterTenant(r.Context(), auth.RegisterTenantInput{
		CompanyName: form.Name,
		FirstName:   form.FirstName,
		LastName:    form.LastName,
		Email:       form.Email,
		Mobile:      form.Mobile,
		Password:    form.Password,
		AutoVerify:  true,
	})
	if err != nil {
		renderTenants(w, r, loadTenantsPageData(r, err.Error(), ""))
		return
	}
	renderTenants(w, r, loadTenantsPageData(r, "", "Tenant and tenant admin created. Identity assigned the TENANT_ADMIN role."))
}

func handleTenantModuleToggle(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderTenants(w, r, loadTenantsPageData(r, "Could not read the module assignment request.", ""))
		return
	}
	tenantID := chi.URLParam(r, "tenantID")
	moduleID := chi.URLParam(r, "moduleID")
	enabled := r.FormValue("enabled") == "true"
	var err error
	if enabled {
		err = identityClient.DisableTenantModule(r.Context(), auth.AccessToken(r), tenantID, moduleID)
	} else {
		err = identityClient.EnableTenantModule(r.Context(), auth.AccessToken(r), tenantID, moduleID)
	}
	if err != nil {
		renderTenants(w, r, loadTenantsPageData(r, err.Error(), ""))
		return
	}
	message := "Module enabled for tenant."
	if enabled {
		message = "Module removed from tenant."
	}
	renderTenants(w, r, loadTenantsPageData(r, "", message))
}

func handleModules(w http.ResponseWriter, r *http.Request) {
	renderModules(w, r, loadModulesPageData(r, "", ""))
}

func handleSyncModules(w http.ResponseWriter, r *http.Request) {
	result, err := syncDiscoveredModules(r)
	if err != nil {
		renderModules(w, r, loadModulesPageData(r, err.Error(), ""))
		return
	}
	renderModules(w, r, loadModulesPageData(r, "", result.Message()))
}

func handleRoles(w http.ResponseWriter, r *http.Request) {
	renderRoles(w, r, loadRolesPageData(r, "", ""))
}

func handleNewRole(w http.ResponseWriter, r *http.Request) {
	renderCreateRole(w, r, loadRoleFormPageData(r, roleForm{}, "", ""))
}

func handleCreateRole(w http.ResponseWriter, r *http.Request) {
	returnToRoles := r.FormValue("return_to") == "roles" || r.Header.Get("HX-Target") == "identity-roles-page"
	if err := r.ParseForm(); err != nil {
		if returnToRoles {
			renderRoles(w, r, loadRolesPageDataWithCreate(r, "Could not read the role form.", "", roleForm{}, "Could not read the role form.", true))
			return
		}
		renderCreateRole(w, r, loadRoleFormPageData(r, roleForm{}, "Could not read the role form.", ""))
		return
	}
	form := roleFormFromRequest(r)
	if form.Name == "" {
		if returnToRoles {
			renderRoles(w, r, loadRolesPageDataWithCreate(r, "", "", form, "Role name is required.", true))
			return
		}
		renderCreateRole(w, r, loadRoleFormPageData(r, form, "Role name is required.", ""))
		return
	}

	_, err := identityClient.CreateRole(r.Context(), auth.AccessToken(r), auth.CreateIdentityRoleInput{
		Name:          form.Name,
		Code:          optionalString(form.Code),
		Description:   optionalString(form.Description),
		PermissionIDs: form.PermissionIDs,
	})
	if err != nil {
		if returnToRoles {
			renderRoles(w, r, loadRolesPageDataWithCreate(r, "", "", form, err.Error(), true))
			return
		}
		renderCreateRole(w, r, loadRoleFormPageData(r, form, err.Error(), ""))
		return
	}
	if returnToRoles {
		renderRoles(w, r, loadRolesPageData(r, "", "Role created with selected permissions."))
		return
	}
	renderRoles(w, r, loadRolesPageData(r, "", "Role created with selected permissions."))
}

func handleInstantiateRoleTemplate(w http.ResponseWriter, r *http.Request) {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	if currentUser == nil || currentUser.TenantID == "" {
		renderCreateRole(w, r, loadRoleFormPageData(r, roleForm{}, "Template roles need a tenant context.", ""))
		return
	}
	_, err := identityClient.InstantiateRoleTemplate(r.Context(), auth.AccessToken(r), currentUser.TenantID, chi.URLParam(r, "templateID"))
	if err != nil {
		renderCreateRole(w, r, loadRoleFormPageData(r, roleForm{}, err.Error(), ""))
		return
	}
	renderRoles(w, r, loadRolesPageData(r, "", "Module role template created for this tenant."))
}

func handlePermissions(w http.ResponseWriter, r *http.Request) {
	renderPermissions(w, r, loadPermissionsPageData(r))
}

func handlePending(title string, description string, items []pendingItem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := pendingPage(title, description, items)
		renderPage(w, r, theme.PageTitle(title), page)
	}
}

func loadUsersPageData(r *http.Request, errorMessage string, successMessage string) usersPageData {
	return loadUsersPageDataWithCreate(r, errorMessage, successMessage, userForm{}, "", false)
}

func loadUsersPageDataWithCreate(r *http.Request, errorMessage string, successMessage string, createForm userForm, createError string, createModalOpen bool) usersPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	query := strings.TrimSpace(r.FormValue("q"))
	if query == "" {
		query = strings.TrimSpace(r.URL.Query().Get("q"))
	}

	data := usersPageData{
		CurrentUser:     currentUser,
		Query:           query,
		ErrorMessage:    errorMessage,
		SuccessMessage:  successMessage,
		CreateModalOpen: createModalOpen,
	}
	data.CreateData = loadUserCreatePageData(r, createForm, createError, "")

	users, err := identityClient.ListUsers(r.Context(), auth.AccessToken(r))
	if err != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = err.Error()
		}
		return data
	}
	data.Users = filterUsers(users, query)
	return data
}

func loadTenantsPageData(r *http.Request, errorMessage string, successMessage string) tenantsPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	query := strings.TrimSpace(r.FormValue("q"))
	if query == "" {
		query = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	data := tenantsPageData{
		CurrentUser:    currentUser,
		Query:          query,
		ErrorMessage:   errorMessage,
		SuccessMessage: successMessage,
		TenantModules:  map[string][]auth.IdentityModule{},
		TenantStats:    map[string]auth.IdentityTenantStats{},
	}
	tenants, err := identityClient.ListTenants(r.Context(), auth.AccessToken(r))
	if err != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = err.Error()
		}
		return data
	}
	data.Tenants = filterTenants(tenants, query)

	modules, moduleErr := identityClient.ListModules(r.Context(), auth.AccessToken(r))
	if moduleErr != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = moduleErr.Error()
		}
	} else {
		data.Modules = modules
	}
	for _, tenant := range data.Tenants {
		if tenant.ID == "" {
			continue
		}
		if tenantModules, tenantModuleErr := identityClient.ListTenantModules(r.Context(), auth.AccessToken(r), tenant.ID); tenantModuleErr == nil {
			data.TenantModules[tenant.ID] = tenantModules
		}
		if stats, statsErr := identityClient.GetTenantStats(r.Context(), auth.AccessToken(r), tenant.ID); statsErr == nil && stats != nil {
			data.TenantStats[tenant.ID] = *stats
		}
	}
	return data
}

func loadModulesPageData(r *http.Request, errorMessage string, successMessage string) modulesPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	query := strings.TrimSpace(r.FormValue("q"))
	if query == "" {
		query = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	data := modulesPageData{
		CurrentUser:    currentUser,
		Query:          query,
		ErrorMessage:   errorMessage,
		SuccessMessage: successMessage,
	}
	if currentUser != nil && currentUser.IsSuperAdmin {
		if _, syncErr := syncDiscoveredModules(r); syncErr != nil && data.ErrorMessage == "" {
			data.ErrorMessage = syncErr.Error()
		}
	}
	modules, err := identityClient.ListModules(r.Context(), auth.AccessToken(r))
	if err != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = err.Error()
		}
		return data
	}
	permissions, permErr := identityClient.ListPermissions(r.Context(), auth.AccessToken(r))
	if permErr != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = permErr.Error()
		}
	}
	data.Modules = filterModuleCatalog(buildModuleCatalog(modules, permissions), query)
	return data
}

func loadRolesPageData(r *http.Request, errorMessage string, successMessage string) rolesPageData {
	return loadRolesPageDataWithCreate(r, errorMessage, successMessage, roleForm{}, "", false)
}

func loadRolesPageDataWithCreate(r *http.Request, errorMessage string, successMessage string, createForm roleForm, createError string, createModalOpen bool) rolesPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	query := strings.TrimSpace(r.FormValue("q"))
	if query == "" {
		query = strings.TrimSpace(r.URL.Query().Get("q"))
	}

	data := rolesPageData{
		CurrentUser:     currentUser,
		Query:           query,
		ErrorMessage:    errorMessage,
		SuccessMessage:  successMessage,
		CreateModalOpen: createModalOpen,
	}
	data.CreateData = loadRoleFormPageData(r, createForm, createError, "")

	roles, err := identityClient.ListRoles(r.Context(), auth.AccessToken(r))
	if err != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = err.Error()
		}
		return data
	}
	data.Roles = filterRoles(roles, query)
	return data
}

func loadRoleFormPageData(r *http.Request, form roleForm, errorMessage string, successMessage string) roleFormPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	data := roleFormPageData{
		CurrentUser:    currentUser,
		Form:           form,
		ErrorMessage:   errorMessage,
		SuccessMessage: successMessage,
	}
	if currentUser != nil && currentUser.IsSuperAdmin {
		if _, syncErr := syncDiscoveredModules(r); syncErr != nil && data.ErrorMessage == "" {
			data.ErrorMessage = syncErr.Error()
		}
	}

	var permissions []auth.IdentityPermission
	var err error
	if currentUser != nil && currentUser.TenantID != "" && !currentUser.IsSuperAdmin {
		permissions, err = identityClient.ListTenantPermissions(r.Context(), auth.AccessToken(r), currentUser.TenantID)
	} else {
		permissions, err = identityClient.ListPermissions(r.Context(), auth.AccessToken(r))
	}
	if err != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = err.Error()
		}
	} else {
		data.Permissions = permissions
	}

	if currentUser != nil && currentUser.TenantID != "" {
		templates, templateErr := identityClient.ListTenantRoleTemplates(r.Context(), auth.AccessToken(r), currentUser.TenantID)
		if templateErr == nil {
			data.Templates = templates
		}
	}
	return data
}

func loadUserCreatePageData(r *http.Request, form userForm, errorMessage string, successMessage string) userCreatePageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	form = normalizeCreateUserForm(form, currentUser)
	data := userCreatePageData{
		CurrentUser:    currentUser,
		Form:           form,
		ErrorMessage:   errorMessage,
		SuccessMessage: successMessage,
	}
	roles, roleErr := identityClient.ListRoles(r.Context(), auth.AccessToken(r))
	if roleErr != nil {
		if data.ErrorMessage == "" {
			data.ErrorMessage = roleErr.Error()
		}
	} else {
		data.Roles = roles
	}
	if currentUser != nil && currentUser.IsSuperAdmin {
		tenants, tenantErr := identityClient.ListTenants(r.Context(), auth.AccessToken(r))
		if tenantErr != nil {
			if data.ErrorMessage == "" {
				data.ErrorMessage = tenantErr.Error()
			}
		} else {
			data.Tenants = tenants
		}
	}
	return data
}

func loadPermissionsPageData(r *http.Request) permissionsPageData {
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	data := permissionsPageData{
		CurrentUser: currentUser,
	}
	if currentUser != nil && currentUser.IsSuperAdmin {
		if result, syncErr := syncDiscoveredModules(r); syncErr != nil {
			data.ErrorMessage = syncErr.Error()
		} else if result.CreatedModules > 0 || result.CreatedPermissions > 0 {
			data.SuccessMessage = result.Message()
		}
	}
	var permissions []auth.IdentityPermission
	var err error
	if currentUser != nil && currentUser.TenantID != "" && !currentUser.IsSuperAdmin {
		permissions, err = identityClient.ListTenantPermissions(r.Context(), auth.AccessToken(r), currentUser.TenantID)
	} else {
		permissions, err = identityClient.ListPermissions(r.Context(), auth.AccessToken(r))
	}
	if err != nil {
		data.ErrorMessage = err.Error()
		return data
	}
	data.Permissions = permissions
	return data
}

func syncDiscoveredModules(r *http.Request) (moduleSyncResult, error) {
	result := moduleSyncResult{}
	accessToken := auth.AccessToken(r)
	modules, err := identityClient.ListModules(r.Context(), accessToken)
	if err != nil {
		return result, err
	}
	permissions, err := identityClient.ListPermissions(r.Context(), accessToken)
	if err != nil {
		return result, err
	}

	moduleByCode := make(map[string]auth.IdentityModule, len(modules))
	for _, module := range modules {
		moduleByCode[module.Code] = module
	}

	for _, manifest := range registry.Manifests() {
		if len(manifest.Permissions) == 0 {
			continue
		}
		module, ok := moduleByCode[manifest.Code]
		if !ok {
			created, createErr := identityClient.CreateModule(r.Context(), accessToken, auth.CreateIdentityModuleInput{
				Code:        manifest.Code,
				Name:        manifest.Name,
				Description: manifest.Description,
			})
			if createErr != nil {
				return result, createErr
			}
			module = *created
			moduleByCode[manifest.Code] = module
			modules = append(modules, module)
			result.CreatedModules++
		}

		existingPermissions := permissionKeysForModule(permissions, module)
		for _, permission := range manifest.Permissions {
			if existingPermissions[permission.Key] {
				continue
			}
			created, createErr := identityClient.CreatePermission(r.Context(), accessToken, auth.CreateIdentityPermissionInput{
				ModuleID:    module.ID,
				Module:      module.Code,
				Key:         permission.Key,
				Description: permission.Description,
			})
			if createErr != nil {
				return result, createErr
			}
			permissions = append(permissions, *created)
			existingPermissions[permission.Key] = true
			result.CreatedPermissions++
		}
	}

	return result, nil
}

func (result moduleSyncResult) Message() string {
	if result.CreatedModules == 0 && result.CreatedPermissions == 0 {
		return "Discovered modules and permissions are already synced."
	}
	parts := make([]string, 0, 2)
	if result.CreatedModules > 0 {
		parts = append(parts, strconv.Itoa(result.CreatedModules)+" modules")
	}
	if result.CreatedPermissions > 0 {
		parts = append(parts, strconv.Itoa(result.CreatedPermissions)+" permissions")
	}
	return "Synced " + strings.Join(parts, " and ") + " from the local module manifests."
}

func buildModuleCatalog(modules []auth.IdentityModule, permissions []auth.IdentityPermission) []moduleCatalogItem {
	moduleByCode := make(map[string]auth.IdentityModule, len(modules))
	for _, module := range modules {
		moduleByCode[module.Code] = module
	}

	catalog := make([]moduleCatalogItem, 0, len(registry.Manifests()))
	for _, manifest := range registry.Manifests() {
		if len(manifest.Permissions) == 0 {
			continue
		}
		item := moduleCatalogItem{
			Code:            manifest.Code,
			Name:            manifest.Name,
			Description:     manifest.Description,
			Group:           manifest.Group,
			PermissionCount: len(manifest.Permissions),
		}
		if module, ok := moduleByCode[manifest.Code]; ok {
			item.ID = module.ID
			item.CreatedAt = module.CreatedAt
			item.Synced = true
			item.SyncedPermissionCount = countModulePermissions(permissions, module)
		}
		catalog = append(catalog, item)
	}
	sort.Slice(catalog, func(i, j int) bool {
		return catalog[i].Code < catalog[j].Code
	})
	return catalog
}

func permissionKeysForModule(permissions []auth.IdentityPermission, module auth.IdentityModule) map[string]bool {
	keys := map[string]bool{}
	for _, permission := range permissions {
		if permissionBelongsToModule(permission, module) {
			keys[permission.Key] = true
		}
	}
	return keys
}

func countModulePermissions(permissions []auth.IdentityPermission, module auth.IdentityModule) int {
	count := 0
	for _, permission := range permissions {
		if permissionBelongsToModule(permission, module) {
			count++
		}
	}
	return count
}

func permissionBelongsToModule(permission auth.IdentityPermission, module auth.IdentityModule) bool {
	return permission.ModuleID == module.ID || (permission.ModuleID == "" && permission.Module == module.Code) || permission.Module == module.Code
}

func renderUsers(w http.ResponseWriter, r *http.Request, data usersPageData) {
	renderPage(w, r, theme.PageTitle("Users"), usersPage(data))
}

func renderTenants(w http.ResponseWriter, r *http.Request, data tenantsPageData) {
	renderPage(w, r, theme.PageTitle("Tenants"), tenantsPage(data))
}

func renderModules(w http.ResponseWriter, r *http.Request, data modulesPageData) {
	renderPage(w, r, theme.PageTitle("Modules"), modulesPage(data))
}

func renderCreateUser(w http.ResponseWriter, r *http.Request, data userCreatePageData) {
	renderPage(w, r, theme.PageTitle("Create User"), createUserPage(data))
}

func renderEditUser(w http.ResponseWriter, r *http.Request, form userForm, errorMessage string, successMessage string) {
	renderPage(w, r, theme.PageTitle("Edit User"), editUserPage(form, errorMessage, successMessage))
}

func renderResetUserPassword(w http.ResponseWriter, r *http.Request, user auth.IdentityUser, errorMessage string, successMessage string) {
	renderPage(w, r, theme.PageTitle("Reset Password"), resetUserPasswordPage(user, errorMessage, successMessage))
}

func renderRoles(w http.ResponseWriter, r *http.Request, data rolesPageData) {
	renderPage(w, r, theme.PageTitle("Roles"), rolesPage(data))
}

func renderCreateRole(w http.ResponseWriter, r *http.Request, data roleFormPageData) {
	renderPage(w, r, theme.PageTitle("Create Role"), createRolePage(data))
}

func renderPermissions(w http.ResponseWriter, r *http.Request, data permissionsPageData) {
	renderPage(w, r, theme.PageTitle("Permissions"), permissionsPage(data))
}

func renderPage(w http.ResponseWriter, r *http.Request, pageTitle string, page templ.Component) {
	if r.Header.Get("HX-Request") == "true" {
		shell.SetHTMXTitle(w, pageTitle)
		page.Render(r.Context(), w)
		return
	}
	ctx := templ.WithChildren(r.Context(), page)
	shell.Layout(pageTitle, registry.VisibleForContext(r.Context())).Render(ctx, w)
}

func userFormFromRequest(r *http.Request) userForm {
	return userForm{
		Mode:        strings.TrimSpace(r.FormValue("mode")),
		TenantID:    strings.TrimSpace(r.FormValue("tenant_id")),
		RoleCodes:   r.Form["role_codes"],
		RoleText:    strings.TrimSpace(r.FormValue("role_codes_text")),
		CompanyName: strings.TrimSpace(r.FormValue("company_name")),
		FirstName:   strings.TrimSpace(r.FormValue("first_name")),
		LastName:    strings.TrimSpace(r.FormValue("last_name")),
		Email:       strings.TrimSpace(r.FormValue("email")),
		Mobile:      strings.TrimSpace(r.FormValue("mobile")),
	}
}

func tenantFormFromRequest(r *http.Request) tenantForm {
	return tenantForm{
		Name:      strings.TrimSpace(r.FormValue("name")),
		FirstName: strings.TrimSpace(r.FormValue("first_name")),
		LastName:  strings.TrimSpace(r.FormValue("last_name")),
		Email:     strings.TrimSpace(r.FormValue("email")),
		Mobile:    strings.TrimSpace(r.FormValue("mobile")),
		Password:  r.FormValue("password"),
	}
}

func roleFormFromRequest(r *http.Request) roleForm {
	return roleForm{
		Name:          strings.TrimSpace(r.FormValue("name")),
		Code:          strings.TrimSpace(r.FormValue("code")),
		Description:   strings.TrimSpace(r.FormValue("description")),
		PermissionIDs: r.Form["permission_ids"],
	}
}

func userFormFromUser(user auth.IdentityUser) userForm {
	return userForm{
		ID:        user.ID,
		Mode:      "admin",
		TenantID:  user.TenantID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Mobile:    user.Mobile,
	}
}

func normalizeCreateUserForm(form userForm, current *auth.CurrentUser) userForm {
	form.Mode = strings.TrimSpace(form.Mode)
	if form.Mode == "" {
		form.Mode = "admin"
		if current != nil && !current.IsSuperAdmin {
			form.Mode = "tenant_user"
		}
	}
	if form.Mode != "admin" && form.Mode != "tenant_user" {
		form.Mode = "admin"
	}
	if current != nil && !current.IsSuperAdmin {
		form.Mode = "tenant_user"
		form.TenantID = current.TenantID
	}
	if current != nil && current.IsSuperAdmin && form.Mode == "admin" && strings.TrimSpace(form.TenantID) == "" {
		form.TenantID = current.TenantID
	}
	return form
}

func safeRoleCodes(codes []string) []string {
	out := make([]string, 0, len(codes))
	seen := map[string]bool{}
	for _, code := range codes {
		code = strings.TrimSpace(code)
		upper := strings.ToUpper(code)
		if code == "" || upper == "SUPER_ADMIN" || upper == "TENANT_ADMIN" || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
	}
	return out
}

func splitRoleCodes(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ';'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func loadUserFromList(r *http.Request, userID string) (auth.IdentityUser, bool, error) {
	users, err := identityClient.ListUsers(r.Context(), auth.AccessToken(r))
	if err != nil {
		return auth.IdentityUser{}, false, err
	}
	for _, user := range users {
		if user.ID == userID {
			return user, true, nil
		}
	}
	return auth.IdentityUser{}, false, nil
}

func loadManageableUser(r *http.Request, userID string) (auth.IdentityUser, bool, error) {
	user, ok, err := loadUserFromList(r, userID)
	if err != nil || !ok {
		return user, ok, err
	}
	currentUser, _ := auth.CurrentUserFromContext(r.Context())
	if !canManageUser(currentUser, user) {
		return user, false, nil
	}
	return user, true, nil
}

func filterUsers(users []auth.IdentityUser, query string) []auth.IdentityUser {
	if query == "" {
		return users
	}
	needle := strings.ToLower(query)
	filtered := make([]auth.IdentityUser, 0, len(users))
	for _, user := range users {
		haystack := strings.ToLower(strings.Join([]string{
			user.ID,
			user.TenantID,
			user.FirstName,
			user.LastName,
			user.Email,
			user.Mobile,
		}, " "))
		if strings.Contains(haystack, needle) {
			filtered = append(filtered, user)
		}
	}
	return filtered
}

func filterTenants(tenants []auth.IdentityTenant, query string) []auth.IdentityTenant {
	if query == "" {
		return tenants
	}
	needle := strings.ToLower(query)
	filtered := make([]auth.IdentityTenant, 0, len(tenants))
	for _, tenant := range tenants {
		haystack := strings.ToLower(strings.Join([]string{
			tenant.ID,
			tenant.Name,
			tenant.Kind,
			tenant.SubscriptionPlan,
		}, " "))
		if strings.Contains(haystack, needle) {
			filtered = append(filtered, tenant)
		}
	}
	return filtered
}

func filterModuleCatalog(modules []moduleCatalogItem, query string) []moduleCatalogItem {
	if query == "" {
		return modules
	}
	needle := strings.ToLower(query)
	filtered := make([]moduleCatalogItem, 0, len(modules))
	for _, module := range modules {
		haystack := strings.ToLower(strings.Join([]string{
			module.ID,
			module.Code,
			module.Name,
			module.Description,
			module.Group,
		}, " "))
		if strings.Contains(haystack, needle) {
			filtered = append(filtered, module)
		}
	}
	return filtered
}

func filterRoles(roles []auth.IdentityRole, query string) []auth.IdentityRole {
	if query == "" {
		return roles
	}
	needle := strings.ToLower(query)
	filtered := make([]auth.IdentityRole, 0, len(roles))
	for _, role := range roles {
		haystack := strings.ToLower(strings.Join([]string{
			role.ID,
			role.TenantID,
			role.Name,
			stringValue(role.Code),
			stringValue(role.Description),
		}, " "))
		if strings.Contains(haystack, needle) {
			filtered = append(filtered, role)
		}
	}
	return filtered
}

func fullName(user auth.IdentityUser) string {
	name := strings.TrimSpace(user.FirstName + " " + user.LastName)
	if name == "" {
		return "Unnamed user"
	}
	return name
}

func initials(user auth.IdentityUser) string {
	first := strings.TrimSpace(user.FirstName)
	last := strings.TrimSpace(user.LastName)
	out := ""
	if first != "" {
		out += strings.ToUpper(string([]rune(first)[0]))
	}
	if last != "" {
		out += strings.ToUpper(string([]rune(last)[0]))
	}
	if out == "" {
		return "U"
	}
	return out
}

func initialsFromText(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	parts := strings.Fields(value)
	out := ""
	for _, part := range parts {
		if part == "" {
			continue
		}
		out += strings.ToUpper(string([]rune(part)[0]))
		if len(out) == 2 {
			return out
		}
	}
	if out == "" {
		return fallback
	}
	return out
}

func shortID(value string) string {
	if len(value) <= 8 {
		return value
	}
	return value[:8]
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func tenantPlanLabel(tenant auth.IdentityTenant) string {
	if strings.TrimSpace(tenant.SubscriptionPlan) == "" {
		return "-"
	}
	return tenant.SubscriptionPlan
}

func tenantAdminRoleMessage(tenant auth.IdentityTenant, stats map[string]auth.IdentityTenantStats) string {
	tenantStats := tenantStatsFor(stats, tenant.ID)
	if tenantStats.TenantAdmins > 0 {
		return "TENANT_ADMIN exists for " + tenant.Name + ". When modules are enabled, Identity auto-grants module permissions to this role."
	}
	return "No tenant admin is visible for " + tenant.Name + ". Create tenants from the Tenants page so Identity creates the tenant and first TENANT_ADMIN together."
}

func formattedDate(value string) string {
	if value == "" {
		return "-"
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return "-"
	}
	return parsed.Format("02 Jan 2006")
}

func formattedRoleDate(value string) string {
	return formattedDate(value)
}

func activeUsers(users []auth.IdentityUser) int {
	count := 0
	for _, user := range users {
		if user.IsActive {
			count++
		}
	}
	return count
}

func lockedUsers(users []auth.IdentityUser) int {
	count := 0
	for _, user := range users {
		if user.IsLocked {
			count++
		}
	}
	return count
}

func totalTenantUsers(stats map[string]auth.IdentityTenantStats) int {
	total := 0
	for _, item := range stats {
		total += item.TotalUsers
	}
	return total
}

func totalTenantAdmins(stats map[string]auth.IdentityTenantStats) int {
	total := 0
	for _, item := range stats {
		total += item.TenantAdmins
	}
	return total
}

func tenantStatsFor(stats map[string]auth.IdentityTenantStats, tenantID string) auth.IdentityTenantStats {
	if item, ok := stats[tenantID]; ok {
		return item
	}
	return auth.IdentityTenantStats{}
}

func tenantEnabledModuleCount(modules map[string][]auth.IdentityModule, tenantID string) int {
	return len(modules[tenantID])
}

func moduleEnabledForTenant(modules []auth.IdentityModule, moduleID string) bool {
	for _, module := range modules {
		if module.ID == moduleID {
			return true
		}
	}
	return false
}

func moduleDescription(module auth.IdentityModule) string {
	if strings.TrimSpace(module.Description) == "" {
		return "No description provided."
	}
	return strings.TrimSpace(module.Description)
}

func moduleCatalogDescription(module moduleCatalogItem) string {
	description := strings.TrimSpace(module.Description)
	if description == "" {
		description = "No description provided."
	}
	return description + " " + strconv.Itoa(module.SyncedPermissionCount) + " of " + strconv.Itoa(module.PermissionCount) + " permissions are synced in Identity."
}

func moduleInitials(module auth.IdentityModule) string {
	source := strings.TrimSpace(module.Code)
	if source == "" {
		source = strings.TrimSpace(module.Name)
	}
	if source == "" {
		return "M"
	}
	parts := strings.FieldsFunc(source, func(r rune) bool {
		return r == '-' || r == '_' || r == ' ' || r == '.'
	})
	out := ""
	for _, part := range parts {
		if part == "" {
			continue
		}
		out += strings.ToUpper(string([]rune(part)[0]))
		if len(out) == 2 {
			return out
		}
	}
	if out == "" {
		return "M"
	}
	return out
}

func moduleCatalogInitials(module moduleCatalogItem) string {
	return initialsFromText(module.Code+" "+module.Name, "M")
}

func systemRoles(roles []auth.IdentityRole) int {
	count := 0
	for _, role := range roles {
		if role.IsSystem {
			count++
		}
	}
	return count
}

func customRoles(roles []auth.IdentityRole) int {
	count := 0
	for _, role := range roles {
		if !role.IsSystem {
			count++
		}
	}
	return count
}

func roleCode(role auth.IdentityRole) string {
	if role.Code == nil || strings.TrimSpace(*role.Code) == "" {
		return "-"
	}
	return strings.TrimSpace(*role.Code)
}

func roleDescription(role auth.IdentityRole) string {
	if role.Description == nil || strings.TrimSpace(*role.Description) == "" {
		return "No description provided."
	}
	return strings.TrimSpace(*role.Description)
}

func roleTypeLabel(role auth.IdentityRole) string {
	if role.IsSystem {
		return "System"
	}
	return "Custom"
}

func roleTypeClass(role auth.IdentityRole) string {
	if role.IsSystem {
		return "badge badge-primary"
	}
	return "badge badge-secondary"
}

func roleOptionCode(role auth.IdentityRole) string {
	if role.Code == nil {
		return ""
	}
	return strings.TrimSpace(*role.Code)
}

func roleSelectable(role auth.IdentityRole) bool {
	code := strings.ToUpper(roleOptionCode(role))
	return code != "" && code != "SUPER_ADMIN" && code != "TENANT_ADMIN"
}

func roleSelected(ids []string, role auth.IdentityRole) bool {
	code := roleOptionCode(role)
	if code == "" {
		return false
	}
	for _, id := range ids {
		if id == code {
			return true
		}
	}
	return false
}

func createUserAlpine(form userForm) string {
	tenantID := form.TenantID
	if form.Mode == "admin" {
		tenantID = ""
	}
	return "{ mode: " + strconv.Quote(form.Mode) + ", tenantId: " + strconv.Quote(tenantID) + " }"
}

func usersPageAlpine(open bool) string {
	if open {
		return "{ createOpen: true }"
	}
	return "{ createOpen: false }"
}

func createUserSubmitDisabledExpr(current *auth.CurrentUser) string {
	if current == nil || !current.IsSuperAdmin {
		return "false"
	}
	return "mode === 'tenant_user' && (tenantId === '' || tenantId !== " + strconv.Quote(current.TenantID) + ")"
}

func tenantUserUnsupportedExpr(current *auth.CurrentUser) string {
	if current == nil || !current.IsSuperAdmin {
		return "false"
	}
	return "mode === 'tenant_user' && tenantId !== '' && tenantId !== " + strconv.Quote(current.TenantID)
}

func roleVisibilityExpr(role auth.IdentityRole, current *auth.CurrentUser) string {
	currentTenant := ""
	if current != nil {
		currentTenant = current.TenantID
	}
	return "mode === 'admin' ? " + strconv.Quote(role.TenantID) + " === " + strconv.Quote(currentTenant) + " : " + strconv.Quote(role.TenantID) + " === tenantId"
}

func tenantOptionLabel(tenant auth.IdentityTenant) string {
	name := strings.TrimSpace(tenant.Name)
	if name == "" {
		name = "Unnamed tenant"
	}
	kind := strings.TrimSpace(tenant.Kind)
	if kind == "" {
		return name + " · " + shortID(tenant.ID)
	}
	return name + " · " + kind + " · " + shortID(tenant.ID)
}

func hasSelectableRoles(roles []auth.IdentityRole) bool {
	for _, role := range roles {
		if roleSelectable(role) {
			return true
		}
	}
	return false
}

func groupedPermissions(permissions []auth.IdentityPermission) []permissionGroup {
	byModule := make(map[string][]auth.IdentityPermission)
	for _, permission := range permissions {
		module := permission.Module
		if module == "" {
			module = "general"
		}
		byModule[module] = append(byModule[module], permission)
	}

	modules := make([]string, 0, len(byModule))
	for module := range byModule {
		modules = append(modules, module)
	}
	sort.Strings(modules)

	groups := make([]permissionGroup, 0, len(modules))
	for _, module := range modules {
		items := byModule[module]
		sort.Slice(items, func(i, j int) bool {
			return permissionKey(items[i]) < permissionKey(items[j])
		})
		groups = append(groups, permissionGroup{
			Module:      module,
			Permissions: items,
		})
	}
	return groups
}

func selectedPermissionSet(ids []string) map[string]bool {
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	return selected
}

func permissionSelected(ids []string, permissionID string) bool {
	for _, id := range ids {
		if id == permissionID {
			return true
		}
	}
	return false
}

func permissionKey(permission auth.IdentityPermission) string {
	key := strings.TrimSpace(permission.Key)
	module := strings.TrimSpace(permission.Module)
	if key == "" {
		return "-"
	}
	if strings.Contains(key, ":") {
		return key
	}
	if module != "" && strings.HasPrefix(key, module+".") {
		return key
	}
	if module == "" {
		return key
	}
	return module + "." + key
}

func moduleLabel(module string) string {
	module = strings.TrimSpace(module)
	if module == "" {
		return "General"
	}
	return strings.Title(strings.ReplaceAll(module, "-", " "))
}

func templatePermissionCount(template auth.IdentityRoleTemplate) int {
	return len(template.Permissions)
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func statusLabel(user auth.IdentityUser) string {
	if user.IsLocked {
		return "Locked"
	}
	if !user.IsActive {
		return "Inactive"
	}
	return "Active"
}

func statusClass(user auth.IdentityUser) string {
	if user.IsLocked {
		return "badge badge-warning"
	}
	if !user.IsActive {
		return "badge badge-error"
	}
	return "badge badge-success"
}

func accessLabel(user auth.IdentityUser) string {
	if user.IsSuperAdmin {
		return "Super Admin"
	}
	return "User"
}

func accessBadgeClass(user auth.IdentityUser) string {
	if user.IsSuperAdmin {
		return "badge badge-primary"
	}
	return "badge badge-secondary"
}

func protectedUserActionMessage(user auth.IdentityUser, action string) string {
	if user.IsSuperAdmin {
		return "Super admin accounts are protected from this row action. Build a dedicated super-admin management flow before allowing " + action + " for " + fullName(user) + "."
	}
	return "This user belongs to a tenant outside the current write context. Build the tenant-scoped admin API flow before allowing " + action + " for " + fullName(user) + "."
}

func deleteUserActionMessage(user auth.IdentityUser) string {
	if user.IsSuperAdmin {
		return "Super admin accounts cannot be deleted from the users list. A dedicated guarded flow is required for this kind of change."
	}
	return "Delete user is not wired in the frontend yet. When the delete/deactivate policy is finalized, this action should call the Identity delete or deactivate endpoint for " + fullName(user) + "."
}

func canManageUser(current *auth.CurrentUser, user auth.IdentityUser) bool {
	if current == nil || user.ID == "" || user.IsSuperAdmin {
		return false
	}
	return current.TenantID == user.TenantID
}

func currentScopeLabel(current *auth.CurrentUser) string {
	if current == nil {
		return "Protected"
	}
	if current.IsSuperAdmin {
		return "Super admin view"
	}
	return "Tenant admin view"
}

func tenantScopeNote(current *auth.CurrentUser) string {
	if current != nil && current.IsSuperAdmin {
		return "The backend returns all users for super admins. Cross-tenant actions stay pending until tenant-scoped admin APIs are added."
	}
	return "Tenant-scoped actions use the current Identity tenant context."
}

func metricBg(color string) string {
	switch color {
	case "secondary":
		return "bg-secondary/15"
	case "warning":
		return "bg-warning/15"
	default:
		return "bg-primary/10"
	}
}

func metricText(color string) string {
	switch color {
	case "secondary":
		return "text-secondary"
	case "warning":
		return "text-warning"
	default:
		return "text-primary"
	}
}
