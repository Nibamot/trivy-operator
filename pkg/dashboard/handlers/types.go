package handlers

import v1alpha1 "github.com/aquasecurity/trivy-operator/pkg/apis/aquasecurity/v1alpha1"

// SeverityCounts holds counts per severity level.
type SeverityCounts struct {
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Unknown  int `json:"unknown"`
	Total    int `json:"total"`
}

// ComplianceCounts holds pass/fail counts for compliance reports.
type ComplianceCounts struct {
	Pass  int `json:"pass"`
	Fail  int `json:"fail"`
	Total int `json:"total"`
}

// SummaryResponse is the payload for GET /api/v1/summary.
type SummaryResponse struct {
	Vulnerabilities  SeverityCounts   `json:"vulnerabilities"`
	ConfigAudits     SeverityCounts   `json:"configAudits"`
	ExposedSecrets   SeverityCounts   `json:"exposedSecrets"`
	Compliance       ComplianceCounts `json:"compliance"`
	InfraAssessments SeverityCounts   `json:"infraAssessments"`
	RbacAssessments  SeverityCounts   `json:"rbacAssessments"`
}

// VulnerabilityItem is one row in the vulnerabilities list.
type VulnerabilityItem struct {
	Name            string         `json:"name"`
	Namespace       string         `json:"namespace"`
	Workload        string         `json:"workload"`
	WorkloadKind    string         `json:"workloadKind"`
	Summary         SeverityCounts `json:"summary"`
	ScannedAt       string         `json:"scannedAt"`
	Vulnerabilities []VulnDetail   `json:"vulnerabilities"`
}

// VulnDetail is a single CVE inside a VulnerabilityItem.
type VulnDetail struct {
	VulnerabilityID  string `json:"vulnerabilityID"`
	Resource         string `json:"resource"`
	InstalledVersion string `json:"installedVersion"`
	FixedVersion     string `json:"fixedVersion"`
	Severity         string `json:"severity"`
	Title            string `json:"title"`
}

// VulnerabilitiesResponse is the payload for GET /api/v1/vulnerabilities.
type VulnerabilitiesResponse struct {
	Items []VulnerabilityItem `json:"items"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Limit int                 `json:"limit"`
}

// ConfigAuditItem is one row in the config audits list.
type ConfigAuditItem struct {
	Name         string         `json:"name"`
	Namespace    string         `json:"namespace"`
	Workload     string         `json:"workload"`
	WorkloadKind string         `json:"workloadKind"`
	Summary      SeverityCounts `json:"summary"`
	ScannedAt    string         `json:"scannedAt"`
	Checks       []CheckDetail  `json:"checks"`
}

// CheckDetail is a single failed check inside a ConfigAuditItem.
type CheckDetail struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Remediation string `json:"remediation"`
	Success     bool   `json:"success"`
}

// ConfigAuditsResponse is the payload for GET /api/v1/configaudits.
type ConfigAuditsResponse struct {
	Items []ConfigAuditItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

// ExposedSecretItem is one row in the exposed secrets list.
type ExposedSecretItem struct {
	Name         string         `json:"name"`
	Namespace    string         `json:"namespace"`
	Workload     string         `json:"workload"`
	WorkloadKind string         `json:"workloadKind"`
	Summary      SeverityCounts `json:"summary"`
	ScannedAt    string         `json:"scannedAt"`
	Secrets      []SecretDetail `json:"secrets"`
}

// SecretDetail is a single secret finding inside an ExposedSecretItem.
type SecretDetail struct {
	RuleID   string `json:"ruleID"`
	Category string `json:"category"`
	Severity string `json:"severity"`
	Target   string `json:"target"`
	Match    string `json:"match"`
}

// ExposedSecretsResponse is the payload for GET /api/v1/exposedsecrets.
type ExposedSecretsResponse struct {
	Items []ExposedSecretItem `json:"items"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Limit int                 `json:"limit"`
}

// ComplianceListItem is one row in the compliance list.
type ComplianceListItem struct {
	Name      string           `json:"name"`
	Framework string           `json:"framework"`
	Summary   ComplianceCounts `json:"summary"`
	LastRun   string           `json:"lastRun"`
}

// ComplianceListResponse is the payload for GET /api/v1/compliance.
type ComplianceListResponse struct {
	Items []ComplianceListItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}

