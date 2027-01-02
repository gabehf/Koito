package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/oidcauth"
	"github.com/gabehf/koito/internal/utils"
	"github.com/google/uuid"
)

const oidcTxCookieName = "koito_oidc_tx"

type OidcHandlerStore interface {
	db.UserStore
	db.OidcStore
}

func setOidcTxCookie(w http.ResponseWriter, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     oidcTxCookieName,
		Value:    value,
		Path:     "/apis/web/v1/oidc",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})
}

func clearOidcTxCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     oidcTxCookieName,
		Value:    "",
		Path:     "/apis/web/v1/oidc",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func OidcLoginHandler(auth *oidcauth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		rememberMe := strings.EqualFold(r.URL.Query().Get("remember_me"), "true")
		authURL, browserToken, err := auth.StartAuth(ctx, oidcauth.IntentLogin, 0, rememberMe)
		if err != nil {
			l.Error().Err(err).Msg("OidcLoginHandler: Failed to start OIDC login")
			http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
			return
		}

		setOidcTxCookie(w, browserToken, auth.IsSecureCookie())
		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

func OidcStartLinkHandler(auth *oidcauth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		authURL, browserToken, err := auth.StartAuth(ctx, oidcauth.IntentLink, user.ID, false)
		if err != nil {
			l.Error().Err(err).Msg("OidcStartLinkHandler: Failed to start OIDC account link")
			utils.WriteError(w, "failed to start oidc link", http.StatusInternalServerError)
			return
		}

		setOidcTxCookie(w, browserToken, auth.IsSecureCookie())
		utils.WriteJSON(w, http.StatusOK, map[string]string{
			"auth_url": authURL,
		})
	}
}

func OidcCallbackHandler(store OidcHandlerStore, auth *oidcauth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		clearOidcTxCookie(w, auth.IsSecureCookie())

		if idpErr := r.URL.Query().Get("error"); idpErr != "" {
			l.Debug().Str("idp_error", idpErr).Msg("OidcCallbackHandler: Provider returned error")
			http.Redirect(w, r, "/?oidc_error=cancelled", http.StatusFound)
			return
		}

		txCookie, err := r.Cookie(oidcTxCookieName)
		if err != nil || txCookie.Value == "" {
			l.Debug().Msg("OidcCallbackHandler: Missing browser binding cookie")
			http.Redirect(w, r, "/?oidc_error=invalid_state", http.StatusFound)
			return
		}

		state := r.URL.Query().Get("state")
		code := r.URL.Query().Get("code")

		verified, err := auth.CompleteAuth(ctx, state, code, txCookie.Value)
		if err != nil {
			if errors.Is(err, oidcauth.ErrInvalidState) || errors.Is(err, oidcauth.ErrNonceMismatch) {
				l.Debug().Err(err).Msg("OidcCallbackHandler: Invalid state or nonce")
				http.Redirect(w, r, "/?oidc_error=invalid_state", http.StatusFound)
				return
			}
			l.Warn().Err(err).Msg("OidcCallbackHandler: OIDC authentication verification failed")
			http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
			return
		}

		if verified.Intent == oidcauth.IntentLink {
			handleOidcLinkCallback(w, r, store, verified)
			return
		}

		handleOidcLoginCallback(w, r, store, auth, verified)
	}
}

