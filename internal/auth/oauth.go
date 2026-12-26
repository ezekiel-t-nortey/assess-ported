package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"assess/internal/store"

	"golang.org/x/oauth2"
)

const callbackPort = "43821"

type OAuthService struct {
	ctx    context.Context
	config *oauth2.Config
	store  *store.Store
}

type PersistedTokenSource struct {
	ctx       context.Context
	config    *oauth2.Config
	token     *oauth2.Token
	saveToken func(*oauth2.Token) error
}

func NewPersistedTokenSource(
	ctx context.Context,
	config *oauth2.Config,
	token *oauth2.Token,
	saveToken func(*oauth2.Token) error,
) oauth2.TokenSource {
	return &PersistedTokenSource{
		ctx:       ctx,
		config:    config,
		token:     token,
		saveToken: saveToken,
	}
}

func NewOAuthService(ctx context.Context, appStore *store.Store) (*OAuthService, error) {

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")

	if clientID == "" {
		return nil, fmt.Errorf("GOOGLE_CLIENT_ID is not configured")
	}

	if clientSecret == "" {
		return nil, fmt.Errorf("GOOGLE_CLIENT_SECRET is not configured")
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,

		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},

		RedirectURL: "http://localhost:" + callbackPort + "/oauth/callback",

		Scopes: []string{
			"https://www.googleapis.com/auth/spreadsheets",
			"https://www.googleapis.com/auth/drive",
			"https://www.googleapis.com/auth/drive.file",

			"https://www.googleapis.com/auth/script.projects",
			"https://www.googleapis.com/auth/script.scriptapp",
			"https://www.googleapis.com/auth/script.deployments",
			"https://www.googleapis.com/auth/script.webapp.deploy",

			"https://www.googleapis.com/auth/cloud-platform",
			"https://www.googleapis.com/auth/service.management",
			"https://www.googleapis.com/auth/script.external_request",

			"https://www.googleapis.com/auth/userinfo.profile",
		},
	}

	return &OAuthService{
		ctx:    ctx,
		config: config,
		store:  appStore,
	}, nil
}

func (s *PersistedTokenSource) Token() (*oauth2.Token, error) {
	if s.token != nil && s.token.Valid() {
		return s.token, nil
	}

	if s.token == nil || s.token.RefreshToken == "" {
		return nil, fmt.Errorf(
			"oauth token expired and no refresh token is available",
		)
	}

	tokenSource := s.config.TokenSource(
		s.ctx,
		s.token,
	)

	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf(
			"refresh oauth token: %w",
			err,
		)
	}

	// Google may return a new access token without
	// returning the refresh token again.
	if newToken.RefreshToken == "" {
		newToken.RefreshToken = s.token.RefreshToken
	}

	s.token = newToken

	if err := s.saveToken(newToken); err != nil {
		return nil, fmt.Errorf(
			"persist refreshed oauth token: %w",
			err,
		)
	}

	return newToken, nil
}

func (o *OAuthService) tokenPath() string {
	dir := filepath.Dir(o.store.Path())
	return filepath.Join(dir, "oauth_token.json")
}

func (o *OAuthService) saveToken(token *oauth2.Token) error {
	data, err := json.MarshalIndent(
		token,
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("marshal oauth token: %w", err)
	}

	err = os.WriteFile(
		o.tokenPath(),
		data,
		0600,
	)
	if err != nil {
		return fmt.Errorf("save oauth token: %w", err)
	}

	return nil
}

func (o *OAuthService) loadToken() (*oauth2.Token, error) {
	data, err := os.ReadFile(o.tokenPath())

	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"read oauth token: %w",
			err,
		)
	}

	var token oauth2.Token

	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf(
			"decode oauth token: %w",
			err,
		)
	}

	return &token, nil
}

func (o *OAuthService) TokenSource(
	token *oauth2.Token,
) oauth2.TokenSource {
	return NewPersistedTokenSource(
		o.ctx,
		o.config,
		token,
		o.saveToken,
	)
}

func (o *OAuthService) tokenValid(token *oauth2.Token) bool {
	if token == nil {
		return false
	}

	return token.Valid()
}

