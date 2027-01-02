package cfg

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mapGetenv(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func TestLoadConfig_OIDCDisabledByDefault(t *testing.T) {
	c, err := loadConfig(mapGetenv(map[string]string{}), "test")
	require.NoError(t, err)
	assert.False(t, c.oidcEnabled)
	assert.Empty(t, c.oidcIssuer)
	assert.Empty(t, c.oidcClientID)
	assert.Empty(t, c.oidcClientSecret)
	assert.Empty(t, c.oidcRedirectURI)
	assert.Empty(t, c.oidcSubjects)
}

func TestLoadConfig_OIDCPartialConfigFails(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "issuer only",
			env: map[string]string{
				OIDC_ISSUER_ENV: "https://id.example.com",
			},
		},
		{
			name: "missing redirect uri",
			env: map[string]string{
				OIDC_ISSUER_ENV:    "https://id.example.com",
				OIDC_CLIENT_ID_ENV: "koito-client",
			},
		},
		{
			name: "missing issuer",
			env: map[string]string{
				OIDC_CLIENT_ID_ENV:    "koito-client",
				OIDC_REDIRECT_URI_ENV: "https://koito.example.com/apis/web/v1/oidc/callback",
			},
		},
		{
			name: "missing client id",
			env: map[string]string{
				OIDC_ISSUER_ENV:       "https://id.example.com",
				OIDC_REDIRECT_URI_ENV: "https://koito.example.com/apis/web/v1/oidc/callback",
			},
		},
		{
			name: "invalid issuer url",
			env: map[string]string{
				OIDC_ISSUER_ENV:       "ftp://id.example.com",
				OIDC_CLIENT_ID_ENV:    "koito-client",
				OIDC_REDIRECT_URI_ENV: "https://koito.example.com/apis/web/v1/oidc/callback",
			},
		},
		{
			name: "invalid redirect uri",
			env: map[string]string{
				OIDC_ISSUER_ENV:       "https://id.example.com",
				OIDC_CLIENT_ID_ENV:    "koito-client",
				OIDC_REDIRECT_URI_ENV: "/apis/web/v1/oidc/callback",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadConfig(mapGetenv(tc.env), "test")
			require.Error(t, err)
		})
	}
}

func TestLoadConfig_OIDCValidAndSubjects(t *testing.T) {
	c, err := loadConfig(mapGetenv(map[string]string{
		OIDC_ISSUER_ENV:        "https://id.example.com",
		OIDC_CLIENT_ID_ENV:     "koito-client",
		OIDC_CLIENT_SECRET_ENV: "top-secret",
		OIDC_REDIRECT_URI_ENV:  "https://koito.example.com/apis/web/v1/oidc/callback",
		OIDC_PROVIDER_NAME_ENV: "Pocket ID",
		OIDC_SUBJECTS_ENV:      "# comment\nsub-123=Admin\n, sub-456 = alice \n",
	}), "test")
	require.NoError(t, err)

	assert.True(t, c.oidcEnabled)
	assert.Equal(t, "https://id.example.com", c.oidcIssuer)
	assert.Equal(t, "koito-client", c.oidcClientID)
	assert.Equal(t, "top-secret", c.oidcClientSecret)
	assert.Equal(t, "https://koito.example.com/apis/web/v1/oidc/callback", c.oidcRedirectURI)
	assert.Equal(t, "Pocket ID", c.oidcProviderName)
	assert.Equal(t, map[string]string{
		"sub-123": "admin",
		"sub-456": "alice",
	}, c.oidcSubjects)
}

func TestLoadConfig_OIDCDefaultProviderNameAndPublicClient(t *testing.T) {
	c, err := loadConfig(mapGetenv(map[string]string{
		OIDC_ISSUER_ENV:       "https://id.example.com",
		OIDC_CLIENT_ID_ENV:    "koito-public",
		OIDC_REDIRECT_URI_ENV: "https://koito.example.com/apis/web/v1/oidc/callback",
	}), "test")
	require.NoError(t, err)

	assert.True(t, c.oidcEnabled)
	assert.Empty(t, c.oidcClientSecret)
	assert.Equal(t, "OIDC", c.oidcProviderName)
}

func TestLoadConfig_OIDCInvalidSubjects(t *testing.T) {
	cases := []string{
		"missing-equals",
		"=admin",
		"sub-only=",
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			_, err := loadConfig(mapGetenv(map[string]string{
				OIDC_ISSUER_ENV:       "https://id.example.com",
				OIDC_CLIENT_ID_ENV:    "koito-client",
				OIDC_REDIRECT_URI_ENV: "https://koito.example.com/apis/web/v1/oidc/callback",
				OIDC_SUBJECTS_ENV:     raw,
			}), "test")
			require.Error(t, err)
		})
	}
}
