package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
)

// fakeClient is a test double for k8s.Client.
type fakeClient struct {
	vulns               []v1alpha1.VulnerabilityReport
	audits              []v1alpha1.ConfigAuditReport
	secrets             []v1alpha1.ExposedSecretReport
	compliance          []v1alpha1.ClusterComplianceReport
	compDetail          *v1alpha1.ClusterComplianceReport
	infraReports        []v1alpha1.InfraAssessmentReport
	clusterInfraReports []v1alpha1.ClusterInfraAssessmentReport
	rbacReports         []v1alpha1.RbacAssessmentReport
	clusterRbacReports  []v1alpha1.ClusterRbacAssessmentReport
	sbomReports         []v1alpha1.SbomReport
	clusterSbomReports  []v1alpha1.ClusterSbomReport
}

func (f *fakeClient) ListVulnerabilityReports(_ context.Context, _ string) ([]v1alpha1.VulnerabilityReport, error) {
	return f.vulns, nil
}
func (f *fakeClient) ListConfigAuditReports(_ context.Context, _ string) ([]v1alpha1.ConfigAuditReport, error) {
	return f.audits, nil
}
func (f *fakeClient) ListExposedSecretReports(_ context.Context, _ string) ([]v1alpha1.ExposedSecretReport, error) {
	return f.secrets, nil
}
func (f *fakeClient) ListClusterComplianceReports(_ context.Context) ([]v1alpha1.ClusterComplianceReport, error) {
	return f.compliance, nil
}
func (f *fakeClient) GetClusterComplianceReport(_ context.Context, _ string) (*v1alpha1.ClusterComplianceReport, error) {
	return f.compDetail, nil
}
func (f *fakeClient) ListInfraAssessmentReports(_ context.Context, _ string) ([]v1alpha1.InfraAssessmentReport, error) {
	return f.infraReports, nil
}
func (f *fakeClient) ListClusterInfraAssessmentReports(_ context.Context) ([]v1alpha1.ClusterInfraAssessmentReport, error) {
	return f.clusterInfraReports, nil
}
func (f *fakeClient) ListRbacAssessmentReports(_ context.Context, _ string) ([]v1alpha1.RbacAssessmentReport, error) {
	return f.rbacReports, nil
}
func (f *fakeClient) ListClusterRbacAssessmentReports(_ context.Context) ([]v1alpha1.ClusterRbacAssessmentReport, error) {
	return f.clusterRbacReports, nil
}
func (f *fakeClient) ListSbomReports(_ context.Context, _ string) ([]v1alpha1.SbomReport, error) {
	return f.sbomReports, nil
}
func (f *fakeClient) ListClusterSbomReports(_ context.Context) ([]v1alpha1.ClusterSbomReport, error) {
	return f.clusterSbomReports, nil
}

func TestSummaryHandler(t *testing.T) {
	fc := &fakeClient{
		vulns: []v1alpha1.VulnerabilityReport{
			{Report: v1alpha1.VulnerabilityReportData{Summary: v1alpha1.VulnerabilitySummary{CriticalCount: 3, HighCount: 5}}},
		},
		audits: []v1alpha1.ConfigAuditReport{
			{Report: v1alpha1.ConfigAuditReportData{Summary: v1alpha1.ConfigAuditSummary{HighCount: 2}}},
		},
		secrets: []v1alpha1.ExposedSecretReport{
			{Report: v1alpha1.ExposedSecretReportData{Summary: v1alpha1.ExposedSecretSummary{CriticalCount: 1}}},
		},
		compliance: []v1alpha1.ClusterComplianceReport{
			{Status: v1alpha1.ReportStatus{Summary: v1alpha1.ComplianceSummary{PassCount: 10, FailCount: 3}}},
		},
		infraReports: []v1alpha1.InfraAssessmentReport{
			{Report: v1alpha1.InfraAssessmentReportData{Summary: v1alpha1.InfraAssessmentSummary{HighCount: 4, MediumCount: 2}}},
		},
		rbacReports: []v1alpha1.RbacAssessmentReport{
			{Report: v1alpha1.RbacAssessmentReportData{Summary: v1alpha1.RbacAssessmentSummary{CriticalCount: 1, LowCount: 3}}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/summary", nil)
	w := httptest.NewRecorder()
	handlers.NewSummaryHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.SummaryResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Vulnerabilities.Critical)
	assert.Equal(t, 5, resp.Vulnerabilities.High)
	assert.Equal(t, 8, resp.Vulnerabilities.Total)
	assert.Equal(t, 2, resp.ConfigAudits.High)
	assert.Equal(t, 1, resp.ExposedSecrets.Critical)
	assert.Equal(t, 10, resp.Compliance.Pass)
	assert.Equal(t, 3, resp.Compliance.Fail)
	assert.Equal(t, 13, resp.Compliance.Total)
	assert.Equal(t, 4, resp.InfraAssessments.High)
	assert.Equal(t, 2, resp.InfraAssessments.Medium)
	assert.Equal(t, 6, resp.InfraAssessments.Total)
	assert.Equal(t, 1, resp.RbacAssessments.Critical)
	assert.Equal(t, 3, resp.RbacAssessments.Low)
	assert.Equal(t, 4, resp.RbacAssessments.Total)
}