func (o *OAuthService) Authenticate() (*oauth2.Token, error) {

	// ------------------------------------------
	// 1. Try existing token
	// ------------------------------------------

	token, err := o.loadToken()

	if err != nil {
		return nil, err
	}

	if o.tokenValid(token) {
		return token, nil
	}

	// ------------------------------------------
	// 2. No valid token → Google login
	// ------------------------------------------

	state := fmt.Sprintf(
		"assess-%d",
		time.Now().UnixNano(),
	)

	authURL := o.config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
	)

	fmt.Println("Opening Google authentication...")
	fmt.Println(authURL)

	if err := openBrowser(authURL); err != nil {
		return nil, fmt.Errorf(
			"open browser: %w",
			err,
		)
	}

	// ------------------------------------------
	// 3. Wait for callback
	// ------------------------------------------

	code, err := o.waitForCallback(state)

	if err != nil {
		return nil, err
	}

	// ------------------------------------------
	// 4. Exchange code for token
	// ------------------------------------------

	token, err = o.config.Exchange(
		o.ctx,
		code,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"exchange authorization code: %w",
			err,
		)
	}

	// ------------------------------------------
	// 5. Save token
	// ------------------------------------------

	if err := o.saveToken(token); err != nil {
		return nil, err
	}

	fmt.Println("User logged in successfully!")

	return token, nil
}

func openBrowser(url string) error {

	var cmd *exec.Cmd

	switch runtime.GOOS {

	case "windows":
		cmd = exec.Command(
			"rundll32",
			"url.dll,FileProtocolHandler",
			url,
		)

	case "darwin":
		cmd = exec.Command(
			"open",
			url,
		)

	case "linux":
		cmd = exec.Command(
			"xdg-open",
			url,
		)

	default:
		return fmt.Errorf(
			"unsupported operating system: %s",
			runtime.GOOS,
		)
	}

	return cmd.Start()
}

func (o *OAuthService) waitForCallback(expectedState string) (string, error) {

	codeChan := make(chan string, 1)
	errorChan := make(chan error, 1)

	mux := http.NewServeMux()

	server := &http.Server{
		Addr:    ":" + callbackPort,
		Handler: mux,
	}

	mux.HandleFunc(
		"/oauth/callback",
		func(w http.ResponseWriter, r *http.Request) {

			query := r.URL.Query()

			state := query.Get("state")
			code := query.Get("code")
			authError := query.Get("error")

			if authError != "" {
				errorChan <- fmt.Errorf(
					"google authentication error: %s",
					authError,
				)

				http.Error(
					w,
					"Authentication failed.",
					http.StatusBadRequest,
				)

				return
			}

			if state != expectedState {
				errorChan <- fmt.Errorf(
					"invalid oauth state",
				)

				http.Error(
					w,
					"Invalid authentication state.",
					http.StatusBadRequest,
				)

				return
			}

			if code == "" {
				errorChan <- fmt.Errorf(
					"authorization code missing",
				)

				http.Error(
					w,
					"Authorization code missing.",
					http.StatusBadRequest,
				)

				return
			}

			fmt.Fprintln(
				w,
				"<html><body>",
			)

			fmt.Fprintln(
				w,
				"<h2>Assess authentication successful.</h2>",
			)

			fmt.Fprintln(
				w,
				"<p>You can close this window.</p>",
			)

			fmt.Fprintln(
				w,
				"</body></html>",
			)

			codeChan <- code
		},
	)

	go func() {

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {

			errorChan <- err
		}

	}()

	defer func() {

		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)

		defer cancel()

		server.Shutdown(ctx)

	}()

	select {

	case code := <-codeChan:
		return code, nil

	case err := <-errorChan:
		return "", err

	case <-time.After(5 * time.Minute):
		return "", fmt.Errorf(
			"oauth authentication timed out",
		)
	}
}

func (o *OAuthService) Client() (*http.Client, error) {
	token, err := o.Authenticate()
	if err != nil {
		return nil, fmt.Errorf("authenticate with Google: %w", err)
	}

	tokenSource := o.TokenSource(token)

	return oauth2.NewClient(
		o.ctx,
		tokenSource,
	), nil
}
