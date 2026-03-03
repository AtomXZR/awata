package handlers

import (
	"github.com/atomxzr/awata/internal/middleware"
	"github.com/go-chi/chi/v5"
)

//

func GetRouter() *chi.Mux {
	r := chi.NewRouter()

	//

	r.With(middleware.AuthMiddleware).Post("/avatar", setAvatar)

	//

	return r
}
