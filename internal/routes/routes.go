package routes

import (
	"database/sql"

	"github.com/go-chi/chi/v5"
	"github.com/kolozjnr/techgistblog/internal/handlers"
	"github.com/kolozjnr/techgistblog/internal/repositories"
	"github.com/kolozjnr/techgistblog/internal/services"
)

func SetupRoutes(db *sql.DB) *chi.Mux {
	r := chi.NewRouter()
	UserRepo := repositories.NewUserRepository(db)
	UserService := services.NewUserService(UserRepo, nil)
	UserHandler := handlers.NewUserHandler(UserService)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/users", UserHandler.CreateUser)
		r.Put("/users", UserHandler.UpdateUser)
	})
	return r
}
