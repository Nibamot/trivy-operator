package server

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/ui"
)

// New builds and returns the chi router with all dashboard routes mounted.
func New(client k8s.Client) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Health probe — must not depend on k8s availability
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// API routes
	r.Get("/api/v1/summary", handlers.NewSummaryHandler(client))
	r.Get("/api/v1/namespaces", handlers.NewNamespacesHandler(client))
	r.Get("/api/v1/vulnerabilities", handlers.NewVulnerabilitiesHandler(client))
	r.Get("/api/v1/configaudits", handlers.NewConfigAuditsHandler(client))
	r.Get("/api/v1/exposedsecrets", handlers.NewExposedSecretsHandler(client))
	r.Get("/api/v1/compliance", handlers.NewComplianceListHandler(client))
	r.Get("/api/v1/compliance/{name}", handlers.NewComplianceDetailHandler(client))
	r.Get("/api/v1/infraassessments", handlers.NewInfraAssessmentsHandler(client))
	r.Get("/api/v1/clusterinfraassessments", handlers.NewClusterInfraAssessmentsHandler(client))
	r.Get("/api/v1/rbacassessments", handlers.NewRbacAssessmentsHandler(client))
	r.Get("/api/v1/clusterrbacassessments", handlers.NewClusterRbacAssessmentsHandler(client))
	r.Get("/api/v1/sbomreports", handlers.NewSbomReportsHandler(client))
	r.Get("/api/v1/clustersbomreports", handlers.NewClusterSbomReportsHandler(client))

	// SPA: serve static assets; fall back to index.html for all other paths
	distFS, err := fs.Sub(ui.StaticFiles, "dist")
	if err != nil {
		panic("dashboard: could not sub embed FS: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(distFS))

	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		// If the asset exists, serve it directly; otherwise serve index.html
		// so that React Router can handle client-side navigation.
		if _, err := distFS.Open(r.URL.Path[1:]); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})

	return r
}