// ComplianceControlDetail is one control in the compliance detail response.
type ComplianceControlDetail struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Status      string `json:"status"`
}

// ComplianceDetailResponse is the payload for GET /api/v1/compliance/{name}.
type ComplianceDetailResponse struct {
	Name      string                    `json:"name"`
	Framework string                    `json:"framework"`
	Summary   ComplianceCounts          `json:"summary"`
	LastRun   string                    `json:"lastRun"`
	Controls  []ComplianceControlDetail `json:"controls"`
}

// InfraAssessmentItem is one row in the infra assessments list.
type InfraAssessmentItem struct {
	Name         string         `json:"name"`
	Namespace    string         `json:"namespace"`
	Workload     string         `json:"workload"`
	WorkloadKind string         `json:"workloadKind"`
	ScannedAt    string         `json:"scannedAt"`
	Summary      SeverityCounts `json:"summary"`
	Checks       []CheckDetail  `json:"checks"`
}

// InfraAssessmentsResponse is the payload for GET /api/v1/infraassessments.
type InfraAssessmentsResponse struct {
	Items []InfraAssessmentItem `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
}

// ClusterInfraAssessmentItem is one row in the cluster infra assessments list.
type ClusterInfraAssessmentItem struct {
	Name      string         `json:"name"`
	ScannedAt string         `json:"scannedAt"`
	Summary   SeverityCounts `json:"summary"`
	Checks    []CheckDetail  `json:"checks"`
}

// ClusterInfraAssessmentsResponse is the payload for GET /api/v1/clusterinfraassessments.
type ClusterInfraAssessmentsResponse struct {
	Items []ClusterInfraAssessmentItem `json:"items"`
	Total int                          `json:"total"`
	Page  int                          `json:"page"`
	Limit int                          `json:"limit"`
}

// RbacAssessmentItem is one row in the RBAC assessments list.
type RbacAssessmentItem struct {
	Name         string         `json:"name"`
	Namespace    string         `json:"namespace"`
	Workload     string         `json:"workload"`
	WorkloadKind string         `json:"workloadKind"`
	ScannedAt    string         `json:"scannedAt"`
	Summary      SeverityCounts `json:"summary"`
	Checks       []CheckDetail  `json:"checks"`
}

// RbacAssessmentsResponse is the payload for GET /api/v1/rbacassessments.
type RbacAssessmentsResponse struct {
	Items []RbacAssessmentItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}

// ClusterRbacAssessmentItem is one row in the cluster RBAC assessments list.
type ClusterRbacAssessmentItem struct {
	Name      string         `json:"name"`
	ScannedAt string         `json:"scannedAt"`
	Summary   SeverityCounts `json:"summary"`
	Checks    []CheckDetail  `json:"checks"`
}

// ClusterRbacAssessmentsResponse is the payload for GET /api/v1/clusterrbacassessments.
type ClusterRbacAssessmentsResponse struct {
	Items []ClusterRbacAssessmentItem `json:"items"`
	Total int                         `json:"total"`
	Page  int                         `json:"page"`
	Limit int                         `json:"limit"`
}

// SbomReportItem is one row in the SBOM reports list.
type SbomReportItem struct {
	Name         string               `json:"name"`
	Namespace    string               `json:"namespace"`
	Workload     string               `json:"workload"`
	WorkloadKind string               `json:"workloadKind"`
	ScannedAt    string               `json:"scannedAt"`
	Artifact     v1alpha1.Artifact    `json:"artifact"`
	Summary      v1alpha1.SbomSummary `json:"summary"`
	Bom          v1alpha1.BOM         `json:"bom"`
}

// SbomReportsResponse is the payload for GET /api/v1/sbomreports.
type SbomReportsResponse struct {
	Items []SbomReportItem `json:"items"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
}

// ClusterSbomReportItem is one row in the cluster SBOM reports list.
type ClusterSbomReportItem struct {
	Name      string               `json:"name"`
	ScannedAt string               `json:"scannedAt"`
	Artifact  v1alpha1.Artifact    `json:"artifact"`
	Summary   v1alpha1.SbomSummary `json:"summary"`
	Bom       v1alpha1.BOM         `json:"bom"`
}

// ClusterSbomReportsResponse is the payload for GET /api/v1/clustersbomreports.
type ClusterSbomReportsResponse struct {
	Items []ClusterSbomReportItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
}
