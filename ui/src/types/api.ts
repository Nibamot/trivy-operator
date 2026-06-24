export interface SeverityCounts {
  critical: number
  high: number
  medium: number
  low: number
  unknown: number
  total: number
}

export interface ComplianceCounts {
  pass: number
  fail: number
  total: number
}

export interface SummaryResponse {
  vulnerabilities: SeverityCounts
  configAudits: SeverityCounts
  exposedSecrets: SeverityCounts
  compliance: ComplianceCounts
  infraAssessments: SeverityCounts
  rbacAssessments: SeverityCounts
}

export interface VulnDetail {
  vulnerabilityID: string
  resource: string
  installedVersion: string
  fixedVersion: string
  severity: string
  title: string
}

export interface VulnerabilityItem {
  name: string
  namespace: string
  workload: string
  workloadKind: string
  summary: SeverityCounts
  scannedAt: string
  vulnerabilities: VulnDetail[]
}

export interface VulnerabilitiesResponse {
  items: VulnerabilityItem[]
  total: number
  page: number
  limit: number
}

export interface CheckDetail {
  id: string
  title: string
  severity: string
  description: string
  remediation: string
  success: boolean
}

export interface ConfigAuditItem {
  name: string
  namespace: string
  workload: string
  workloadKind: string
  summary: SeverityCounts
  scannedAt: string
  checks: CheckDetail[]
}

export interface ConfigAuditsResponse {
  items: ConfigAuditItem[]
  total: number
  page: number
  limit: number
}

export interface SecretDetail {
  ruleID: string
  category: string
  severity: string
  target: string
  match: string
}

export interface ExposedSecretItem {
  name: string
  namespace: string
  workload: string
  workloadKind: string
  summary: SeverityCounts
  scannedAt: string
  secrets: SecretDetail[]
}

export interface ExposedSecretsResponse {
  items: ExposedSecretItem[]
  total: number
  page: number
  limit: number
}

export interface ComplianceListItem {
  name: string
  framework: string
  summary: ComplianceCounts
  lastRun: string
}

export interface ComplianceListResponse {
  items: ComplianceListItem[]
  total: number
  page: number
  limit: number
}

export interface ComplianceControlDetail {
  id: string
  name: string
  description: string
  severity: string
  status: string
}

export interface ComplianceDetailResponse {
  name: string
  framework: string
  summary: ComplianceCounts
  lastRun: string
  controls: ComplianceControlDetail[]
}

export interface InfraAssessmentItem {
  name: string
  namespace: string
  workload: string
  workloadKind: string
  summary: SeverityCounts
  scannedAt: string
  checks: CheckDetail[]
}

export interface InfraAssessmentsResponse {
  items: InfraAssessmentItem[]
  total: number
  page: number
  limit: number
}

export interface RbacAssessmentItem {
  name: string
  namespace: string
  workload: string
  workloadKind: string
  summary: SeverityCounts
  scannedAt: string
  checks: CheckDetail[]
}

export interface RbacAssessmentsResponse {
  items: RbacAssessmentItem[]
  total: number
  page: number
  limit: number
}

export interface SbomSummary {
  componentsCount: number
  dependenciesCount: number
}

export interface SbomComponent {
  name: string
  version: string
  type: string
  purl?: string
}

export interface SbomReportItem {
  name: string
  namespace: string
  artifact: { repository: string; digest?: string }
  summary: SbomSummary
  bom: { components?: SbomComponent[] }
  scannedAt: string
}

export interface SbomReportsResponse {
  items: SbomReportItem[]
  total: number
  page: number
  limit: number
}
