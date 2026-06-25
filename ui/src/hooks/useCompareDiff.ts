import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'

export interface CompareDiffResult<T> {
  onlyInA: T[]
  common: { a: T; b: T }[]
  onlyInB: T[]
  isLoading: boolean
  isError: boolean
}

interface UseCompareDiffOptions<T> {
  namespaceA: string | null
  namespaceB: string | null
  fetchFn: (namespace: string | null) => Promise<T[]>
  getKey: (item: T) => string
  enabled?: boolean
}

export function useCompareDiff<T>({
  namespaceA,
  namespaceB,
  fetchFn,
  getKey,
  enabled = true,
}: UseCompareDiffOptions<T>): CompareDiffResult<T> {
  const { data: itemsA, isLoading: loadingA, isError: errorA } = useQuery({
    queryKey: ['compare', 'a', namespaceA],
    queryFn: () => fetchFn(namespaceA),
    enabled,
  })

  const { data: itemsB, isLoading: loadingB, isError: errorB } = useQuery({
    queryKey: ['compare', 'b', namespaceB],
    queryFn: () => fetchFn(namespaceB),
    enabled,
  })

  const diff = useMemo(() => {
    if (!itemsA || !itemsB) return { onlyInA: [], common: [], onlyInB: [] }

    const mapB = new Map<string, T>()
    for (const item of itemsB) mapB.set(getKey(item), item)

    const onlyInA: T[] = []
    const common: { a: T; b: T }[] = []
    const seenKeys = new Set<string>()

    for (const item of itemsA) {
      const key = getKey(item)
      seenKeys.add(key)
      const bItem = mapB.get(key)
      if (bItem) common.push({ a: item, b: bItem })
      else onlyInA.push(item)
    }

    const onlyInB: T[] = []
    for (const item of itemsB) {
      if (!seenKeys.has(getKey(item))) onlyInB.push(item)
    }

    return { onlyInA, common, onlyInB }
  }, [itemsA, itemsB, getKey])

  return {
    ...diff,
    isLoading: loadingA || loadingB,
    isError: errorA || errorB,
  }
}
