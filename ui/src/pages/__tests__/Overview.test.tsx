import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { Overview } from '../Overview'

// Stub the hook
vi.mock('../../hooks/useApi', () => ({
  useSummary: () => ({
    data: {
      vulnerabilities: { critical: 3, high: 5, medium: 2, low: 1, unknown: 0, total: 11 },
      configAudits:    { critical: 0, high: 2, medium: 4, low: 1, unknown: 0, total: 7 },
      exposedSecrets:  { critical: 1, high: 0, medium: 0, low: 0, unknown: 0, total: 1 },
      compliance:      { pass: 40, fail: 12, total: 52 },
    },
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
}))

function wrap(ui: React.ReactElement) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

test('renders summary cards', () => {
  wrap(<Overview />)
  expect(screen.getAllByText('Vulnerabilities').length).toBeGreaterThan(0)
  expect(screen.getByText('11')).toBeInTheDocument() // total vulns
  expect(screen.getAllByText('Config Audits').length).toBeGreaterThan(0)
  expect(screen.getAllByText('Exposed Secrets').length).toBeGreaterThan(0)
  expect(screen.getByText('Compliance')).toBeInTheDocument()
})
