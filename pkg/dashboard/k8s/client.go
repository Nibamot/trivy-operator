package k8s

import (
	"context"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"
)

// Client is the interface dashboard handlers use to read CRDs from the cluster.
type Client interface {
	ListVulnerabilityReports(ctx context.Context, namespace string) ([]v1alpha1.VulnerabilityReport, error)
	ListConfigAuditReports(ctx context.Context, namespace string) ([]v1alpha1.ConfigAuditReport, error)
	ListExposedSecretReports(ctx context.Context, namespace string) ([]v1alpha1.ExposedSecretReport, error)
	ListClusterComplianceReports(ctx context.Context) ([]v1alpha1.ClusterComplianceReport, error)
	GetClusterComplianceReport(ctx context.Context, name string) (*v1alpha1.ClusterComplianceReport, error)
}

type k8sClient struct {
	c ctrlclient.Client
}

// NewClient wraps a controller-runtime client as a dashboard Client.
func NewClient(c ctrlclient.Client) Client {
	return &k8sClient{c: c}
}

func (k *k8sClient) ListVulnerabilityReports(ctx context.Context, namespace string) ([]v1alpha1.VulnerabilityReport, error) {
	list := &v1alpha1.VulnerabilityReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListConfigAuditReports(ctx context.Context, namespace string) ([]v1alpha1.ConfigAuditReport, error) {
	list := &v1alpha1.ConfigAuditReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListExposedSecretReports(ctx context.Context, namespace string) ([]v1alpha1.ExposedSecretReport, error) {
	list := &v1alpha1.ExposedSecretReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListClusterComplianceReports(ctx context.Context) ([]v1alpha1.ClusterComplianceReport, error) {
	list := &v1alpha1.ClusterComplianceReportList{}
	if err := k.c.List(ctx, list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) GetClusterComplianceReport(ctx context.Context, name string) (*v1alpha1.ClusterComplianceReport, error) {
	report := &v1alpha1.ClusterComplianceReport{}
	if err := k.c.Get(ctx, ctrlclient.ObjectKey{Name: name}, report); err != nil {
		return nil, err
	}
	return report, nil
}

func listOpts(namespace string) []ctrlclient.ListOption {
	if namespace == "" {
		return nil
	}
	return []ctrlclient.ListOption{ctrlclient.InNamespace(namespace)}
}
