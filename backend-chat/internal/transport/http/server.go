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

	"github.com/reangeline/go-financial-chat/backend-chat/config"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/di"
	"github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/docs"
	route "github.com/reangeline/go-financial-chat/backend-chat/internal/transport/http/routes"

	infra_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/realtime"
	"github.com/redis/go-redis/v9"

	"github.com/go-chi/cors"
)

func ServerHttp(db *sql.DB, rdb *redis.Client, config config.Config) {
	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization", "X-User-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // 5 min
	}))

	loader := &openapi3.Loader{IsExternalRefsAllowed: true}
	doc, err := loader.LoadFromData(docs.OpenAPI)
	if err != nil {
		log.Fatalf("failed to load openapi spec: %v", err)
	}

	if err := doc.Validate(context.Background()); err != nil {
		log.Fatalf("invalid openapi spec: %v", err)
	}

	router.Get("/openapi.yaml", docs.ServeYAML)
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/openapi.yaml")))

	su, err := di.InitializeCreateUser(db)
	if err != nil {
		log.Fatalf("failed to initialize user controller: %v", err)
	}

	au, err := di.InitializeAuth(db, rdb, config.SecretJWT)
	if err != nil {
		log.Fatalf("failed to initialize auth controller: %v", err)
	}

	hub := infra_realtime.NewInMemoryHub()
	upgrader := infra_realtime.NewGorillaUpgrader([]string{"*"})

	wsh, err := di.InitializeWS(upgrader, hub, db, config)
	if err != nil {
		log.Fatalf("failed to initialize ws: %v", err)
	}

	mu, err := di.InitializeMessage(db, hub, config)
	if err != nil {
		log.Fatalf("failed to initialize message: %v", err)
	}

	ro, err := di.InitializeRoom(db)
	if err != nil {
		log.Fatalf("failed to initialize room: %v", err)
	}

	route.InitializeUserRoutes(su, router)
	route.InitializeLoginRoutes(au, router)
	route.InitializeMessageRoutes(mu, router, config.SecretJWT)
	route.InitializeWSRoutes(wsh, router)
	route.InitializeRoomRoutes(ro, router, config.SecretJWT)

	if err := di.InitializeBotResultConsumer(db, hub, config); err != nil {
		log.Fatalf("init result consumer: %v", err)
	}

	addr := ":" + config.HttpAddr
	log.Printf("REST:   http://localhost%s/", addr)
	log.Printf("Docs:   http://localhost%s/docs/", addr)
	log.Printf("Spec:   http://localhost%s/openapi.yaml", addr)
	log.Printf("WS:     ws://localhost%s/ws?room_id=general", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(fmt.Errorf("http server error: %w", err))
	}
}
