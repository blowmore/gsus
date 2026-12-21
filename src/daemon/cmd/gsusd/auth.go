package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	driveMetadataReadonlyScope = "https://www.googleapis.com/auth/drive.metadata.readonly"
	loginTimeout               = 5 * time.Minute
	requestTimeout             = 20 * time.Second
)

type authManager struct {
	store tokenStore

	mu             sync.Mutex
	pending        bool
	pendingCancel  context.CancelFunc
	pendingMessage string
	needsLogin     bool
	cancelled      bool
	message        string
	source         oauth2.TokenSource
}

var errUnauthenticated = errors.New("not signed in; run `gsus login` first")

func newAuthManager(store tokenStore) *authManager {
	return &authManager{store: store}
}

type persistedTokenSource struct {
	source oauth2.TokenSource
	store  tokenStore

	mu   sync.Mutex
	last *oauth2.Token
}

func newPersistedTokenSource(config *oauth2.Config, token *oauth2.Token, store tokenStore) oauth2.TokenSource {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: requestTimeout})
	return &persistedTokenSource{
		source: oauth2.ReuseTokenSource(token, config.TokenSource(ctx, token)),
		store:  store,
		last:   cloneToken(token),
	}
}

func (source *persistedTokenSource) Token() (*oauth2.Token, error) {
	source.mu.Lock()
	defer source.mu.Unlock()

	token, err := source.source.Token()
	if err != nil {
		return nil, err
	}
	if !sameToken(token, source.last) {
		if err := source.store.Save(token); err != nil {
			return nil, err
		}
		source.last = cloneToken(token)
	}
	return token, nil
}

func cloneToken(token *oauth2.Token) *oauth2.Token {
	if token == nil {
		return nil
	}
	copy := *token
	return &copy
}

func sameToken(left, right *oauth2.Token) bool {
	if left == nil || right == nil {
		return left == right
	}
	return left.AccessToken == right.AccessToken &&
		left.TokenType == right.TokenType &&
		left.RefreshToken == right.RefreshToken &&
		left.Expiry.Equal(right.Expiry)
}

func (manager *authManager) BeginLogin() (string, error) {
	manager.mu.Lock()
	pending := manager.pending
	manager.mu.Unlock()
	if pending {
		return "", errors.New("Google sign-in is already in progress")
	}
	if status, _ := manager.Status(); status == "signed_in" {
		return "", errors.New("already signed in; run `gsus logout` before switching Google accounts")
	}

	clientID, err := loadGoogleClientID()
	if err != nil {
		return "", err
	}
	if clientID == "" {
		return "", errors.New(missingClientIDMessage())
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("start the local OAuth callback listener: %w", err)
	}

	state, err := randomURLSafeString(32)
	if err != nil {
		_ = listener.Close()
		return "", fmt.Errorf("create OAuth state: %w", err)
	}
	verifier := oauth2.GenerateVerifier()
	authConfig := oauthConfig(clientID, "http://"+listener.Addr().String()+"/oauth2callback")
	authorizationURL := authConfig.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent select_account"),
		oauth2.S256ChallengeOption(verifier),
	)

	manager.mu.Lock()
	if manager.pending {
		manager.mu.Unlock()
		_ = listener.Close()
		return "", errors.New("Google sign-in is already in progress")
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)
	manager.pending = true
	manager.cancelled = false
	manager.pendingCancel = cancel
	manager.pendingMessage = "Waiting for Google sign-in to finish in your browser."
	manager.message = ""
	manager.mu.Unlock()

	results := make(chan oauthCallbackResult, 1)
	server := &http.Server{
		Handler:           oauthCallbackHandler(state, results),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case results <- oauthCallbackResult{err: fmt.Errorf("OAuth callback listener failed: %w", err)}:
			default:
			}
		}
	}()
	go manager.finishLogin(ctx, cancel, server, authConfig, verifier, results)

	return authorizationURL, nil
}

type oauthCallbackResult struct {
	code string
	err  error
}

