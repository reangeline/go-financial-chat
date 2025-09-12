package http

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/getkin/kin-openapi/openapi3"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/reangeline/go-financial-chat/config"
	"github.com/reangeline/go-financial-chat/internal/di"
	"github.com/reangeline/go-financial-chat/internal/transport/http/docs"
	route "github.com/reangeline/go-financial-chat/internal/transport/http/routes"
	"github.com/redis/go-redis/v9"
)

func ServerHttp(db *sql.DB, rdb *redis.Client, config config.Config) {

	router := chi.NewRouter()

	loader := &openapi3.Loader{IsExternalRefsAllowed: true}
	doc, err := loader.LoadFromData(docs.OpenAPI) // docs.OpenAPI é o []byte do //go:embed
	if err != nil {
		log.Fatalf("failed to load openapi spec: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		log.Fatalf("invalid openapi spec: %v", err)
	}

	// Docs em runtime
	router.Get("/openapi.yaml", docs.ServeYAML)                                  // serve o YAML embutido
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/openapi.yaml"))) // Swagger UI

	su, err := di.InitializeCreateUser(db)
	if err != nil {
		log.Fatalf("failed to initialize order controller: %v", err)
	}

	au, err := di.InitializeAuth(db, rdb)
	if err != nil {
		log.Fatalf("failed to initialize auth controller: %v", err)
	}

	route.InitializeUserRoutes(su, router)

	route.InitializeLoginRoutes(au, router)

	addr := ":" + config.HttpAddr
	log.Printf("REST:   http://localhost%s/", addr)
	log.Printf("Docs:   http://localhost%s/docs/", addr)
	log.Printf("Spec:   http://localhost%s/openapi.yaml", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(fmt.Errorf("http server error: %w", err))
	}

}
