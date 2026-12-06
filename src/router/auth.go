package router

import (
	"mux-mongo-api/src/controller"
	"mux-mongo-api/src/middleware"

	"github.com/gorilla/mux"
)

// SetupAuthRoutes registers the public auth endpoints and the protected profile endpoint.
func SetupAuthRoutes(r *mux.Router) {
	auth := r.PathPrefix("/api/auth").Subrouter()

	// Register and login cannot sit behind token middleware: a caller has no token yet.
	auth.HandleFunc("/register", controller.CreateUser).Methods("POST")
	auth.HandleFunc("/login", controller.LoginUser).Methods("POST")

	protected := r.PathPrefix("/api/auth").Subrouter()
	protected.Use(middleware.CheckToken)
	protected.HandleFunc("/me", controller.CurrentUser).Methods("GET")
}
