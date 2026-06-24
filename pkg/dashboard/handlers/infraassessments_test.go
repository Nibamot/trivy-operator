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

func TestInfraAssessmentsHandler(t *testing.T) {
	fc := &fakeClient{
		infraReports: []v1alpha1.InfraAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "node-kubelet",
					Namespace: "kube-system",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind: "Node",
						trivyoperator.LabelResourceName: "worker-1",
					},
				},
				Report: v1alpha1.InfraAssessmentReportData{
					Summary: v1alpha1.InfraAssessmentSummary{HighCount: 2},
					Checks: []v1alpha1.Check{
						{
							ID:          "AVD-KCV-0001",
							Title:       "Ensure kubelet anonymous auth is disabled",
							Severity:    v1alpha1.SeverityHigh,
							Remediation: "Set --anonymous-auth=false",
							Success:     false,
						},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/infraassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewInfraAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.InfraAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "node-kubelet", resp.Items[0].Name)
	assert.Equal(t, "kube-system", resp.Items[0].Namespace)
	assert.Equal(t, "Node", resp.Items[0].WorkloadKind)
	assert.Equal(t, "worker-1", resp.Items[0].Workload)
	assert.Equal(t, 2, resp.Items[0].Summary.High)
	assert.Equal(t, 2, resp.Items[0].Summary.Total)
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "AVD-KCV-0001", resp.Items[0].Checks[0].ID)
	assert.Equal(t, "HIGH", resp.Items[0].Checks[0].Severity)
}

func TestInfraAssessmentsHandler_SeverityFilter(t *testing.T) {
	fc := &fakeClient{
		infraReports: []v1alpha1.InfraAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "node-kubelet", Namespace: "default"},
				Report: v1alpha1.InfraAssessmentReportData{
					Checks: []v1alpha1.Check{
						{ID: "HIGH-1", Severity: v1alpha1.SeverityHigh, Success: false},
						{ID: "LOW-1", Severity: v1alpha1.SeverityLow, Success: false},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/infraassessments?severity=HIGH", nil)
	w := httptest.NewRecorder()
	handlers.NewInfraAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.InfraAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "HIGH-1", resp.Items[0].Checks[0].ID)
}

func TestInfraAssessmentsHandler_Empty(t *testing.T) {
	fc := &fakeClient{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/infraassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewInfraAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.InfraAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Total)
	assert.Empty(t, resp.Items)
}

func TestClusterInfraAssessmentsHandler(t *testing.T) {
	fc := &fakeClient{
		clusterInfraReports: []v1alpha1.ClusterInfraAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "node-master"},
				Report: v1alpha1.InfraAssessmentReportData{
					Summary: v1alpha1.InfraAssessmentSummary{CriticalCount: 1, HighCount: 2},
					Checks: []v1alpha1.Check{
						{ID: "AVD-KCV-0030", Severity: v1alpha1.SeverityCritical, Success: false},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clusterinfraassessments", nil)
	w := httptest.NewRecorder()
	handlers.NewClusterInfraAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ClusterInfraAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "node-master", resp.Items[0].Name)
	assert.Equal(t, 1, resp.Items[0].Summary.Critical)
	assert.Equal(t, 2, resp.Items[0].Summary.High)
	assert.Equal(t, 3, resp.Items[0].Summary.Total)
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "AVD-KCV-0030", resp.Items[0].Checks[0].ID)
}

func TestClusterInfraAssessmentsHandler_SeverityFilter(t *testing.T) {
	fc := &fakeClient{
		clusterInfraReports: []v1alpha1.ClusterInfraAssessmentReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "node-master"},
				Report: v1alpha1.InfraAssessmentReportData{
					Checks: []v1alpha1.Check{
						{ID: "CRIT-1", Severity: v1alpha1.SeverityCritical, Success: false},
						{ID: "MED-1", Severity: v1alpha1.SeverityMedium, Success: false},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clusterinfraassessments?severity=CRITICAL", nil)
	w := httptest.NewRecorder()
	handlers.NewClusterInfraAssessmentsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ClusterInfraAssessmentsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "CRIT-1", resp.Items[0].Checks[0].ID)
}
