package route

import (
	"net/http"
	"path/filepath"

	"github.com/julienschmidt/httprouter"
	httpSwagger "github.com/swaggo/http-swagger"
)

type DocsRoute struct {
	router *httprouter.Router
}

func NewDocsRoute(router *httprouter.Router) *DocsRoute {
	r := &DocsRoute{
		router: router,
	}
	r.registerRoutes()
	return r
}

func (r *DocsRoute) registerRoutes() {
	// Serve the OpenAPI spec file
	r.router.GET("/openapi.yaml", r.serveOpenAPISpec)

	// Serve Swagger UI
	r.router.GET("/swagger/*filepath", r.serveSwaggerUI)
}

// serveOpenAPISpec serves the openapi.yaml file
func (r *DocsRoute) serveOpenAPISpec(w http.ResponseWriter, req *http.Request, _ httprouter.Params) {
	w.Header().Set("Content-Type", "application/yaml")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Get the project root directory
	workingDir := "./"
	specPath := filepath.Join(workingDir, "openapi.yaml")

	http.ServeFile(w, req, specPath)
}

// serveSwaggerUI serves the Swagger UI
func (r *DocsRoute) serveSwaggerUI(w http.ResponseWriter, req *http.Request, ps httprouter.Params) {
	// Create a handler that points to our OpenAPI spec
	swaggerHandler := httpSwagger.Handler(
		httpSwagger.URL("/openapi.yaml"), // URL to the OpenAPI spec
	)

	// Convert httprouter params to standard HTTP handler
	swaggerHandler.ServeHTTP(w, req)
}
