package handlers

import (
	"net/http"

	"github.com/atomxzr/awata/internal/handlers/get_avatar"
	"github.com/atomxzr/awata/internal/middleware"
	"github.com/go-chi/chi/v5"
)

//

func GetRouter() *chi.Mux {
	r := chi.NewRouter()

	//

	r.With(middleware.AuthMiddleware).Post("/avatar", setAvatar)

	r.Get("/avatar/{ident:[0-9a-f]{32}}", func(w http.ResponseWriter, r *http.Request) {
		get_avatar.GetAvatar(w, r, "md5")
	})

	r.Get("/avatar/{ident:[0-9a-f]{64}}", func(w http.ResponseWriter, r *http.Request) {
		get_avatar.GetAvatar(w, r, "sha256")
	})

	r.Get("/avatar", func(w http.ResponseWriter, r *http.Request) {
		get_avatar.GetAvatar(w, r, "sha256")
	})

	//

	return r
}
