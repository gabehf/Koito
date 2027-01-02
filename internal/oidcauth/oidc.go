package oidcauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	txTTL        = 10 * time.Minute
	maxPendingTx = 1000
)

var (
	ErrInvalidState   = errors.New("invalid or expired oidc state")
	ErrTokenExchange  = errors.New("oidc token exchange failed")
	ErrInvalidIDToken = errors.New("invalid oidc id token")
	ErrNonceMismatch  = errors.New("oidc nonce mismatch")
)

type Intent string

const (
	IntentLogin Intent = "login"
	IntentLink  Intent = "link"
)

type Config struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	ProviderName string
	Subjects     map[string]string
	HTTPClient   *http.Client
}

type pendingTx struct {
	Intent       Intent
	UserID       int32
	RememberMe   bool
	Nonce        string
	PKCEVerifier string
	BrowserToken string
	ExpiresAt    time.Time
}

type VerifiedAuth struct {
	Intent     Intent
	UserID     int32
	RememberMe bool
	Issuer     string
	Subject    string
}

type Authenticator struct {
	cfg        Config
	httpClient *http.Client

	providerMu   sync.Mutex
	provider     *oidc.Provider
	oauth2Config oauth2.Config
	verifier     *oidc.IDTokenVerifier

	txMu    sync.Mutex
	pending map[string]pendingTx
}

func New(cfg Config) *Authenticator {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	subjects := make(map[string]string, len(cfg.Subjects))
	for k, v := range cfg.Subjects {
		subjects[k] = v
	}
	cfg.Subjects = subjects
	return &Authenticator{
		cfg:        cfg,
		httpClient: client,
		pending:    make(map[string]pendingTx),
	}
}

func (a *Authenticator) IsSecureCookie() bool {
	return strings.HasPrefix(strings.ToLower(a.cfg.RedirectURI), "https://")
}

func (a *Authenticator) ProviderName() string {
	return a.cfg.ProviderName
}

func (a *Authenticator) ResolveStaticSubject(subject string) (string, bool) {
	username, ok := a.cfg.Subjects[subject]
	return username, ok
}

func (a *Authenticator) Warmup(ctx context.Context) error {
	_, _, _, err := a.ensureProvider(ctx)
	return err
}

func (a *Authenticator) ensureProvider(ctx context.Context) (*oidc.Provider, oauth2.Config, *oidc.IDTokenVerifier, error) {
	a.providerMu.Lock()
	defer a.providerMu.Unlock()

	if a.provider != nil {
		return a.provider, a.oauth2Config, a.verifier, nil
	}

	oidcCtx := oidc.ClientContext(ctx, a.httpClient)
	provider, err := oidc.NewProvider(oidcCtx, a.cfg.Issuer)
	if err != nil {
		return nil, oauth2.Config{}, nil, fmt.Errorf("oidc discovery failed: %w", err)
	}

	oauth2Cfg := oauth2.Config{
		ClientID:     a.cfg.ClientID,
		ClientSecret: a.cfg.ClientSecret,
		RedirectURL:  a.cfg.RedirectURI,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID},
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: a.cfg.ClientID,
	})

	a.provider = provider
	a.oauth2Config = oauth2Cfg
	a.verifier = verifier

	return a.provider, a.oauth2Config, a.verifier, nil
}

func (a *Authenticator) StartAuth(ctx context.Context, intent Intent, userID int32, rememberMe bool) (authURL string, browserToken string, err error) {
	_, oauth2Cfg, _, err := a.ensureProvider(ctx)
	if err != nil {
		return "", "", err
	}

	state, err := randomToken(32)
	if err != nil {
		return "", "", fmt.Errorf("generate state: %w", err)
	}
	nonce, err := randomToken(32)
	if err != nil {
		return "", "", fmt.Errorf("generate nonce: %w", err)
	}
	browserToken, err = randomToken(32)
	if err != nil {
		return "", "", fmt.Errorf("generate browser token: %w", err)
	}
	pkceVerifier := oauth2.GenerateVerifier()

	now := time.Now()
	a.txMu.Lock()
	a.pruneExpiredLocked(now)
	if len(a.pending) >= maxPendingTx {
		a.txMu.Unlock()
		return "", "", errors.New("too many pending oidc transactions")
	}
	a.pending[state] = pendingTx{
		Intent:       intent,
		UserID:       userID,
		RememberMe:   rememberMe,
		Nonce:        nonce,
		PKCEVerifier: pkceVerifier,
		BrowserToken: browserToken,
		ExpiresAt:    now.Add(txTTL),
	}
	a.txMu.Unlock()

	authURL = oauth2Cfg.AuthCodeURL(
		state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(pkceVerifier),
	)
	return authURL, browserToken, nil
}

func (a *Authenticator) CompleteAuth(ctx context.Context, state, code, browserToken string) (*VerifiedAuth, error) {
	if state == "" || code == "" || browserToken == "" {
		return nil, ErrInvalidState
	}

	tx, ok := a.popPending(state)
	if !ok || time.Now().After(tx.ExpiresAt) {
		return nil, ErrInvalidState
	}

	if subtle.ConstantTimeCompare([]byte(tx.BrowserToken), []byte(browserToken)) != 1 {
		return nil, ErrInvalidState
	}

	_, oauth2Cfg, verifier, err := a.ensureProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenExchange, err)
	}

	oidcCtx := oidc.ClientContext(ctx, a.httpClient)
	token, err := oauth2Cfg.Exchange(oidcCtx, code, oauth2.VerifierOption(tx.PKCEVerifier))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenExchange, err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, fmt.Errorf("%w: missing id_token", ErrInvalidIDToken)
	}

	idToken, err := verifier.Verify(oidcCtx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidIDToken, err)
	}

	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(tx.Nonce)) != 1 {
		return nil, ErrNonceMismatch
	}

	if idToken.Subject == "" || idToken.Issuer == "" {
		return nil, fmt.Errorf("%w: missing subject or issuer", ErrInvalidIDToken)
	}

	return &VerifiedAuth{
		Intent:     tx.Intent,
		UserID:     tx.UserID,
		RememberMe: tx.RememberMe,
		Issuer:     idToken.Issuer,
		Subject:    idToken.Subject,
	}, nil
}

func (a *Authenticator) popPending(state string) (pendingTx, bool) {
	a.txMu.Lock()
	defer a.txMu.Unlock()
	tx, ok := a.pending[state]
	if ok {
		delete(a.pending, state)
	}
	return tx, ok
}

func (a *Authenticator) pruneExpiredLocked(now time.Time) {
	for k, tx := range a.pending {
		if now.After(tx.ExpiresAt) {
			delete(a.pending, k)
		}
	}
}

func randomToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
