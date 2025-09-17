package docs

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
)

func ServeYAML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(OpenAPI)
}

// Swagger UI apontando para /openapi.yaml (servido acima)
func SwaggerUI() http.Handler {
	return httpSwagger.Handler(httpSwagger.URL("/openapi.yaml"))
}
