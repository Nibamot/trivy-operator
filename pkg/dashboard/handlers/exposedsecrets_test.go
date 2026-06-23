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

func TestExposedSecretsHandler(t *testing.T) {
	fc := &fakeClient{
		secrets: []v1alpha1.ExposedSecretReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "deploy-api",
					Namespace: "production",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind: "Deployment",
						trivyoperator.LabelResourceName: "api",
					},
				},
				Report: v1alpha1.ExposedSecretReportData{
					Summary: v1alpha1.ExposedSecretSummary{CriticalCount: 1},
					Secrets: []v1alpha1.ExposedSecret{
						{
							RuleID:   "aws-access-key-id",
							Category: "AWS",
							Severity: v1alpha1.SeverityCritical,
							Target:   "/app/config.yaml",
							Match:    "AKIA****",
						},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exposedsecrets", nil)
	w := httptest.NewRecorder()
	handlers.NewExposedSecretsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ExposedSecretsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "Deployment", resp.Items[0].WorkloadKind)
	assert.Equal(t, 1, resp.Items[0].Summary.Critical)
	require.Len(t, resp.Items[0].Secrets, 1)
	assert.Equal(t, "aws-access-key-id", resp.Items[0].Secrets[0].RuleID)
}
