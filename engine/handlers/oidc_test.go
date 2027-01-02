package handlers_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gabehf/koito/engine/handlers"
	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/oidcauth"
	"github.com/go-chi/chi/v5"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeOIDCProvider struct {
	server        *httptest.Server
	privateKey    *rsa.PrivateKey
	kid           string
	expectedCode  string
	lastChallenge string
	lastNonce     string
	tokenSub      string
	tokenAud      string
	tokenIss      string
	tokenNonce    string
	tokenExp      time.Time
	signWithWrong bool
	pkceVerified  bool
}

func newFakeOIDCProvider(t *testing.T) *fakeOIDCProvider {
	t.Helper()
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	fp := &fakeOIDCProvider{
		privateKey:   privKey,
		kid:          "test-key-1",
		expectedCode: "auth-code-xyz",
		tokenSub:     "pocket-sub-123",
		tokenAud:     "koito-client-id",
		tokenExp:     time.Now().Add(5 * time.Minute),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                fp.server.URL,
			"authorization_endpoint":                fp.server.URL + "/authorize",
			"token_endpoint":                        fp.server.URL + "/token",
			"jwks_uri":                              fp.server.URL + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})

	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		jwk := jose.JSONWebKey{
			Key:       &fp.privateKey.PublicKey,
			KeyID:     fp.kid,
			Algorithm: string(jose.RS256),
			Use:       "sig",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{jwk}})
	})

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		if r.FormValue("code") != fp.expectedCode {
			http.Error(w, "invalid_grant", http.StatusBadRequest)
			return
		}
		verifier := r.FormValue("code_verifier")
		if fp.lastChallenge != "" {
			sum := sha256.Sum256([]byte(verifier))
			computed := base64.RawURLEncoding.EncodeToString(sum[:])
			if computed != fp.lastChallenge {
				http.Error(w, "invalid_pkce", http.StatusBadRequest)
				return
			}
			fp.pkceVerified = true
		}

		iss := fp.tokenIss
		if iss == "" {
			iss = fp.server.URL
		}
		nonce := fp.tokenNonce
		if nonce == "" {
			nonce = fp.lastNonce
		}

		signingKey := fp.privateKey
		if fp.signWithWrong {
			otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
			require.NoError(t, err)
			signingKey = otherKey
		}

		signer, err := jose.NewSigner(
			jose.SigningKey{Algorithm: jose.RS256, Key: signingKey},
			(&jose.SignerOptions{}).WithHeader("kid", fp.kid),
		)
		require.NoError(t, err)

		claims := map[string]any{
			"iss":   iss,
			"sub":   fp.tokenSub,
			"aud":   fp.tokenAud,
			"exp":   fp.tokenExp.Unix(),
			"iat":   time.Now().Unix(),
			"nonce": nonce,
		}
		payload, err := json.Marshal(claims)
		require.NoError(t, err)
		jwsObj, err := signer.Sign(payload)
		require.NoError(t, err)
		idToken, err := jwsObj.CompactSerialize()
		require.NoError(t, err)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "fake-access-token",
			"token_type":   "Bearer",
			"expires_in":   300,
			"id_token":     idToken,
		})
	})

	fp.server = httptest.NewServer(mux)
	t.Cleanup(fp.server.Close)
	return fp
}

func setupOidcTestRouter(t *testing.T, fp *fakeOIDCProvider, subjects map[string]string) (*chi.Mux, *sqlite.Sqlite, *oidcauth.Authenticator) {
	t.Helper()
	store, err := sqlite.NewInMemory()
	require.NoError(t, err)
	t.Cleanup(func() { store.Close(context.Background()) })

	auth := oidcauth.New(oidcauth.Config{
		Issuer:       fp.server.URL,
		ClientID:     "koito-client-id",
		ClientSecret: "koito-client-secret",
		RedirectURI:  "https://koito.example.com/apis/web/v1/oidc/callback",
		ProviderName: "Pocket ID",
		Subjects:     subjects,
		HTTPClient:   fp.server.Client(),
	})

	r := chi.NewRouter()
	r.Route("/apis/web/v1", func(r chi.Router) {
		r.Post("/login", handlers.LoginHandler(store))
		r.Get("/oidc/login", handlers.OidcLoginHandler(auth))
		r.Get("/oidc/callback", handlers.OidcCallbackHandler(store, auth))
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(store, middleware.AuthModeSessionCookie))
			r.Get("/user", handlers.MeHandler())
			r.Get("/user/oidc", handlers.GetOidcLinksHandler(store))
			r.Post("/user/oidc/link", handlers.OidcStartLinkHandler(auth))
			r.Delete("/user/oidc/{id}", handlers.DeleteOidcLinkHandler(store))
		})
	})

	return r, store, auth
}

