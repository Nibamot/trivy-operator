package handlers_test

import (
	"encoding/json"
	"fmt"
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

func TestVulnerabilitiesHandler_List(t *testing.T) {
	fc := &fakeClient{
		vulns: []v1alpha1.VulnerabilityReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "replicaset-myapp-abc-myapp",
					Namespace: "production",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind:      "ReplicaSet",
						trivyoperator.LabelResourceName:      "myapp",
						trivyoperator.LabelResourceNamespace: "production",
					},
				},
				Report: v1alpha1.VulnerabilityReportData{
					Summary: v1alpha1.VulnerabilitySummary{CriticalCount: 1},
					Vulnerabilities: []v1alpha1.Vulnerability{
						{
							VulnerabilityID:  "CVE-2023-1234",
							Resource:         "openssl",
							InstalledVersion: "1.1.1t",
							FixedVersion:     "1.1.1u",
							Severity:         v1alpha1.SeverityCritical,
							Title:            "OpenSSL overflow",
						},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vulnerabilities", nil)
	w := httptest.NewRecorder()
	handlers.NewVulnerabilitiesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.VulnerabilitiesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "ReplicaSet", resp.Items[0].WorkloadKind)
	assert.Equal(t, "myapp", resp.Items[0].Workload)
	assert.Equal(t, 1, resp.Items[0].Summary.Critical)
	assert.Equal(t, "CVE-2023-1234", resp.Items[0].Vulnerabilities[0].VulnerabilityID)
}

func TestVulnerabilitiesHandler_SeverityFilter(t *testing.T) {
	fc := &fakeClient{
		vulns: []v1alpha1.VulnerabilityReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "r1", Namespace: "default"},
				Report: v1alpha1.VulnerabilityReportData{
					Summary: v1alpha1.VulnerabilitySummary{CriticalCount: 1},
					Vulnerabilities: []v1alpha1.Vulnerability{
						{VulnerabilityID: "CVE-A", Severity: v1alpha1.SeverityCritical},
						{VulnerabilityID: "CVE-B", Severity: v1alpha1.SeverityLow},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vulnerabilities?severity=CRITICAL", nil)
	w := httptest.NewRecorder()
	handlers.NewVulnerabilitiesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.VulnerabilitiesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Len(t, resp.Items[0].Vulnerabilities, 1)
	assert.Equal(t, "CVE-A", resp.Items[0].Vulnerabilities[0].VulnerabilityID)
}

func TestVulnerabilitiesHandler_Pagination(t *testing.T) {
	vulns := make([]v1alpha1.VulnerabilityReport, 5)
	for i := range vulns {
		vulns[i] = v1alpha1.VulnerabilityReport{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("r%d", i), Namespace: "default"},
		}
	}
	fc := &fakeClient{vulns: vulns}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vulnerabilities?page=2&limit=2", nil)
	w := httptest.NewRecorder()
	handlers.NewVulnerabilitiesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.VulnerabilitiesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 5, resp.Total)
	assert.Equal(t, 2, resp.Page)
	assert.Equal(t, 2, resp.Limit)
	assert.Len(t, resp.Items, 2)
}

func TestVulnerabilitiesHandler_LimitZeroReturnsAll(t *testing.T) {
	// 25 items exceeds the default page size of 20
	vulns := make([]v1alpha1.VulnerabilityReport, 25)
	for i := range vulns {
		vulns[i] = v1alpha1.VulnerabilityReport{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("r%d", i), Namespace: "default"},
		}
	}
	fc := &fakeClient{vulns: vulns}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vulnerabilities?limit=0", nil)
	w := httptest.NewRecorder()
	handlers.NewVulnerabilitiesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.VulnerabilitiesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 25, resp.Total)
	assert.Len(t, resp.Items, 25)
	assert.Equal(t, 0, resp.Limit)
}

func TestVulnerabilitiesHandler_MissingLimitDefaultsTwenty(t *testing.T) {
	vulns := make([]v1alpha1.VulnerabilityReport, 25)
	for i := range vulns {
		vulns[i] = v1alpha1.VulnerabilityReport{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("r%d", i), Namespace: "default"},
		}
	}
	fc := &fakeClient{vulns: vulns}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vulnerabilities", nil)
	w := httptest.NewRecorder()
	handlers.NewVulnerabilitiesHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.VulnerabilitiesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 25, resp.Total)
	assert.Len(t, resp.Items, 20)
	assert.Equal(t, 20, resp.Limit)
}
