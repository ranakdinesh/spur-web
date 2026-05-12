package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/ranakdinesh/spur-web/internal/auth"
	"github.com/ranakdinesh/spur-web/internal/middleware"
	"github.com/ranakdinesh/spur-web/internal/registry"
	"github.com/ranakdinesh/spur-web/internal/shell"
	"github.com/ranakdinesh/spur-web/internal/theme"

	// Module imports — each module's init() registers itself
	_ "github.com/ranakdinesh/spur-web/modules/example"
	_ "github.com/ranakdinesh/spur-web/modules/identity"
	_ "github.com/ranakdinesh/spur-web/modules/messaging"
	_ "github.com/ranakdinesh/spur-web/modules/theme"
)

func main() {
	r := chi.NewRouter()
	identityClient := auth.NewClientFromEnv()

	// Global middleware
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))
	r.Use(middleware.RequestLogger)
	r.Use(middleware.HTMXHeaders)

	// Static assets
	fs := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	r.Handle("/static/*", fs)

	r.Get("/login", func(w http.ResponseWriter, r *http.Request) {
		if token := auth.AccessToken(r); token != "" {
			if _, err := identityClient.CurrentUser(r.Context(), token); err == nil {
				http.Redirect(w, r, "/", http.StatusFound)
				return
			}
			auth.ClearTokenCookies(w)
		}
		renderLogin(w, r, loginView(r, "", "", ""))
	})

	r.Get("/register", func(w http.ResponseWriter, r *http.Request) {
		if token := auth.AccessToken(r); token != "" {
			if _, err := identityClient.CurrentUser(r.Context(), token); err == nil {
				http.Redirect(w, r, "/", http.StatusFound)
				return
			}
			auth.ClearTokenCookies(w)
		}
		renderRegister(w, r, shell.RegisterView{})
	})

	r.Get("/forgot-password", func(w http.ResponseWriter, r *http.Request) {
		renderForgotPassword(w, r, shell.ForgotPasswordView{})
	})

	r.Post("/forgot-password", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderForgotPassword(w, r, shell.ForgotPasswordView{ErrorMessage: "Could not read the password reset form."})
			return
		}
		email := strings.TrimSpace(r.FormValue("email"))
		if email == "" {
			renderForgotPassword(w, r, shell.ForgotPasswordView{ErrorMessage: "Enter your account email."})
			return
		}
		if err := identityClient.RequestPasswordReset(r.Context(), email); err != nil {
			renderForgotPassword(w, r, shell.ForgotPasswordView{Email: email, ErrorMessage: err.Error()})
			return
		}
		renderResetPassword(w, r, shell.ResetPasswordView{
			SuccessMessage: "If an account exists for that email, a reset token has been sent. Paste the token here and choose a new password.",
		})
	})

	r.Get("/reset-password", func(w http.ResponseWriter, r *http.Request) {
		renderResetPassword(w, r, shell.ResetPasswordView{Token: strings.TrimSpace(r.URL.Query().Get("token"))})
	})

	r.Post("/reset-password", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderResetPassword(w, r, shell.ResetPasswordView{ErrorMessage: "Could not read the reset form."})
			return
		}
		token := strings.TrimSpace(r.FormValue("token"))
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")
		if token == "" || password == "" {
			renderResetPassword(w, r, shell.ResetPasswordView{Token: token, ErrorMessage: "Reset token and new password are required."})
			return
		}
		if password != confirmPassword {
			renderResetPassword(w, r, shell.ResetPasswordView{Token: token, ErrorMessage: "Passwords do not match."})
			return
		}
		if err := identityClient.ResetPassword(r.Context(), token, password); err != nil {
			renderResetPassword(w, r, shell.ResetPasswordView{Token: token, ErrorMessage: err.Error()})
			return
		}
		renderLogin(w, r, shell.LoginView{
			Flow:           "password",
			SuccessMessage: "Password reset. Sign in with your new password.",
		})
	})

	r.Post("/register", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderRegister(w, r, shell.RegisterView{ErrorMessage: "Could not read the registration form."})
			return
		}
		view := registerViewFromRequest(r)
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")
		if view.CompanyName == "" || view.FirstName == "" || view.LastName == "" || view.Email == "" || password == "" {
			view.ErrorMessage = "Company, name, email, and password are required."
			renderRegister(w, r, view)
			return
		}
		if password != confirmPassword {
			view.ErrorMessage = "Passwords do not match."
			renderRegister(w, r, view)
			return
		}
		_, err := identityClient.RegisterTenant(r.Context(), auth.RegisterTenantInput{
			CompanyName: view.CompanyName,
			FirstName:   view.FirstName,
			LastName:    view.LastName,
			Email:       view.Email,
			Mobile:      view.Mobile,
			Password:    password,
		})
		if err != nil {
			view.ErrorMessage = err.Error()
			renderRegister(w, r, view)
			return
		}
		tokens, err := identityClient.Login(r.Context(), view.Email, password)
		if err != nil {
			view.SuccessMessage = "Account created. Sign in with your email and password to continue."
			renderRegister(w, r, view)
			return
		}
		auth.SetTokenCookies(w, tokens)
		http.Redirect(w, r, "/", http.StatusFound)
	})

	r.Post("/login", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "password", ErrorMessage: "Could not read the sign-in form."})
			return
		}
		identifier := strings.TrimSpace(r.FormValue("identifier"))
		password := r.FormValue("password")
		returnTo := safeReturnTo(r.FormValue("return_to"))
		if identifier == "" || password == "" {
			renderLogin(w, r, shell.LoginView{Flow: "password", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: "Enter your email or mobile and password."})
			return
		}

		tokens, err := identityClient.Login(r.Context(), identifier, password)
		if err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "password", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: err.Error()})
			return
		}
		auth.SetTokenCookies(w, tokens)
		http.Redirect(w, r, fallbackReturnTo(returnTo), http.StatusFound)
	})

	r.Post("/login/otp/request", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", ErrorMessage: "Could not read the OTP request."})
			return
		}
		identifier := strings.TrimSpace(r.FormValue("identifier"))
		channel := normalizeOTPChannel(r.FormValue("channel"))
		returnTo := safeReturnTo(r.FormValue("return_to"))
		if identifier == "" {
			renderLogin(w, r, shell.LoginView{Flow: "otp", ReturnTo: returnTo, ErrorMessage: "Enter your email or mobile to receive an OTP."})
			return
		}
		if err := identityClient.RequestOTP(r.Context(), identifier, channel); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: err.Error()})
			return
		}
		renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, SuccessMessage: "OTP sent. Enter the code to continue.", OTPRequested: true})
	})

	r.Post("/login/otp/resend", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", ErrorMessage: "Could not read the OTP resend request."})
			return
		}
		identifier := strings.TrimSpace(r.FormValue("identifier"))
		channel := normalizeOTPChannel(r.FormValue("channel"))
		returnTo := safeReturnTo(r.FormValue("return_to"))
		if identifier == "" {
			renderLogin(w, r, shell.LoginView{Flow: "otp", ReturnTo: returnTo, ErrorMessage: "Enter your email or mobile to resend an OTP."})
			return
		}
		if err := identityClient.ResendOTP(r.Context(), identifier, channel); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: err.Error(), OTPRequested: true})
			return
		}
		renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, SuccessMessage: "OTP resent. Enter the code to continue.", OTPRequested: true})
	})

	r.Post("/login/otp/verify", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", ErrorMessage: "Could not read the OTP verification."})
			return
		}
		identifier := strings.TrimSpace(r.FormValue("identifier"))
		code := strings.TrimSpace(r.FormValue("code"))
		returnTo := safeReturnTo(r.FormValue("return_to"))
		if identifier == "" || code == "" {
			renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: "Enter the OTP code to continue.", OTPRequested: true})
			return
		}
		tokens, err := identityClient.VerifyOTP(r.Context(), identifier, code)
		if err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "otp", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: err.Error(), OTPRequested: true})
			return
		}
		auth.SetTokenCookies(w, tokens)
		http.Redirect(w, r, fallbackReturnTo(returnTo), http.StatusFound)
	})

	r.Post("/login/magic-link/request", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "magic", ErrorMessage: "Could not read the magic-link request."})
			return
		}
		identifier := strings.TrimSpace(r.FormValue("identifier"))
		returnTo := safeReturnTo(r.FormValue("return_to"))
		if identifier == "" {
			renderLogin(w, r, shell.LoginView{Flow: "magic", ReturnTo: returnTo, ErrorMessage: "Enter your email or mobile to receive a magic link."})
			return
		}
		if err := identityClient.RequestMagicLink(r.Context(), identifier); err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "magic", Identifier: identifier, ReturnTo: returnTo, ErrorMessage: err.Error()})
			return
		}
		renderLogin(w, r, shell.LoginView{Flow: "magic", Identifier: identifier, ReturnTo: returnTo, SuccessMessage: "Magic link sent. Open the link from your email or phone to continue."})
	})

	r.Get("/login/magic-link/verify", func(w http.ResponseWriter, r *http.Request) {
		returnTo := safeReturnTo(r.URL.Query().Get("return_to"))
		token := strings.TrimSpace(r.URL.Query().Get("token"))
		if token == "" {
			renderLogin(w, r, shell.LoginView{Flow: "magic", ReturnTo: returnTo, ErrorMessage: "Magic link token is missing."})
			return
		}
		tokens, err := identityClient.VerifyMagicLink(r.Context(), token)
		if err != nil {
			renderLogin(w, r, shell.LoginView{Flow: "magic", ReturnTo: returnTo, ErrorMessage: err.Error()})
			return
		}
		auth.SetTokenCookies(w, tokens)
		http.Redirect(w, r, fallbackReturnTo(returnTo), http.StatusFound)
	})

	r.Get("/logout", func(w http.ResponseWriter, r *http.Request) {
		auth.ClearTokenCookies(w)
		http.Redirect(w, r, "/login", http.StatusFound)
	})

	// Protected app routes
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireSession(identityClient))

		// Home / dashboard
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			page := shell.HomePage()
			pageTitle := theme.PageTitle("Dashboard")
			if isHTMX(r) {
				shell.SetHTMXTitle(w, pageTitle)
				page.Render(r.Context(), w)
				return
			}
			ctx := templ.WithChildren(r.Context(), page)
			shell.Layout(pageTitle, registry.VisibleForContext(r.Context())).Render(ctx, w)
		})

		// Mount all registered modules
		registry.MountAll(r)
	})

	// Start server
	port := envOr("PORT", "8085")
	log.Printf("spur-web listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// isHTMX returns true if the request was made by htmx (partial render).
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func renderLogin(w http.ResponseWriter, r *http.Request, view shell.LoginView) {
	view.Flow = normalizeLoginFlow(view.Flow)
	view.ReturnTo = safeReturnTo(view.ReturnTo)
	if view.ErrorMessage != "" {
		w.WriteHeader(http.StatusUnauthorized)
	}
	page := shell.LoginPage(view)
	ctx := templ.WithChildren(r.Context(), page)
	shell.AuthLayout(theme.PageTitle("Sign in")).Render(ctx, w)
}

func renderRegister(w http.ResponseWriter, r *http.Request, view shell.RegisterView) {
	if view.ErrorMessage != "" {
		w.WriteHeader(http.StatusUnauthorized)
	}
	page := shell.RegisterPage(view)
	ctx := templ.WithChildren(r.Context(), page)
	shell.AuthLayout(theme.PageTitle("Register")).Render(ctx, w)
}

func renderForgotPassword(w http.ResponseWriter, r *http.Request, view shell.ForgotPasswordView) {
	if view.ErrorMessage != "" {
		w.WriteHeader(http.StatusUnauthorized)
	}
	page := shell.ForgotPasswordPage(view)
	ctx := templ.WithChildren(r.Context(), page)
	shell.AuthLayout(theme.PageTitle("Forgot password")).Render(ctx, w)
}

func renderResetPassword(w http.ResponseWriter, r *http.Request, view shell.ResetPasswordView) {
	if view.ErrorMessage != "" {
		w.WriteHeader(http.StatusUnauthorized)
	}
	page := shell.ResetPasswordPage(view)
	ctx := templ.WithChildren(r.Context(), page)
	shell.AuthLayout(theme.PageTitle("Reset password")).Render(ctx, w)
}

func loginView(r *http.Request, identifier string, successMessage string, errorMessage string) shell.LoginView {
	return shell.LoginView{
		Flow:           normalizeLoginFlow(r.URL.Query().Get("flow")),
		Identifier:     identifier,
		ReturnTo:       safeReturnTo(r.URL.Query().Get("return_to")),
		SuccessMessage: successMessage,
		ErrorMessage:   errorMessage,
	}
}

func registerViewFromRequest(r *http.Request) shell.RegisterView {
	return shell.RegisterView{
		CompanyName: strings.TrimSpace(r.FormValue("company_name")),
		FirstName:   strings.TrimSpace(r.FormValue("first_name")),
		LastName:    strings.TrimSpace(r.FormValue("last_name")),
		Email:       strings.TrimSpace(r.FormValue("email")),
		Mobile:      strings.TrimSpace(r.FormValue("mobile")),
	}
}

func safeReturnTo(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") {
		return ""
	}
	if strings.HasPrefix(value, "/login") || strings.HasPrefix(value, "/logout") {
		return ""
	}
	return value
}

func fallbackReturnTo(value string) string {
	if value = safeReturnTo(value); value != "" {
		return value
	}
	return "/"
}

func normalizeLoginFlow(flow string) string {
	switch flow {
	case "otp", "magic":
		return flow
	default:
		return "password"
	}
}

func normalizeOTPChannel(channel string) string {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "email", "mobile":
		return channel
	default:
		return ""
	}
}