func startOidcLoginRequest(t *testing.T, r http.Handler, fp *fakeOIDCProvider, query string) (state string, txCookie *http.Cookie) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/login"+query, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusFound, rec.Code)
	loc, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)

	q := loc.Query()
	state = q.Get("state")
	require.NotEmpty(t, state)
	assert.Equal(t, "S256", q.Get("code_challenge_method"))
	assert.NotEmpty(t, q.Get("code_challenge"))
	assert.NotEmpty(t, q.Get("nonce"))
	assert.Equal(t, "https://koito.example.com/apis/web/v1/oidc/callback", q.Get("redirect_uri"))

	fp.lastChallenge = q.Get("code_challenge")
	fp.lastNonce = q.Get("nonce")

	for _, c := range rec.Result().Cookies() {
		if c.Name == "koito_oidc_tx" {
			txCookie = c
		}
	}
	require.NotNil(t, txCookie)
	assert.True(t, txCookie.HttpOnly)
	assert.True(t, txCookie.Secure)
	assert.Equal(t, http.SameSiteLaxMode, txCookie.SameSite)
	return state, txCookie
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestOidcLogin_SuccessViaDatabaseLinkAndReplayRejected(t *testing.T) {
	fp := newFakeOIDCProvider(t)
	r, store, _ := setupOidcTestRouter(t, fp, nil)

	ctx := context.Background()
	user, err := store.SaveUser(ctx, db.SaveUserOpts{
		Username: "caio",
		Password: "localpassword123",
		Role:     models.UserRoleAdmin,
	})
	require.NoError(t, err)
	_, err = store.SaveOidcLink(ctx, user.ID, fp.server.URL, "pocket-sub-123")
	require.NoError(t, err)

	state, txCookie := startOidcLoginRequest(t, r, fp, "?remember_me=true")

	cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
	cbReq.AddCookie(txCookie)
	cbRec := httptest.NewRecorder()
	r.ServeHTTP(cbRec, cbReq)

	require.Equal(t, http.StatusFound, cbRec.Code)
	assert.Equal(t, "/", cbRec.Header().Get("Location"))
	assert.True(t, fp.pkceVerified, "PKCE S256 verifier must be validated by token endpoint")

	sessionCookie := findCookie(cbRec.Result().Cookies(), "koito_session")
	require.NotNil(t, sessionCookie)
	assert.True(t, sessionCookie.HttpOnly)
	assert.True(t, sessionCookie.Secure)

	clearedTx := findCookie(cbRec.Result().Cookies(), "koito_oidc_tx")
	require.NotNil(t, clearedTx)
	assert.Equal(t, -1, clearedTx.MaxAge)

	// Verify the minted session works on /apis/web/v1/user.
	meReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
	meReq.AddCookie(sessionCookie)
	meRec := httptest.NewRecorder()
	r.ServeHTTP(meRec, meReq)
	require.Equal(t, http.StatusOK, meRec.Code)
	assert.Contains(t, meRec.Body.String(), `"username":"caio"`)

	// Replaying the same callback state must fail.
	replayReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
	replayReq.AddCookie(txCookie)
	replayRec := httptest.NewRecorder()
	r.ServeHTTP(replayRec, replayReq)
	require.Equal(t, http.StatusFound, replayRec.Code)
	assert.Equal(t, "/?oidc_error=invalid_state", replayRec.Header().Get("Location"))
	assert.Nil(t, findCookie(replayRec.Result().Cookies(), "koito_session"))
}

func TestOidcLogin_SuccessViaStaticSubjectsFallback(t *testing.T) {
	fp := newFakeOIDCProvider(t)
	r, store, _ := setupOidcTestRouter(t, fp, map[string]string{
		"pocket-sub-123": "caio",
	})

	_, err := store.SaveUser(context.Background(), db.SaveUserOpts{
		Username: "caio",
		Password: "localpassword123",
		Role:     models.UserRoleAdmin,
	})
	require.NoError(t, err)

	state, txCookie := startOidcLoginRequest(t, r, fp, "")

	cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
	cbReq.AddCookie(txCookie)
	cbRec := httptest.NewRecorder()
	r.ServeHTTP(cbRec, cbReq)

	require.Equal(t, http.StatusFound, cbRec.Code)
	assert.Equal(t, "/", cbRec.Header().Get("Location"))
	assert.NotNil(t, findCookie(cbRec.Result().Cookies(), "koito_session"))
}

