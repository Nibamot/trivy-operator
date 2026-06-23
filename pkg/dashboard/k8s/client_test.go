package k8s_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
	"github.com/aquasecurity/trivy-operator/pkg/dashboard/k8s"
)

func buildScheme() *runtime.Scheme {
	s := runtime.NewScheme()
	_ = v1alpha1.AddToScheme(s)
	return s
}

func TestListVulnerabilityReports(t *testing.T) {
	report := v1alpha1.VulnerabilityReport{
		ObjectMeta: metav1.ObjectMeta{Name: "report-1", Namespace: "default"},
		Report: v1alpha1.VulnerabilityReportData{
			Summary: v1alpha1.VulnerabilitySummary{CriticalCount: 2},
		},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&report).Build()
	client := k8s.NewClient(fc)

	reports, err := client.ListVulnerabilityReports(context.Background(), "")
	require.NoError(t, err)
	assert.Len(t, reports, 1)
	assert.Equal(t, 2, reports[0].Report.Summary.CriticalCount)
}

func TestListVulnerabilityReports_NamespaceFilter(t *testing.T) {
	r1 := v1alpha1.VulnerabilityReport{
		ObjectMeta: metav1.ObjectMeta{Name: "r1", Namespace: "default"},
	}
	r2 := v1alpha1.VulnerabilityReport{
		ObjectMeta: metav1.ObjectMeta{Name: "r2", Namespace: "production"},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&r1, &r2).Build()
	client := k8s.NewClient(fc)

	reports, err := client.ListVulnerabilityReports(context.Background(), "production")
	require.NoError(t, err)
	assert.Len(t, reports, 1)
	assert.Equal(t, "r2", reports[0].Name)
}

func TestListConfigAuditReports(t *testing.T) {
	report := v1alpha1.ConfigAuditReport{
		ObjectMeta: metav1.ObjectMeta{Name: "audit-1", Namespace: "default"},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&report).Build()
	client := k8s.NewClient(fc)

	reports, err := client.ListConfigAuditReports(context.Background(), "")
	require.NoError(t, err)
	assert.Len(t, reports, 1)
}

func TestListExposedSecretReports(t *testing.T) {
	report := v1alpha1.ExposedSecretReport{
		ObjectMeta: metav1.ObjectMeta{Name: "secret-1", Namespace: "default"},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&report).Build()
	client := k8s.NewClient(fc)

	reports, err := client.ListExposedSecretReports(context.Background(), "")
	require.NoError(t, err)
	assert.Len(t, reports, 1)
}

func TestListClusterComplianceReports(t *testing.T) {
	report := v1alpha1.ClusterComplianceReport{
		ObjectMeta: metav1.ObjectMeta{Name: "nsa"},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&report).Build()
	client := k8s.NewClient(fc)

	reports, err := client.ListClusterComplianceReports(context.Background())
	require.NoError(t, err)
	assert.Len(t, reports, 1)
}

func TestGetClusterComplianceReport(t *testing.T) {
	report := v1alpha1.ClusterComplianceReport{
		ObjectMeta: metav1.ObjectMeta{Name: "nsa"},
		Spec: v1alpha1.ReportSpec{
			Compliance: v1alpha1.Compliance{Title: "NSA"},
		},
	}
	fc := fake.NewClientBuilder().WithScheme(buildScheme()).WithObjects(&report).Build()
	client := k8s.NewClient(fc)

	got, err := client.GetClusterComplianceReport(context.Background(), "nsa")
	require.NoError(t, err)
	assert.Equal(t, "NSA", got.Spec.Compliance.Title)
}
