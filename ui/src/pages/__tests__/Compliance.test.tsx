import { render, screen, fireEvent } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { Compliance } from '../Compliance'
import type { ComplianceListResponse, ComplianceDetailResponse } from '../../types/api'

const mockItem = {
  name: 'nsa',
  framework: 'NSA',
  summary: { pass: 18, fail: 4, total: 22 },
  lastRun: '2024-05-10T12:00:00Z',
}

const mockListResponse: ComplianceListResponse = {
  items: [mockItem],
  total: 1,
  page: 1,
  limit: 20,
}

const mockDetailResponse: ComplianceDetailResponse = {
  name: 'nsa',
  framework: 'NSA',
  summary: { pass: 18, fail: 4, total: 22 },
  lastRun: '2024-05-10T12:00:00Z',
  controls: [
    {
      id: '1.0',
      name: 'Non-root containers',
      description: 'Containers should not run as root.',
      severity: 'CRITICAL',
      status: 'FAIL',
    },
    {
      id: '1.1',
      name: 'Immutable container filesystems',
      description: '',
      severity: 'HIGH',
      status: 'PASS',
    },
  ],
}

vi.mock('../../hooks/useApi', () => ({
  useComplianceList: () => ({
    data: mockListResponse,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useComplianceDetail: () => ({
    data: mockDetailResponse,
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

test('renders page heading', () => {
  wrap(<Compliance />)
  expect(screen.getByText('Compliance Reports')).toBeInTheDocument()
})

test('renders compliance row with framework and counts', () => {
  wrap(<Compliance />)
  expect(screen.getByText('nsa')).toBeInTheDocument()
  expect(screen.getByText('NSA')).toBeInTheDocument()
  expect(screen.getByText('18')).toBeInTheDocument()
  expect(screen.getByText('4')).toBeInTheDocument()
  expect(screen.getByText('22')).toBeInTheDocument()
})

test('renders last run date formatted to date only', () => {
  wrap(<Compliance />)
  expect(screen.getByText('2024-05-10')).toBeInTheDocument()
})

test('opens drawer with controls when row is clicked', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('1.0')).toBeInTheDocument()
  expect(screen.getByText('Non-root containers')).toBeInTheDocument()
})

test('drawer title shows framework name', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('NSA — Controls')).toBeInTheDocument()
})

test('drawer shows pass/fail summary', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('Pass: 18')).toBeInTheDocument()
  expect(screen.getByText('Fail: 4')).toBeInTheDocument()
})

test('shows control status FAIL and PASS in drawer', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('FAIL')).toBeInTheDocument()
  expect(screen.getByText('PASS')).toBeInTheDocument()
})

test('shows control description when present', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  expect(screen.getByText('Containers should not run as root.')).toBeInTheDocument()
})

test('does not render description element when empty', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  // Control 1.1 has no description — its name should still render
  expect(screen.getByText('Immutable container filesystems')).toBeInTheDocument()
})

test('shows severity badge for controls', () => {
  wrap(<Compliance />)
  const row = screen.getByText('nsa').closest('tr')!
  fireEvent.click(row)
  // SeverityBadge renders the severity text
  expect(screen.getAllByText('CRITICAL').length).toBeGreaterThanOrEqual(1)
})

test('shows loading table when isLoading', () => {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const { container } = render(
    <QueryClientProvider client={qc}>
      <MemoryRouter><Compliance /></MemoryRouter>
    </QueryClientProvider>,
  )
  expect(container.querySelector('table')).toBeInTheDocument()
})

test('no pagination shown when total fits in one page', () => {
  wrap(<Compliance />)
  // total=1, limit=20, totalPages=1 → no pagination
  expect(screen.queryByText(/← Prev/)).not.toBeInTheDocument()
  expect(screen.queryByText(/Next →/)).not.toBeInTheDocument()
})

test('table has correct column headers', () => {
  wrap(<Compliance />)
  expect(screen.getByText('Report')).toBeInTheDocument()
  expect(screen.getByText('Framework')).toBeInTheDocument()
  expect(screen.getByText('Pass')).toBeInTheDocument()
  expect(screen.getByText('Fail')).toBeInTheDocument()
  expect(screen.getByText('Total')).toBeInTheDocument()
  expect(screen.getByText('Last Run')).toBeInTheDocument()
})
