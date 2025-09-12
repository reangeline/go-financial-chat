package http

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/reangeline/go-financial-chat/config"
	"github.com/reangeline/go-financial-chat/internal/di"
	route "github.com/reangeline/go-financial-chat/internal/transport/http/routes"
)

func ServerHttp(db *sql.DB, config config.Config) {
	router := chi.NewRouter()

	su, err := di.InitializeCreateUser(db)
	if err != nil {
		log.Fatalf("failed to initialize order controller: %v", err)
	}

	route.InitializeUserRoutes(su, router)

	log.Printf("connect to http://localhost:%s/ for Rest Api", config.HttpAddr)

	err = http.ListenAndServe(":"+config.HttpAddr, router)
	if err != nil {
		panic(err)
	}

}