func oauthCallbackHandler(expectedState string, results chan<- oauthCallbackResult) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/oauth2callback" {
			http.NotFound(response, request)
			return
		}

		query := request.URL.Query()
		state := query.Get("state")
		if subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
			writeOAuthPage(response, http.StatusBadRequest, "Sign-in response rejected", "The sign-in response could not be verified. Return to the terminal and try again.")
			return
		}
		if oauthError := query.Get("error"); oauthError != "" {
			writeOAuthPage(response, http.StatusOK, "Sign-in not completed", "You can close this page and return to gsus.")
			once.Do(func() {
				results <- oauthCallbackResult{err: fmt.Errorf("Google sign-in was not completed (%s)", safeOAuthError(oauthError))}
			})
			return
		}

		code := query.Get("code")
		if code == "" {
			writeOAuthPage(response, http.StatusBadRequest, "Sign-in failed", "Google did not return an authorization code. Return to the terminal and try again.")
			once.Do(func() { results <- oauthCallbackResult{err: errors.New("Google did not return an authorization code")} })
			return
		}

		writeOAuthPage(response, http.StatusOK, "Authorization received", "Return to the terminal while gsus finishes sign-in.")
		once.Do(func() { results <- oauthCallbackResult{code: code} })
	})
}

func safeOAuthError(value string) string {
	if value == "access_denied" {
		return "access was denied"
	}
	return "the request was rejected"
}

func writeOAuthPage(response http.ResponseWriter, status int, title, message string) {
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.WriteHeader(status)
	_, _ = io.WriteString(response, "<!doctype html><html><head><title>gsus</title></head><body><h1>"+title+"</h1><p>"+message+"</p></body></html>")
}

func (manager *authManager) finishLogin(
	ctx context.Context,
	cancel context.CancelFunc,
	server *http.Server,
	authConfig *oauth2.Config,
	verifier string,
	results <-chan oauthCallbackResult,
) {
	defer cancel()
	defer func() {
		shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutdownCancel()
		_ = server.Shutdown(shutdownContext)
	}()

	var callback oauthCallbackResult
	select {
	case callback = <-results:
	case <-ctx.Done():
		manager.mu.Lock()
		cancelled := manager.cancelled
		manager.mu.Unlock()
		if cancelled {
			manager.finishLoginError("Google sign-in was cancelled.")
		} else {
			manager.finishLoginError("Google sign-in timed out. Run `gsus login` to try again.")
		}
		return
	}
	if callback.err != nil {
		manager.finishLoginError(callback.err.Error())
		return
	}

	exchangeContext := context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: requestTimeout})
	token, err := authConfig.Exchange(exchangeContext, callback.code, oauth2.VerifierOption(verifier))
	if err != nil {
		manager.finishLoginError("Google could not complete sign-in. Check your OAuth client setup and try again.")
		return
	}
	if token.RefreshToken == "" {
		manager.finishLoginError("Google did not provide offline access. Run `gsus login` again and approve access.")
		return
	}
	if err := manager.store.Save(token); err != nil {
		manager.finishLoginError("Google sign-in succeeded, but the token could not be stored in Secret Service.")
		return
	}

	manager.mu.Lock()
	manager.pending = false
	manager.pendingCancel = nil
	manager.pendingMessage = ""
	manager.needsLogin = false
	manager.message = ""
	manager.source = newPersistedTokenSource(authConfig, token, manager.store)
	manager.mu.Unlock()
	log.Print("Google Drive sign-in completed")
}

func (manager *authManager) finishLoginError(message string) {
	manager.mu.Lock()
	manager.pending = false
	manager.pendingCancel = nil
	manager.pendingMessage = ""
	manager.needsLogin = false
	manager.message = message
	manager.mu.Unlock()
	log.Printf("Google Drive sign-in did not complete: %s", message)
}

