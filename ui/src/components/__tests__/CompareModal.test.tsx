import { render, screen, fireEvent } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { describe, it, expect, vi } from 'vitest'
import { CompareModal } from '../CompareModal'

vi.mock('../../hooks/useCompareDiff', () => ({
  useCompareDiff: () => ({
    onlyInA: [{ name: 'web' }],
    common: [{ a: { name: 'api-a' }, b: { name: 'api-b' } }],
    onlyInB: [{ name: 'db' }],
    isLoading: false,
    isError: false,
  }),
}))

vi.mock('../../hooks/useApi', () => ({
  useNamespaces: () => ({ data: ['prod', 'staging'] }),
}))

const fetchFn = async () => []
const getKey = (item: { name: string }) => item.name
const renderRow = (item: { name: string }) => <span>{item.name}</span>

function wrap(ui: React.ReactElement) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

describe('CompareModal', () => {
  it('renders title and tab labels', () => {
    wrap(
      <CompareModal
        open
        onClose={vi.fn()}
        title="Vulnerabilities"
        initialNamespace="prod"
        fetchFn={fetchFn}
        getKey={getKey}
        renderRow={renderRow}
      />,
    )
    expect(screen.getByText('Vulnerabilities — Compare Namespaces')).toBeInTheDocument()
    expect(screen.getByText(/Only in A/)).toBeInTheDocument()
    expect(screen.getByText(/Common/)).toBeInTheDocument()
    expect(screen.getByText(/Only in B/)).toBeInTheDocument()
  })

  it('shows prompt when namespace B is not selected', () => {
    wrap(
      <CompareModal
        open
        onClose={vi.fn()}
        title="Vulnerabilities"
        initialNamespace="prod"
        fetchFn={fetchFn}
        getKey={getKey}
        renderRow={renderRow}
      />,
    )
    expect(screen.getByText(/Select a namespace for B/)).toBeInTheDocument()
  })

  it('shows onlyInA items after namespace B is selected', () => {
    wrap(
      <CompareModal
        open
        onClose={vi.fn()}
        title="Vulnerabilities"
        initialNamespace="prod"
        fetchFn={fetchFn}
        getKey={getKey}
        renderRow={renderRow}
      />,
    )
    const selects = screen.getAllByRole('combobox')
    fireEvent.change(selects[1], { target: { value: 'staging' } })
    expect(screen.getByText('web')).toBeInTheDocument()
  })

  it('shows onlyInB items when Only in B tab is clicked', () => {
    wrap(
      <CompareModal
        open
        onClose={vi.fn()}
        title="Vulnerabilities"
        initialNamespace="prod"
        fetchFn={fetchFn}
        getKey={getKey}
        renderRow={renderRow}
      />,
    )
    const selects = screen.getAllByRole('combobox')
    fireEvent.change(selects[1], { target: { value: 'staging' } })
    fireEvent.click(screen.getByText(/Only in B/))
    expect(screen.getByText('db')).toBeInTheDocument()
  })

  it('shows both A and B items on Common tab', () => {
    wrap(
      <CompareModal
        open
        onClose={vi.fn()}
        title="Vulnerabilities"
        initialNamespace="prod"
        fetchFn={fetchFn}
        getKey={getKey}
        renderRow={renderRow}
      />,
    )
    const selects = screen.getAllByRole('combobox')
    fireEvent.change(selects[1], { target: { value: 'staging' } })
    fireEvent.click(screen.getByText(/^Common/))
    expect(screen.getByText('api-a')).toBeInTheDocument()
    expect(screen.getByText('api-b')).toBeInTheDocument()
  })
})