func handleOidcLinkCallback(w http.ResponseWriter, r *http.Request, store OidcHandlerStore, verified *oidcauth.VerifiedAuth) {
	ctx := r.Context()
	l := logger.FromContext(ctx)

	sessionCookie, err := r.Cookie("koito_session")
	if err != nil {
		l.Debug().Msg("OidcCallbackHandler: Missing session cookie for link callback")
		http.Redirect(w, r, "/?oidc_error=unauthorized", http.StatusFound)
		return
	}
	sid, err := uuid.Parse(sessionCookie.Value)
	if err != nil {
		l.Debug().Msg("OidcCallbackHandler: Invalid session cookie for link callback")
		http.Redirect(w, r, "/?oidc_error=unauthorized", http.StatusFound)
		return
	}
	sessionUser, err := store.GetUserBySession(ctx, sid)
	if err != nil || sessionUser == nil || sessionUser.ID != verified.UserID {
		l.Debug().Msg("OidcCallbackHandler: Session user mismatch on link callback")
		http.Redirect(w, r, "/?oidc_error=unauthorized", http.StatusFound)
		return
	}

	existingUser, err := store.GetUserByOidcSubject(ctx, verified.Issuer, verified.Subject)
	if err != nil {
		l.Error().Err(err).Msg("OidcCallbackHandler: Failed checking existing OIDC link")
		http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
		return
	}
	if existingUser != nil {
		if existingUser.ID == sessionUser.ID {
			http.Redirect(w, r, "/?oidc_linked=1", http.StatusFound)
			return
		}
		l.Warn().Msg("OidcCallbackHandler: OIDC subject already linked to another user")
		http.Redirect(w, r, "/?oidc_error=already_linked", http.StatusFound)
		return
	}

	if _, err := store.SaveOidcLink(ctx, sessionUser.ID, verified.Issuer, verified.Subject); err != nil {
		l.Error().Err(err).Msg("OidcCallbackHandler: Failed to save OIDC link")
		http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
		return
	}

	l.Info().Int32("user_id", sessionUser.ID).Msg("OidcCallbackHandler: Linked OIDC identity")
	http.Redirect(w, r, "/?oidc_linked=1", http.StatusFound)
}

func handleOidcLoginCallback(w http.ResponseWriter, r *http.Request, store OidcHandlerStore, auth *oidcauth.Authenticator, verified *oidcauth.VerifiedAuth) {
	ctx := r.Context()
	l := logger.FromContext(ctx)

	var user *models.User
	var err error

	user, err = store.GetUserByOidcSubject(ctx, verified.Issuer, verified.Subject)
	if err != nil {
		l.Error().Err(err).Msg("OidcCallbackHandler: Database error looking up OIDC link")
		http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
		return
	}

	if user == nil {
		if username, ok := auth.ResolveStaticSubject(verified.Subject); ok {
			user, err = store.GetUserByUsername(ctx, username)
			if err != nil {
				l.Error().Err(err).Msg("OidcCallbackHandler: Database error looking up static OIDC user")
				http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
				return
			}
		}
	}

	if user == nil {
		l.Debug().Msg("OidcCallbackHandler: OIDC subject is not linked to any Koito user")
		http.Redirect(w, r, "/?oidc_error=unlinked", http.StatusFound)
		return
	}

	expiresAt := time.Now().Add(24 * time.Hour)
	if verified.RememberMe {
		expiresAt = time.Now().Add(30 * 24 * time.Hour)
	}

	session, err := store.SaveSession(ctx, user.ID, expiresAt, verified.RememberMe)
	if err != nil {
		l.Error().Err(err).Msg("OidcCallbackHandler: Failed to create session")
		http.Redirect(w, r, "/?oidc_error=failed", http.StatusFound)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "koito_session",
		Value:    session.ID.String(),
		Expires:  expiresAt,
		Path:     "/",
		HttpOnly: true,
		Secure:   auth.IsSecureCookie(),
		SameSite: http.SameSiteLaxMode,
	})

	l.Debug().Int32("user_id", user.ID).Msg("OidcCallbackHandler: User authenticated via OIDC")
	http.Redirect(w, r, "/", http.StatusFound)
}

func GetOidcLinksHandler(store db.OidcStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		links, err := store.GetOidcLinksByUserID(ctx, user.ID)
		if err != nil {
			l.Error().Err(err).Msg("GetOidcLinksHandler: Failed to fetch OIDC links")
			utils.WriteError(w, "failed to retrieve oidc links", http.StatusInternalServerError)
			return
		}

		utils.WriteJSON(w, http.StatusOK, links)
	}
}

func DeleteOidcLinkHandler(store db.OidcStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		linkID, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid id", http.StatusBadRequest)
			return
		}

		if err := store.DeleteOidcLink(ctx, user.ID, linkID); err != nil {
			l.Error().Err(err).Msg("DeleteOidcLinkHandler: Failed to delete OIDC link")
			utils.WriteError(w, "failed to delete oidc link", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
