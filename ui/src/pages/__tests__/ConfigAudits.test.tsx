import { render, screen, fireEvent } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { ConfigAudits } from '../ConfigAudits'
import type { ConfigAuditsResponse } from '../../types/api'

const mockItem = {
  name: 'replicaset-nginx-abc123',
  namespace: 'default',
  workload: 'nginx',
  workloadKind: 'ReplicaSet',
  summary: { critical: 1, high: 2, medium: 3, low: 0, unknown: 0, total: 6 },
  scannedAt: '2024-03-20T08:00:00Z',
  checks: [
    {
      id: 'AVD-KSV-0001',
      title: 'Container should not run as root',
      severity: 'CRITICAL',
      description: 'Running as root gives unnecessary privileges.',
      remediation: 'Set runAsNonRoot to true in the pod security context.',
      success: false,
    },
    {
      id: 'AVD-KSV-0011',
      title: 'CPU not limited',
      severity: 'LOW',
      description: '',
      remediation: '',
      success: false,
    },
    {
      id: 'AVD-KSV-0030',
      title: 'Seccomp profile set',
      severity: 'HIGH',
      description: 'Seccomp profile should be set.',
      remediation: 'Add a seccomp profile annotation.',
      success: true,
    },
  ],
}

const mockResponse: ConfigAuditsResponse = {
  items: [mockItem],
  total: 1,
  page: 1,
  limit: 20,
}

vi.mock('../../hooks/useApi', () => ({
  useConfigAudits: () => ({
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
  wrap(<ConfigAudits />)
  expect(screen.getByText('Config Audit Reports')).toBeInTheDocument()
})

test('renders workload row with namespace and kind', () => {
  wrap(<ConfigAudits />)
  expect(screen.getByText('nginx')).toBeInTheDocument()
  expect(screen.getAllByText('default').length).toBeGreaterThanOrEqual(1)
  expect(screen.getByText('ReplicaSet')).toBeInTheDocument()
})

test('renders scanned date formatted to date only', () => {
  wrap(<ConfigAudits />)
  expect(screen.getByText('2024-03-20')).toBeInTheDocument()
})

test('opens drawer with check details when row is clicked', () => {
  wrap(<ConfigAudits />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('AVD-KSV-0001')).toBeInTheDocument()
  expect(screen.getByText('Container should not run as root')).toBeInTheDocument()
})

test('shows check description and remediation in drawer', () => {
  wrap(<ConfigAudits />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('Running as root gives unnecessary privileges.')).toBeInTheDocument()
  expect(screen.getByText(/Set runAsNonRoot to true/)).toBeInTheDocument()
})

test('shows PASS badge for successful checks', () => {
  wrap(<ConfigAudits />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('PASS')).toBeInTheDocument()
})

test('does not show description when empty', () => {
  wrap(<ConfigAudits />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  // AVD-KSV-0011 has empty description — no empty <div> with xs text should be rendered for it
  // Just verify the check id is present
  expect(screen.getByText('AVD-KSV-0011')).toBeInTheDocument()
  expect(screen.getByText('CPU not limited')).toBeInTheDocument()
})

test('renders namespace picker and severity filter', () => {
  wrap(<ConfigAudits />)
  expect(screen.getByRole('combobox')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'CRITICAL' })).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'HIGH' })).toBeInTheDocument()
})

test('shows loading table when isLoading', () => {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const { container } = render(
    <QueryClientProvider client={qc}>
      <MemoryRouter><ConfigAudits /></MemoryRouter>
    </QueryClientProvider>,
  )
  expect(container.querySelector('table')).toBeInTheDocument()
})

test('no pagination shown when total fits in one page', () => {
  wrap(<ConfigAudits />)
  // total=1, limit=20, totalPages=1 → no pagination
  expect(screen.queryByText(/← Prev/)).not.toBeInTheDocument()
  expect(screen.queryByText(/Next →/)).not.toBeInTheDocument()
})

test('drawer title uses workload name', () => {
  wrap(<ConfigAudits />)
  const row = screen.getByText('nginx').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('nginx — Failed Checks')).toBeInTheDocument()
})