func TestOidcLogin_SecurityRejectionCases(t *testing.T) {
	t.Run("unmapped subject does not create user or session", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		r, store, _ := setupOidcTestRouter(t, fp, nil)
		_, err := store.SaveUser(context.Background(), db.SaveUserOpts{
			Username: "caio",
			Password: "localpassword123",
			Role:     models.UserRoleAdmin,
		})
		require.NoError(t, err)

		state, txCookie := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(txCookie)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)

		assert.Equal(t, http.StatusFound, cbRec.Code)
		assert.Equal(t, "/?oidc_error=unlinked", cbRec.Header().Get("Location"))
		assert.Nil(t, findCookie(cbRec.Result().Cookies(), "koito_session"))
		count, err := store.CountUsers(context.Background())
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("cancelled login redirects cleanly", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?error=access_denied", nil)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, http.StatusFound, cbRec.Code)
		assert.Equal(t, "/?oidc_error=cancelled", cbRec.Header().Get("Location"))
	})

	t.Run("wrong browser binding cookie rejected", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		state, _ := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(&http.Cookie{Name: "koito_oidc_tx", Value: "wrong-browser-token"})
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, "/?oidc_error=invalid_state", cbRec.Header().Get("Location"))
		assert.Nil(t, findCookie(cbRec.Result().Cookies(), "koito_session"))
	})

	t.Run("nonce mismatch rejected", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		fp.tokenNonce = "tampered-nonce"
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		state, txCookie := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(txCookie)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, "/?oidc_error=invalid_state", cbRec.Header().Get("Location"))
	})

	t.Run("expired id token rejected", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		fp.tokenExp = time.Now().Add(-5 * time.Minute)
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		state, txCookie := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(txCookie)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, "/?oidc_error=failed", cbRec.Header().Get("Location"))
	})

	t.Run("wrong audience rejected", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		fp.tokenAud = "some-other-client"
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		state, txCookie := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(txCookie)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, "/?oidc_error=failed", cbRec.Header().Get("Location"))
	})

	t.Run("invalid signature rejected", func(t *testing.T) {
		fp := newFakeOIDCProvider(t)
		fp.signWithWrong = true
		r, _, _ := setupOidcTestRouter(t, fp, nil)
		state, txCookie := startOidcLoginRequest(t, r, fp, "")
		cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
		cbReq.AddCookie(txCookie)
		cbRec := httptest.NewRecorder()
		r.ServeHTTP(cbRec, cbReq)
		assert.Equal(t, "/?oidc_error=failed", cbRec.Header().Get("Location"))
	})
}

