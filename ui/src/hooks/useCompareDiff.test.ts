import { renderHook, waitFor } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createElement } from 'react'
import { useCompareDiff } from './useCompareDiff'

interface Item { name: string; ns: string }

const getKey = (item: Item) => item.name

function makeWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: React.ReactNode }) =>
    createElement(QueryClientProvider, { client: qc }, children)
}

describe('useCompareDiff', () => {
  it('returns onlyInA for items present in A but not B', async () => {
    const fetchA = async () => [{ name: 'web', ns: 'prod' }, { name: 'api', ns: 'prod' }]
    const fetchB = async () => [{ name: 'api', ns: 'staging' }]
    const fetchFn = (ns: string | null) => ns === 'prod' ? fetchA() : fetchB()

    const { result } = renderHook(
      () => useCompareDiff({ namespaceA: 'prod', namespaceB: 'staging', fetchFn, getKey }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.onlyInA.map(i => i.name)).toEqual(['web'])
    expect(result.current.onlyInB).toHaveLength(0)
    expect(result.current.common).toHaveLength(1)
  })

  it('returns onlyInB for items present in B but not A', async () => {
    const fetchFn = (ns: string | null) =>
      ns === 'prod'
        ? Promise.resolve([{ name: 'api', ns: 'prod' }])
        : Promise.resolve([{ name: 'api', ns: 'staging' }, { name: 'db', ns: 'staging' }])

    const { result } = renderHook(
      () => useCompareDiff({ namespaceA: 'prod', namespaceB: 'staging', fetchFn, getKey }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.onlyInB.map(i => i.name)).toEqual(['db'])
    expect(result.current.onlyInA).toHaveLength(0)
  })

  it('returns common for items present in both', async () => {
    const fetchFn = (ns: string | null) =>
      ns === 'a'
        ? Promise.resolve([{ name: 'worker', ns: 'a' }])
        : Promise.resolve([{ name: 'worker', ns: 'b' }])

    const { result } = renderHook(
      () => useCompareDiff({
        namespaceA: 'a',
        namespaceB: 'b',
        fetchFn,
        getKey: (item) => item.name,
      }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.common).toHaveLength(1)
    expect(result.current.common[0].a.ns).toBe('a')
    expect(result.current.common[0].b.ns).toBe('b')
  })

  it('returns empty arrays when disabled', () => {
    const fetchFn = async () => [{ name: 'x', ns: 'ns' }]

    const { result } = renderHook(
      () => useCompareDiff({ namespaceA: 'ns', namespaceB: 'ns2', fetchFn, getKey, enabled: false }),
      { wrapper: makeWrapper() }
    )

    expect(result.current.isLoading).toBe(false)
    expect(result.current.onlyInA).toHaveLength(0)
    expect(result.current.common).toHaveLength(0)
    expect(result.current.onlyInB).toHaveLength(0)
  })
})
