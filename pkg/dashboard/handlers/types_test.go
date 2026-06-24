package handlers_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/handlers"
)

func TestNewTypesExist(t *testing.T) {
	_ = handlers.InfraAssessmentItem{}
	_ = handlers.InfraAssessmentsResponse{}
	_ = handlers.ClusterInfraAssessmentItem{}
	_ = handlers.ClusterInfraAssessmentsResponse{}
	_ = handlers.RbacAssessmentItem{}
	_ = handlers.RbacAssessmentsResponse{}
	_ = handlers.ClusterRbacAssessmentItem{}
	_ = handlers.ClusterRbacAssessmentsResponse{}
	_ = handlers.SbomReportItem{}
	_ = handlers.SbomReportsResponse{}
	_ = handlers.ClusterSbomReportItem{}
	_ = handlers.ClusterSbomReportsResponse{}
}

func TestSbomItemBomRoundTrip(t *testing.T) {
	item := handlers.SbomReportItem{
		Name:    "test",
		Summary: v1alpha1.SbomSummary{ComponentsCount: 5},
		Bom:     v1alpha1.BOM{BOMFormat: "CycloneDX", SpecVersion: "1.4"},
	}
	b, err := json.Marshal(item)
	require.NoError(t, err)
	var decoded handlers.SbomReportItem
	require.NoError(t, json.Unmarshal(b, &decoded))
	assert.Equal(t, "CycloneDX", decoded.Bom.BOMFormat)
	assert.Equal(t, 5, decoded.Summary.ComponentsCount)
}

func TestSummaryResponseHasInfraAndRbacFields(t *testing.T) {
	resp := handlers.SummaryResponse{
		InfraAssessments: handlers.SeverityCounts{High: 3, Total: 3},
		RbacAssessments:  handlers.SeverityCounts{Medium: 1, Total: 1},
	}
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	var m map[string]interface{}
	require.NoError(t, json.Unmarshal(b, &m))
	assert.Contains(t, m, "infraAssessments")
	assert.Contains(t, m, "rbacAssessments")
}
