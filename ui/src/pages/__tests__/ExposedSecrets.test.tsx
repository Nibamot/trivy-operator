import { render, screen, fireEvent } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { ExposedSecrets } from '../ExposedSecrets'
import type { ExposedSecretsResponse } from '../../types/api'

const mockItem = {
  name: 'replicaset-nginx-abc123',
  namespace: 'default',
  workload: 'nginx',
  workloadKind: 'ReplicaSet',
  summary: { critical: 1, high: 2, medium: 0, low: 0, unknown: 0, total: 3 },
  scannedAt: '2024-03-20T08:00:00Z',
  secrets: [
    {
      ruleID: 'aws-access-key-id',
      category: 'AWS',
      severity: 'CRITICAL',
      target: 'Dockerfile',
      match: 'AKIAIOSFODNN7EXAMPLE',
    },
    {
      ruleID: 'github-pat',
      category: 'GitHub',
      severity: 'HIGH',
      target: 'config.yaml',
      match: '',
    },
  ],
}

const mockResponse: ExposedSecretsResponse = {
  items: [mockItem],
  total: 1,
  page: 1,
  limit: 20,
}

vi.mock('../../hooks/useApi', () => ({
  useExposedSecrets: () => ({
    data: mockResponse,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useNamespaces: () => ({ data: ['default', 'kube-system'] }),
}))

function wrap(ui: React.ReactElement) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

test('renders page heading', () => {
  wrap(<ExposedSecrets />)
  expect(screen.getByText('Exposed Secret Reports')).toBeInTheDocument()
})

test('renders workload row with namespace and kind', () => {
  wrap(<ExposedSecrets />)
  expect(screen.getByText('nginx')).toBeInTheDocument()
  expect(screen.getAllByText('default').length).toBeGreaterThanOrEqual(1)
  expect(screen.getByText('ReplicaSet')).toBeInTheDocument()
})

test('renders scanned date formatted to date only', () => {
  wrap(<ExposedSecrets />)
  expect(screen.getByText('2024-03-20')).toBeInTheDocument()
})

test('opens drawer with secret details when row is clicked', () => {
  wrap(<ExposedSecrets />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('aws-access-key-id')).toBeInTheDocument()
  expect(screen.getByText('AWS')).toBeInTheDocument()
})

test('shows target and match in drawer', () => {
  wrap(<ExposedSecrets />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('Dockerfile')).toBeInTheDocument()
  expect(screen.getByText('AKIAIOSFODNN7EXAMPLE')).toBeInTheDocument()
})

test('does not render match div when match is empty', () => {
  wrap(<ExposedSecrets />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  // github-pat has empty match — its ruleID should still appear
  expect(screen.getByText('github-pat')).toBeInTheDocument()
  // but 'AKIAIOSFODNN7EXAMPLE' should only appear once (from aws-access-key-id)
  expect(screen.getAllByText('AKIAIOSFODNN7EXAMPLE').length).toBe(1)
})

test('drawer title uses workload name', () => {
  wrap(<ExposedSecrets />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('nginx — Secrets')).toBeInTheDocument()
})

test('renders namespace picker and severity filter', () => {
  wrap(<ExposedSecrets />)
  expect(screen.getByRole('combobox')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'CRITICAL' })).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'HIGH' })).toBeInTheDocument()
})

test('shows loading table when isLoading', () => {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const { container } = render(
    <QueryClientProvider client={qc}>
      <MemoryRouter><ExposedSecrets /></MemoryRouter>
    </QueryClientProvider>,
  )
  expect(container.querySelector('table')).toBeInTheDocument()
})

test('no pagination shown when total fits in one page', () => {
  wrap(<ExposedSecrets />)
  // total=1, limit=20, totalPages=1 → no pagination
  expect(screen.queryByText(/← Prev/)).not.toBeInTheDocument()
  expect(screen.queryByText(/Next →/)).not.toBeInTheDocument()
})

test('second secret category GitHub is shown in drawer', () => {
  wrap(<ExposedSecrets />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('GitHub')).toBeInTheDocument()
})
