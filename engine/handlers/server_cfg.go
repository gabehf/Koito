package handlers

import (
	"net/http"

	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/utils"
)

type ServerConfig struct {
	DefaultTheme     string `json:"default_theme"`
	OidcEnabled      bool   `json:"oidc_enabled"`
	OidcProviderName string `json:"oidc_provider_name,omitempty"`
}

func GetCfgHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := ServerConfig{
			DefaultTheme: cfg.DefaultTheme(),
			OidcEnabled:  cfg.OidcEnabled(),
		}
		if cfg.OidcEnabled() {
			resp.OidcProviderName = cfg.OidcProviderName()
		}
		utils.WriteJSON(w, http.StatusOK, resp)
	}
}
