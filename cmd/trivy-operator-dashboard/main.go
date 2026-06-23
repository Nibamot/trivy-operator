package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		return fmt.Errorf("building in-cluster config: %w", err)
	}

	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		return fmt.Errorf("registering scheme: %w", err)
	}

	ctrlClient, err := ctrlclient.New(cfg, ctrlclient.Options{Scheme: scheme})
	if err != nil {
		return fmt.Errorf("building k8s client: %w", err)
	}

	// Smoke-check cluster connectivity at startup.
	if err := ctrlClient.List(context.Background(), &v1alpha1.VulnerabilityReportList{}); err != nil {
		return fmt.Errorf("cluster connectivity check failed: %w", err)
	}

	dashClient := k8s.NewClient(ctrlClient)
	handler := server.New(dashClient)

	addr := os.Getenv("DASHBOARD_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	fmt.Printf("trivy-operator-dashboard listening on %s\n", addr)
	return http.ListenAndServe(addr, handler)
}