func TestOidcAccountLinking_EndToEndAndSessionEnforcement(t *testing.T) {
	fp := newFakeOIDCProvider(t)
	r, store, _ := setupOidcTestRouter(t, fp, nil)

	ctx := context.Background()
	user, err := store.SaveUser(ctx, db.SaveUserOpts{
		Username: "caio",
		Password: "localpassword123",
		Role:     models.UserRoleAdmin,
	})
	require.NoError(t, err)
	apiKey, err := store.SaveApiKey(ctx, db.SaveApiKeyOpts{
		UserID: user.ID,
		Key:    "test-api-key-value",
		Label:  "Scrobbler",
	})
	require.NoError(t, err)

	// API key must NOT be allowed to access OIDC account linking endpoints.
	apiKeyReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user/oidc", nil)
	apiKeyReq.Header.Set("Authorization", "Token "+apiKey.Key)
	apiKeyRec := httptest.NewRecorder()
	r.ServeHTTP(apiKeyRec, apiKeyReq)
	assert.Equal(t, http.StatusUnauthorized, apiKeyRec.Code)

	// Local password login continues to work unchanged.
	loginReq := httptest.NewRequest(http.MethodPost, "/apis/web/v1/login", strings.NewReader(`{"username":"caio","password":"localpassword123"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, loginReq)
	require.Equal(t, http.StatusNoContent, loginRec.Code)
	sessionCookie := findCookie(loginRec.Result().Cookies(), "koito_session")
	require.NotNil(t, sessionCookie)

	// Start OIDC account linking using active session cookie.
	linkReq := httptest.NewRequest(http.MethodPost, "/apis/web/v1/user/oidc/link", nil)
	linkReq.AddCookie(sessionCookie)
	linkRec := httptest.NewRecorder()
	r.ServeHTTP(linkRec, linkReq)
	require.Equal(t, http.StatusOK, linkRec.Code)

	var linkBody struct {
		AuthURL string `json:"auth_url"`
	}
	require.NoError(t, json.Unmarshal(linkRec.Body.Bytes(), &linkBody))
	authURL, err := url.Parse(linkBody.AuthURL)
	require.NoError(t, err)
	state := authURL.Query().Get("state")
	fp.lastChallenge = authURL.Query().Get("code_challenge")
	fp.lastNonce = authURL.Query().Get("nonce")
	txCookie := findCookie(linkRec.Result().Cookies(), "koito_oidc_tx")
	require.NotNil(t, txCookie)

	// Callback WITH matching session cookie persists the link.
	cbReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(state)+"&code="+fp.expectedCode, nil)
	cbReq.AddCookie(txCookie)
	cbReq.AddCookie(sessionCookie)
	cbRec := httptest.NewRecorder()
	r.ServeHTTP(cbRec, cbReq)
	require.Equal(t, http.StatusFound, cbRec.Code)
	assert.Equal(t, "/?oidc_linked=1", cbRec.Header().Get("Location"))

	// List linked identities.
	listReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user/oidc", nil)
	listReq.AddCookie(sessionCookie)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code)
	var links []models.OidcLink
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &links))
	require.Len(t, links, 1)
	assert.Equal(t, fp.server.URL, links[0].Issuer)
	assert.Equal(t, "pocket-sub-123", links[0].Subject)

	// Unlink identity.
	delReq := httptest.NewRequest(http.MethodDelete, "/apis/web/v1/user/oidc/1", nil)
	delReq.AddCookie(sessionCookie)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
	require.Equal(t, http.StatusNoContent, delRec.Code)

	listAfterReq := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user/oidc", nil)
	listAfterReq.AddCookie(sessionCookie)
	listAfterRec := httptest.NewRecorder()
	r.ServeHTTP(listAfterRec, listAfterReq)
	require.Equal(t, http.StatusOK, listAfterRec.Code)
	var linksAfter []models.OidcLink
	require.NoError(t, json.Unmarshal(listAfterRec.Body.Bytes(), &linksAfter))
	assert.Empty(t, linksAfter)

	// Link callback without a matching session cookie must be rejected.
	linkReq2 := httptest.NewRequest(http.MethodPost, "/apis/web/v1/user/oidc/link", nil)
	linkReq2.AddCookie(sessionCookie)
	linkRec2 := httptest.NewRecorder()
	r.ServeHTTP(linkRec2, linkReq2)
	require.Equal(t, http.StatusOK, linkRec2.Code)
	var linkBody2 struct {
		AuthURL string `json:"auth_url"`
	}
	require.NoError(t, json.Unmarshal(linkRec2.Body.Bytes(), &linkBody2))
	authURL2, err := url.Parse(linkBody2.AuthURL)
	require.NoError(t, err)
	fp.lastChallenge = authURL2.Query().Get("code_challenge")
	fp.lastNonce = authURL2.Query().Get("nonce")
	txCookie2 := findCookie(linkRec2.Result().Cookies(), "koito_oidc_tx")
	require.NotNil(t, txCookie2)

	cbNoSess := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(authURL2.Query().Get("state"))+"&code="+fp.expectedCode, nil)
	cbNoSess.AddCookie(txCookie2)
	cbNoSessRec := httptest.NewRecorder()
	r.ServeHTTP(cbNoSessRec, cbNoSess)
	assert.Equal(t, http.StatusFound, cbNoSessRec.Code)
	assert.Equal(t, "/?oidc_error=unauthorized", cbNoSessRec.Header().Get("Location"))

	// Linking a subject already owned by another user must be rejected.
	otherUser, err := store.SaveUser(ctx, db.SaveUserOpts{
		Username: "bob",
		Password: "otherpassword123",
		Role:     models.UserRoleUser,
	})
	require.NoError(t, err)
	_, err = store.SaveOidcLink(ctx, otherUser.ID, fp.server.URL, "pocket-sub-123")
	require.NoError(t, err)

	linkReq3 := httptest.NewRequest(http.MethodPost, "/apis/web/v1/user/oidc/link", nil)
	linkReq3.AddCookie(sessionCookie)
	linkRec3 := httptest.NewRecorder()
	r.ServeHTTP(linkRec3, linkReq3)
	require.Equal(t, http.StatusOK, linkRec3.Code)
	var linkBody3 struct {
		AuthURL string `json:"auth_url"`
	}
	require.NoError(t, json.Unmarshal(linkRec3.Body.Bytes(), &linkBody3))
	authURL3, err := url.Parse(linkBody3.AuthURL)
	require.NoError(t, err)
	fp.lastChallenge = authURL3.Query().Get("code_challenge")
	fp.lastNonce = authURL3.Query().Get("nonce")
	txCookie3 := findCookie(linkRec3.Result().Cookies(), "koito_oidc_tx")
	require.NotNil(t, txCookie3)

	cbDup := httptest.NewRequest(http.MethodGet, "/apis/web/v1/oidc/callback?state="+url.QueryEscape(authURL3.Query().Get("state"))+"&code="+fp.expectedCode, nil)
	cbDup.AddCookie(txCookie3)
	cbDup.AddCookie(sessionCookie)
	cbDupRec := httptest.NewRecorder()
	r.ServeHTTP(cbDupRec, cbDup)
	assert.Equal(t, http.StatusFound, cbDupRec.Code)
	assert.Equal(t, "/?oidc_error=already_linked", cbDupRec.Header().Get("Location"))
}
