package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
)

func TestComplianceListHandler(t *testing.T) {
	fc := &fakeClient{
		compliance: []v1alpha1.ClusterComplianceReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "nsa"},
				Spec: v1alpha1.ReportSpec{
					Compliance: v1alpha1.Compliance{Title: "NSA"},
				},
				Status: v1alpha1.ReportStatus{
					Summary: v1alpha1.ComplianceSummary{PassCount: 40, FailCount: 12},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compliance", nil)
	w := httptest.NewRecorder()
	handlers.NewComplianceListHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ComplianceListResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "nsa", resp.Items[0].Name)
	assert.Equal(t, "NSA", resp.Items[0].Framework)
	assert.Equal(t, 40, resp.Items[0].Summary.Pass)
	assert.Equal(t, 52, resp.Items[0].Summary.Total)
}

func TestComplianceDetailHandler(t *testing.T) {
	passStatus := v1alpha1.ControlStatus("PASS")
	fc := &fakeClient{
		compDetail: &v1alpha1.ClusterComplianceReport{
			ObjectMeta: metav1.ObjectMeta{Name: "nsa"},
			Spec: v1alpha1.ReportSpec{
				Compliance: v1alpha1.Compliance{
					Title: "NSA",
					Controls: []v1alpha1.Control{
						{
							ID:            "1.0",
							Name:          "Non-root containers",
							Description:   "Run as non-root",
							Severity:      v1alpha1.SeverityHigh,
							DefaultStatus: passStatus,
						},
					},
				},
			},
			Status: v1alpha1.ReportStatus{
				Summary: v1alpha1.ComplianceSummary{PassCount: 1},
			},
		},
	}

	r := chi.NewRouter()
	r.Get("/api/v1/compliance/{name}", handlers.NewComplianceDetailHandler(fc))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compliance/nsa", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ComplianceDetailResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "nsa", resp.Name)
	require.Len(t, resp.Controls, 1)
	assert.Equal(t, "1.0", resp.Controls[0].ID)
	assert.Equal(t, "PASS", resp.Controls[0].Status)
}
