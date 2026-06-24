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

func TestSbomReportsHandler(t *testing.T) {
	now := metav1.Now()
	fc := &fakeClient{
		sbomReports: []v1alpha1.SbomReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "replicaset-myapp-abc",
					Namespace: "default",
					Labels: map[string]string{
						trivyoperator.LabelResourceKind: "ReplicaSet",
						trivyoperator.LabelResourceName: "myapp",
					},
				},
				Report: v1alpha1.SbomReportData{
					UpdateTimestamp: now,
					Artifact:        v1alpha1.Artifact{Repository: "myapp", Tag: "1.0.0"},
					Summary:         v1alpha1.SbomSummary{ComponentsCount: 10, DependenciesCount: 5},
					Bom: v1alpha1.BOM{
						BOMFormat:   "CycloneDX",
						SpecVersion: "1.4",
						Components:  []*v1alpha1.Component{{Name: "openssl", Version: "1.1.1"}},
					},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sbomreports", nil)
	w := httptest.NewRecorder()
	handlers.NewSbomReportsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.SbomReportsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "replicaset-myapp-abc", resp.Items[0].Name)
	assert.Equal(t, "default", resp.Items[0].Namespace)
	assert.Equal(t, "ReplicaSet", resp.Items[0].WorkloadKind)
	assert.Equal(t, "myapp", resp.Items[0].Artifact.Repository)
	assert.Equal(t, "1.0.0", resp.Items[0].Artifact.Tag)
	assert.Equal(t, 10, resp.Items[0].Summary.ComponentsCount)
	assert.Equal(t, 5, resp.Items[0].Summary.DependenciesCount)
	assert.Equal(t, "CycloneDX", resp.Items[0].Bom.BOMFormat)
	require.Len(t, resp.Items[0].Bom.Components, 1)
	assert.Equal(t, "openssl", resp.Items[0].Bom.Components[0].Name)
}

func TestSbomReportsHandler_Empty(t *testing.T) {
	fc := &fakeClient{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sbomreports", nil)
	w := httptest.NewRecorder()
	handlers.NewSbomReportsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.SbomReportsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Total)
	assert.Empty(t, resp.Items)
}

func TestSbomReportsHandler_Pagination(t *testing.T) {
	sboms := make([]v1alpha1.SbomReport, 25)
	for i := range sboms {
		sboms[i] = v1alpha1.SbomReport{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("sbom-%d", i), Namespace: "default"},
		}
	}
	fc := &fakeClient{sbomReports: sboms}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sbomreports?page=2&limit=10", nil)
	w := httptest.NewRecorder()
	handlers.NewSbomReportsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.SbomReportsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 25, resp.Total)
	assert.Len(t, resp.Items, 10)
	assert.Equal(t, 2, resp.Page)
}

func TestClusterSbomReportsHandler(t *testing.T) {
	now := metav1.Now()
	fc := &fakeClient{
		clusterSbomReports: []v1alpha1.ClusterSbomReport{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "node-image-scan"},
				Report: v1alpha1.SbomReportData{
					UpdateTimestamp: now,
					Artifact:        v1alpha1.Artifact{Repository: "node-image", Tag: "latest"},
					Summary:         v1alpha1.SbomSummary{ComponentsCount: 50, DependenciesCount: 30},
					Bom:             v1alpha1.BOM{BOMFormat: "CycloneDX", SpecVersion: "1.4"},
				},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clustersbomreports", nil)
	w := httptest.NewRecorder()
	handlers.NewClusterSbomReportsHandler(fc)(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp handlers.ClusterSbomReportsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "node-image-scan", resp.Items[0].Name)
	assert.Equal(t, "node-image", resp.Items[0].Artifact.Repository)
	assert.Equal(t, 50, resp.Items[0].Summary.ComponentsCount)
	assert.Equal(t, "CycloneDX", resp.Items[0].Bom.BOMFormat)
}
