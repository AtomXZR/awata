package middleware

import (
	"net/http"
	"strings"

	"github.com/atomxzr/awata/internal/config"
	"github.com/atomxzr/awata/internal/response"
)

//

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		auth = strings.TrimSpace(auth)

		if auth != config.GetConf().Secret {
			response.WriteErrorResponse(w, http.StatusUnauthorized, "auth_error", "Unauthorized")
			return
		}

		next.ServeHTTP(w, r)
	})
}
