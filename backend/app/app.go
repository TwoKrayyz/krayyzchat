package app

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/postgres"
	"github.com/TwoKrayyz/krayyzchat/internal/routes"
	"github.com/TwoKrayyz/krayyzchat/internal/database"
	"github.com/TwoKrayyz/krayyzchat/internal/config/server"
	"github.com/TwoKrayyz/krayyzchat/internal/config/session"
)

func App() error {
	db, err := database.Connect()
	if err != nil {
		return err
	}
	defer db.Close()

	if err := session.Load(); err != nil {
		return err
	}

	store, err := postgres.NewStore(db, []byte(session.Key()))
	if err != nil {
		return fmt.Errorf("Something's wrong with the postgres session store: %w", err)
	}

	store.Options(sessions.Options{
		Path:		"/",
		MaxAge:		86400,
		HttpOnly:	true,
		Secure:		false, // Change during production
		SameSite:	http.SameSiteLaxMode,
	})

	if err := server.Load(); err != nil {
		return err
	}/*
func main() {
	handlers.Handlers(router)
}
*/

	gin.SetMode(server.Mode())

	router := gin.New()

	if err := router.SetTrustedProxies(server.TrustedProxies()); err != nil {
		return err
	}

	router.Use(sessions.Sessions("session", store))

	routes.Routes(router)

	router.Static("/public", "../frontend/public")

	if err := router.Run(server.Port()); err != nil {
		return fmt.Errorf("Server failed to start: %w", err)
	}

	return nil
}