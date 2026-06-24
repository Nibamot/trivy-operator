import { useQuery } from '@tanstack/react-query'
import type {
  SummaryResponse,
  VulnerabilitiesResponse,
  ConfigAuditsResponse,
  ExposedSecretsResponse,
  ComplianceListResponse,
  ComplianceDetailResponse,
  InfraAssessmentsResponse,
  RbacAssessmentsResponse,
  SbomReportsResponse,
} from '../types/api'

export async function apiFetch<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) {
    const data = await res.json().catch(() => ({ error: `HTTP ${res.status}` }))
    throw new Error((data as { error?: string }).error ?? `HTTP ${res.status}`)
  }
  return res.json() as Promise<T>
}

export function buildQuery(params: Partial<ListParams>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') q.set(k, String(v))
  }
  const s = q.toString()
  return s ? `?${s}` : ''
}

export function useSummary() {
  return useQuery<SummaryResponse>({
    queryKey: ['summary'],
    queryFn: () => apiFetch('/api/v1/summary'),
  })
}

export function useNamespaces() {
  return useQuery<string[]>({
    queryKey: ['namespaces'],
    queryFn: () => apiFetch('/api/v1/namespaces'),
  })
}

export interface ListParams {
  namespace?: string
  severity?: string
  page?: number
  limit?: number
}

export function useVulnerabilities(params: ListParams) {
  return useQuery<VulnerabilitiesResponse>({
    queryKey: ['vulnerabilities', params],
    queryFn: () => apiFetch(`/api/v1/vulnerabilities${buildQuery(params)}`),
  })
}

export function useConfigAudits(params: ListParams) {
  return useQuery<ConfigAuditsResponse>({
    queryKey: ['configaudits', params],
    queryFn: () => apiFetch(`/api/v1/configaudits${buildQuery(params)}`),
  })
}

export function useExposedSecrets(params: ListParams) {
  return useQuery<ExposedSecretsResponse>({
    queryKey: ['exposedsecrets', params],
    queryFn: () => apiFetch(`/api/v1/exposedsecrets${buildQuery(params)}`),
  })
}

export function useComplianceList(params: Pick<ListParams, 'page' | 'limit'>) {
  return useQuery<ComplianceListResponse>({
    queryKey: ['compliance', params],
    queryFn: () => apiFetch(`/api/v1/compliance${buildQuery(params)}`),
  })
}

export function useComplianceDetail(name: string) {
  return useQuery<ComplianceDetailResponse>({
    queryKey: ['compliance', name],
    queryFn: () => apiFetch(`/api/v1/compliance/${encodeURIComponent(name)}`),
    enabled: name !== '',
  })
}

export function useInfraAssessments(params: ListParams) {
  return useQuery<InfraAssessmentsResponse>({
    queryKey: ['infraassessments', params],
    queryFn: () => apiFetch(`/api/v1/infraassessments${buildQuery(params)}`),
  })
}

export function useRbacAssessments(params: ListParams) {
  return useQuery<RbacAssessmentsResponse>({
    queryKey: ['rbacassessments', params],
    queryFn: () => apiFetch(`/api/v1/rbacassessments${buildQuery(params)}`),
  })
}

export function useSbomReports(params: ListParams) {
  return useQuery<SbomReportsResponse>({
    queryKey: ['sbomreports', params],
    queryFn: () => apiFetch(`/api/v1/sbomreports${buildQuery(params)}`),
  })
}
