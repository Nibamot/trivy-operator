package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
)

// New builds and returns the chi router with all dashboard routes mounted.
func New(client k8s.Client) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/api/v1/summary", handlers.NewSummaryHandler(client))
	r.Get("/api/v1/namespaces", handlers.NewNamespacesHandler(client))
	r.Get("/api/v1/vulnerabilities", handlers.NewVulnerabilitiesHandler(client))
	r.Get("/api/v1/configaudits", handlers.NewConfigAuditsHandler(client))
	r.Get("/api/v1/exposedsecrets", handlers.NewExposedSecretsHandler(client))
	r.Get("/api/v1/compliance", handlers.NewComplianceListHandler(client))
	r.Get("/api/v1/compliance/{name}", handlers.NewComplianceDetailHandler(client))

	return r
}
