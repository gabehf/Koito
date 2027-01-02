package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestLogger_OmitsSensitiveQueryParameters(t *testing.T) {
	var buf bytes.Buffer
	base := zerolog.New(&buf)

	handler := middleware.WithRequestID(
		middleware.Logger(&base)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/apis/web/v1/oidc/callback?code=secret-auth-code&state=secret-state-val&session_state=sess-123&id_token=jwt-val&password=pw123&period=week",
		nil,
	)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	logged := buf.String()
	assert.Contains(t, logged, `"query.period":"week"`)
	assert.NotContains(t, logged, "secret-auth-code")
	assert.NotContains(t, logged, "secret-state-val")
	assert.NotContains(t, logged, "sess-123")
	assert.NotContains(t, logged, "jwt-val")
	assert.NotContains(t, logged, "pw123")
	assert.NotContains(t, logged, "query.code")
	assert.NotContains(t, logged, "query.state")
	assert.NotContains(t, logged, "query.session_state")
	assert.NotContains(t, logged, "query.id_token")
	assert.NotContains(t, logged, "query.password")
}
