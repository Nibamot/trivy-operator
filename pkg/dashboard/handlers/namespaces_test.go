package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
)

func TestNamespacesHandler_IncludesNewReportTypes(t *testing.T) {
	fc := &fakeClient{
		infraReports: []v1alpha1.InfraAssessmentReport{
			{ObjectMeta: metav1.ObjectMeta{Name: "i1", Namespace: "infra-ns"}},
		},
		rbacReports: []v1alpha1.RbacAssessmentReport{
			{ObjectMeta: metav1.ObjectMeta{Name: "r1", Namespace: "rbac-ns"}},
		},
		sbomReports: []v1alpha1.SbomReport{
			{ObjectMeta: metav1.ObjectMeta{Name: "s1", Namespace: "sbom-ns"}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	w := httptest.NewRecorder()
	handlers.NewNamespacesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var namespaces []string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &namespaces))
	assert.Contains(t, namespaces, "infra-ns")
	assert.Contains(t, namespaces, "rbac-ns")
	assert.Contains(t, namespaces, "sbom-ns")
}

func TestNamespacesHandler(t *testing.T) {
	fc := &fakeClient{
		vulns: []v1alpha1.VulnerabilityReport{
			{ObjectMeta: metav1.ObjectMeta{Namespace: "default"}},
			{ObjectMeta: metav1.ObjectMeta{Namespace: "production"}},
		},
		audits: []v1alpha1.ConfigAuditReport{
			{ObjectMeta: metav1.ObjectMeta{Namespace: "staging"}},
			{ObjectMeta: metav1.ObjectMeta{Namespace: "default"}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces", nil)
	w := httptest.NewRecorder()
	handlers.NewNamespacesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp []string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.ElementsMatch(t, []string{"default", "production", "staging"}, resp)
}