func (manager *authManager) CancelLogin() {
	manager.mu.Lock()
	cancel := manager.pendingCancel
	manager.cancelled = true
	manager.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (manager *authManager) Status() (string, string) {
	manager.mu.Lock()
	if manager.pending {
		message := manager.pendingMessage
		manager.mu.Unlock()
		return "authenticating", message
	}
	if manager.needsLogin {
		message := manager.message
		manager.mu.Unlock()
		return "reauth_required", message
	}
	message := manager.message
	source := manager.source
	manager.mu.Unlock()

	if source == nil {
		token, err := manager.store.Load()
		if errors.Is(err, errNoStoredToken) {
			return "signed_out", message
		}
		if err != nil {
			return "unavailable", "Secret Service is unavailable or could not read the saved authorization."
		}
		clientID, err := loadGoogleClientID()
		if err != nil {
			return "unavailable", "The Google OAuth configuration could not be read."
		}
		if clientID == "" {
			return "unavailable", missingClientIDMessage()
		}
		authConfig := oauthConfig(clientID, "")
		source = newPersistedTokenSource(authConfig, token, manager.store)
		manager.mu.Lock()
		if manager.source == nil {
			manager.source = source
		} else {
			source = manager.source
		}
		manager.mu.Unlock()
	}

	if _, err := source.Token(); err != nil {
		if isInvalidGrant(err) {
			manager.markNeedsLogin("Google authorization expired or was revoked. Run `gsus login` again.")
			return "reauth_required", "Google authorization expired or was revoked. Run `gsus login` again."
		}
		return "unavailable", "Could not check Google authorization. Check the network connection and try again."
	}
	return "signed_in", message
}

func oauthConfig(clientID, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:    clientID,
		Endpoint:    google.Endpoint,
		Scopes:      []string{driveMetadataReadonlyScope},
		RedirectURL: redirectURL,
	}
}

func (manager *authManager) getTokenSource() (oauth2.TokenSource, error) {
	manager.mu.Lock()
	if manager.source != nil {
		source := manager.source
		manager.mu.Unlock()
		return source, nil
	}
	manager.mu.Unlock()

	token, err := manager.store.Load()
	if err != nil {
		return nil, err
	}
	clientID, err := loadGoogleClientID()
	if err != nil {
		return nil, err
	}
	if clientID == "" {
		return nil, errors.New(missingClientIDMessage())
	}

	source := newPersistedTokenSource(oauthConfig(clientID, ""), token, manager.store)
	manager.mu.Lock()
	if manager.source == nil {
		manager.source = source
	} else {
		source = manager.source
	}
	manager.mu.Unlock()
	return source, nil
}

func (manager *authManager) markNeedsLogin(message string) {
	manager.mu.Lock()
	manager.needsLogin = true
	manager.message = message
	manager.source = nil
	manager.mu.Unlock()
}

func (manager *authManager) Logout(ctx context.Context) error {
	token, loadErr := manager.store.Load()
	if loadErr != nil && !errors.Is(loadErr, errNoStoredToken) {
		return loadErr
	}

	manager.mu.Lock()
	cancel := manager.pendingCancel
	manager.cancelled = cancel != nil
	manager.pending = false
	manager.pendingCancel = nil
	manager.pendingMessage = ""
	manager.needsLogin = false
	manager.message = ""
	manager.source = nil
	manager.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if errors.Is(loadErr, errNoStoredToken) {
		return nil
	}

	revokeErr := revokeGoogleToken(ctx, token)
	deleteErr := manager.store.Delete()
	if deleteErr != nil {
		return deleteErr
	}
	if revokeErr != nil {
		return fmt.Errorf("saved authorization was removed locally, but Google's grant could not be revoked: %w", revokeErr)
	}
	log.Print("Google Drive authorization was removed")
	return nil
}

func revokeGoogleToken(ctx context.Context, token *oauth2.Token) error {
	if token == nil {
		return nil
	}
	value := token.RefreshToken
	if value == "" {
		value = token.AccessToken
	}
	if value == "" {
		return nil
	}

	requestContext, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestContext, http.MethodPost,
		"https://oauth2.googleapis.com/revoke", strings.NewReader(url.Values{"token": {value}}.Encode()))
	if err != nil {
		return fmt.Errorf("create Google revocation request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("send Google revocation request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Google token revocation returned HTTP %d", response.StatusCode)
	}
	return nil
}

func (manager *authManager) accessTokenSource() (oauth2.TokenSource, error) {
	source, err := manager.getTokenSource()
	if errors.Is(err, errNoStoredToken) {
		return nil, errUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	if _, err := source.Token(); err != nil {
		if isInvalidGrant(err) {
			manager.markNeedsLogin("Google authorization expired or was revoked. Run `gsus login` again.")
			return nil, errors.New("Google authorization expired or was revoked; run `gsus login` again")
		}
		return nil, errors.New("could not refresh Google authorization; check the network and try again")
	}
	return source, nil
}

func isInvalidGrant(err error) bool {
	var retrieveError *oauth2.RetrieveError
	return errors.As(err, &retrieveError) && retrieveError.ErrorCode == "invalid_grant"
}

func randomURLSafeString(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
