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
	ListInfraAssessmentReports(ctx context.Context, namespace string) ([]v1alpha1.InfraAssessmentReport, error)
	ListClusterInfraAssessmentReports(ctx context.Context) ([]v1alpha1.ClusterInfraAssessmentReport, error)
	ListRbacAssessmentReports(ctx context.Context, namespace string) ([]v1alpha1.RbacAssessmentReport, error)
	ListClusterRbacAssessmentReports(ctx context.Context) ([]v1alpha1.ClusterRbacAssessmentReport, error)
	ListSbomReports(ctx context.Context, namespace string) ([]v1alpha1.SbomReport, error)
	ListClusterSbomReports(ctx context.Context) ([]v1alpha1.ClusterSbomReport, error)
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

func (k *k8sClient) ListInfraAssessmentReports(ctx context.Context, namespace string) ([]v1alpha1.InfraAssessmentReport, error) {
	list := &v1alpha1.InfraAssessmentReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListClusterInfraAssessmentReports(ctx context.Context) ([]v1alpha1.ClusterInfraAssessmentReport, error) {
	list := &v1alpha1.ClusterInfraAssessmentReportList{}
	if err := k.c.List(ctx, list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListRbacAssessmentReports(ctx context.Context, namespace string) ([]v1alpha1.RbacAssessmentReport, error) {
	list := &v1alpha1.RbacAssessmentReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListClusterRbacAssessmentReports(ctx context.Context) ([]v1alpha1.ClusterRbacAssessmentReport, error) {
	list := &v1alpha1.ClusterRbacAssessmentReportList{}
	if err := k.c.List(ctx, list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListSbomReports(ctx context.Context, namespace string) ([]v1alpha1.SbomReport, error) {
	list := &v1alpha1.SbomReportList{}
	opts := listOpts(namespace)
	if err := k.c.List(ctx, list, opts...); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *k8sClient) ListClusterSbomReports(ctx context.Context) ([]v1alpha1.ClusterSbomReport, error) {
	list := &v1alpha1.ClusterSbomReportList{}
	if err := k.c.List(ctx, list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func listOpts(namespace string) []ctrlclient.ListOption {
	if namespace == "" {
		return nil
	}
	return []ctrlclient.ListOption{ctrlclient.InNamespace(namespace)}
}
