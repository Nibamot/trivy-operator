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

func TestConfigAuditsHandler(t *testing.T) {
	fc := &fakeClient{
		audits: []v1alpha1.ConfigAuditReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pod-nginx",
					Namespace: "default",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind: "Pod",
						trivyoperator.LabelResourceName: "nginx",
					},
				},
				Report: v1alpha1.ConfigAuditReportData{
					Summary: v1alpha1.ConfigAuditSummary{HighCount: 1},
					Checks: []v1alpha1.Check{
						{
							ID:          "KSV001",
							Title:       "No privilege escalation",
							Severity:    v1alpha1.SeverityHigh,
							Remediation: "Set allowPrivilegeEscalation=false",
							Success:     false,
						},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/configaudits", nil)
	w := httptest.NewRecorder()
	handlers.NewConfigAuditsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ConfigAuditsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "Pod", resp.Items[0].WorkloadKind)
	assert.Equal(t, 1, resp.Items[0].Summary.High)
	require.Len(t, resp.Items[0].Checks, 1)
	assert.Equal(t, "KSV001", resp.Items[0].Checks[0].ID)
}
