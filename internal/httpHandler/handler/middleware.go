package handler

import (
	"context"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler/httplib"
	"log/slog"
	"net/http"
	"strings"
)

const (
	authHeader       = "Authorization"
	prefixAuthHeader = "Bearer"
)

// userIdentity it's func for check user identity using JWTtoken
func (h *Handler) userIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get(authHeader)
		if header == "" {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "empty auth header")
			return
		}

		//headerParts := strings.Split(header, " ")
		//if len(headerParts) != 2 {
		//	httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "invalid auth header")
		//	return
		//}
		if !strings.HasPrefix(header, prefixAuthHeader) {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "invalid auth header")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, prefixAuthHeader))

		tokenInfo, err := h.service.Auth.ParseToken(token)
		if err != nil {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, err.Error())
			return
		}

		h.logg.Debug("userIdentity middleware",
			slog.Int("user_id", tokenInfo.UserID),
			slog.String("user_role", tokenInfo.UserRole),
			//slog.String("token", headerParts[1][:10]+"..."))
			slog.String("token", token))

		//r.Header.Set(userCtx, strconv.Itoa(userID))
		ctx := context.WithValue(r.Context(), httplib.UserIDKeyCTX, tokenInfo.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// adminIdentity it's func for check admin identity using JWTtoken
func (h *Handler) adminIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get(authHeader)
		if header == "" {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "empty auth header")
			return
		}

		headerParts := strings.Split(header, " ")
		if len(headerParts) != 2 {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "invalid auth header")
			return
		}

		tokenInfo, err := h.service.Auth.ParseToken(headerParts[1])
		if err != nil {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, err.Error())
			return
		}

		h.logg.Debug("adminIdentity middleware",
			slog.Int("user_id", tokenInfo.UserID),
			slog.String("user_role", tokenInfo.UserRole))

		if tokenInfo.UserRole != "admin" {
			httplib.NewErrorResponse(w, h.logg, http.StatusUnauthorized, "you are not admin")
			return
		}

		ctx := context.WithValue(r.Context(), httplib.UserIDKeyCTX, tokenInfo.UserID)
		ctx = context.WithValue(ctx, httplib.UserRoleKeyCTX, tokenInfo.UserRole)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
