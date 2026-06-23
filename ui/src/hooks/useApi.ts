import { useQuery } from '@tanstack/react-query'
import type {
  SummaryResponse,
  VulnerabilitiesResponse,
  ConfigAuditsResponse,
  ExposedSecretsResponse,
  ComplianceListResponse,
  ComplianceDetailResponse,
} from '../types/api'

async function apiFetch<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error((body as { error?: string }).error ?? `HTTP ${res.status}`)
  }
  return res.json() as Promise<T>
}

function buildQuery(params: Record<string, string | number | undefined>): string {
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
    queryFn: () => apiFetch(`/api/v1/vulnerabilities${buildQuery(params as Record<string, string | number | undefined>)}`),
  })
}

export function useConfigAudits(params: ListParams) {
  return useQuery<ConfigAuditsResponse>({
    queryKey: ['configaudits', params],
    queryFn: () => apiFetch(`/api/v1/configaudits${buildQuery(params as Record<string, string | number | undefined>)}`),
  })
}

export function useExposedSecrets(params: ListParams) {
  return useQuery<ExposedSecretsResponse>({
    queryKey: ['exposedsecrets', params],
    queryFn: () => apiFetch(`/api/v1/exposedsecrets${buildQuery(params as Record<string, string | number | undefined>)}`),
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
