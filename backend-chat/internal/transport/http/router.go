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

	// Upgrader/Hub concretos (troque para gorilla se preferir)
	infra_realtime "github.com/reangeline/go-financial-chat/backend-chat/internal/infra/realtime"
	"github.com/redis/go-redis/v9"
)

func ServerHttp(db *sql.DB, rdb *redis.Client, config config.Config) {
	router := chi.NewRouter()

	// --- OpenAPI / Docs ---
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

	// --- DI de Users/Auth/Messages ---
	su, err := di.InitializeCreateUser(db)
	if err != nil {
		log.Fatalf("failed to initialize user controller: %v", err)
	}
	au, err := di.InitializeAuth(db, rdb, config.SecretJWT)
	if err != nil {
		log.Fatalf("failed to initialize auth controller: %v", err)
	}

	// --- Hub + Upgrader (compartilhados entre WS e Messages) ---
	hub := infra_realtime.NewInMemoryHub()
	// Se quiser WS real no browser, use o Nhooyr (origins permitidos do seu front):
	upgrader := infra_realtime.NewGorillaUpgrader([]string{"*"})

	// WS handler via DI
	wsh, err := di.InitializeWS(upgrader, hub, db)
	if err != nil {
		log.Fatalf("failed to initialize ws: %v", err)
	}

	// Messages handler recebe o MESMO hub (para publicar após salvar)
	mu, err := di.InitializeMessage(db, hub, config)
	if err != nil {
		log.Fatalf("failed to initialize message controller: %v", err)
	}

	// --- Rotas REST e WS ---
	route.InitializeUserRoutes(su, router)
	route.InitializeLoginRoutes(au, router)
	route.InitializeMessageRoutes(mu, router, config.SecretJWT)
	route.InitializeWSRoutes(wsh, router, config.SecretJWT) // GET /ws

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
