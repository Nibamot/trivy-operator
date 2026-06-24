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
	trivyoperator "github.com/aquasecurity/trivy-operator/pkg/trivyoperator"
)

func TestRbacAssessmentsHandler(t *testing.T) {
	fc := &fakeClient{
		rbacReports: []v1alpha1.RbacAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "role-developer",
					Namespace: "default",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind: "Role",
						trivyoperator.LabelResourceName: "developer",
					},
				},
				Report: v1alpha1.RbacAssessmentReportData{
					Summary: v1alpha1.RbacAssessmentSummary{MediumCount: 1},
					Checks: []v1alpha1.Check{
						{
							ID:          "KSV050",
							Title:       "Do not allow management of secrets",
							Severity:    v1alpha1.SeverityMedium,
							Remediation: "Remove secret management permissions",
							Success:     false,
						},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rbacassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewRbacAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.RbacAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "role-developer", resp.Items[0].Name)
	assert.Equal(t, "default", resp.Items[0].Namespace)
	assert.Equal(t, "Role", resp.Items[0].WorkloadKind)
	assert.Equal(t, 1, resp.Items[0].Summary.Medium)
	assert.Equal(t, 1, resp.Items[0].Summary.Total)
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "KSV050", resp.Items[0].Checks[0].ID)
}

func TestRbacAssessmentsHandler_SeverityFilter(t *testing.T) {
	fc := &fakeClient{
		rbacReports: []v1alpha1.RbacAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "role-admin", Namespace: "default"},
				Report: v1alpha1.RbacAssessmentReportData{
					Checks: []v1alpha1.Check{
						{ID: "CRIT-1", Severity: v1alpha1.SeverityCritical, Success: false},
						{ID: "MED-1", Severity: v1alpha1.SeverityMedium, Success: false},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rbacassessments?severity=CRITICAL", nil)
	w := httptest.NewRecorder()
	handlers.NewRbacAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.RbacAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "CRIT-1", resp.Items[0].Checks[0].ID)
}

func TestRbacAssessmentsHandler_Empty(t *testing.T) {
	fc := &fakeClient{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/rbacassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewRbacAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.RbacAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Total)
	assert.Empty(t, resp.Items)
}

func TestClusterRbacAssessmentsHandler(t *testing.T) {
	fc := &fakeClient{
		clusterRbacReports: []v1alpha1.ClusterRbacAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "clusterrole-admin"},
				Report: v1alpha1.RbacAssessmentReportData{
					Summary: v1alpha1.RbacAssessmentSummary{HighCount: 3},
					Checks: []v1alpha1.Check{
						{ID: "KSV054", Severity: v1alpha1.SeverityHigh, Success: false},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clusterrbacassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewClusterRbacAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ClusterRbacAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "clusterrole-admin", resp.Items[0].Name)
	assert.Equal(t, 3, resp.Items[0].Summary.High)
	assert.Equal(t, 3, resp.Items[0].Summary.Total)
}
