import { useState } from 'react'
import * as Dialog from '@radix-ui/react-dialog'
import { useCompareDiff } from '../hooks/useCompareDiff'
import { NamespacePicker } from './NamespacePicker'
import { EmptyState } from './EmptyState'

type Tab = 'onlyA' | 'common' | 'onlyB'

interface CompareModalProps<T> {
  open: boolean
  onClose: () => void
  title: string
  initialNamespace: string
  fetchFn: (namespace: string | null) => Promise<T[]>
  getKey: (item: T) => string
  renderRow: (item: T) => React.ReactNode
}

export function CompareModal<T>({
  open,
  onClose,
  title,
  initialNamespace,
  fetchFn,
  getKey,
  renderRow,
}: CompareModalProps<T>) {
  const [nsA, setNsA] = useState(initialNamespace)
  const [nsB, setNsB] = useState('')
  const [tab, setTab] = useState<Tab>('onlyA')

  const diff = useCompareDiff({
    namespaceA: nsA || null,
    namespaceB: nsB || null,
    fetchFn,
    getKey,
    enabled: open && nsB !== '',
  })

  const tabs: { key: Tab; label: string; count: number }[] = [
    { key: 'onlyA', label: 'Only in A', count: diff.onlyInA.length },
    { key: 'common', label: 'Common',   count: diff.common.length },
    { key: 'onlyB', label: 'Only in B', count: diff.onlyInB.length },
  ]

  return (
    <Dialog.Root open={open} onOpenChange={(o) => { if (!o) onClose() }}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-black/50 z-40" />
        <Dialog.Content
          className="fixed inset-x-4 top-[5vh] bottom-[5vh] max-w-5xl mx-auto bg-white dark:bg-gray-800 shadow-xl z-50 flex flex-col rounded-lg overflow-hidden"
          aria-describedby={undefined}
        >
          <div className="flex items-center justify-between px-6 py-4 border-b dark:border-gray-700">
            <Dialog.Title className="text-lg font-semibold dark:text-gray-100">
              {title} — Compare Namespaces
            </Dialog.Title>
            <Dialog.Close
              className="text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 text-2xl leading-none"
              aria-label="Close"
            >
              ×
            </Dialog.Close>
          </div>

          <div className="flex gap-6 px-6 py-3 border-b dark:border-gray-700 bg-gray-50 dark:bg-gray-900/50 items-center">
            <div className="flex items-center gap-2">
              <span className="text-xs font-bold text-blue-600 dark:text-blue-400 w-4">A</span>
              <NamespacePicker value={nsA} onChange={setNsA} />
            </div>
            <div className="flex items-center gap-2">
              <span className="text-xs font-bold text-purple-600 dark:text-purple-400 w-4">B</span>
              <NamespacePicker value={nsB} onChange={setNsB} />
            </div>
          </div>

          <div className="flex border-b dark:border-gray-700 bg-white dark:bg-gray-800">
            {tabs.map((t) => (
              <button
                key={t.key}
                onClick={() => setTab(t.key)}
                className={`px-5 py-2 text-sm font-medium border-b-2 -mb-px transition-colors ${
                  tab === t.key
                    ? 'border-blue-500 text-blue-600 dark:text-blue-400'
                    : 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200'
                }`}
              >
                {t.label} ({t.count})
              </button>
            ))}
          </div>

          <div className="flex-1 overflow-y-auto px-6 py-4">
            {nsB === '' ? (
              <p className="text-sm text-gray-500 dark:text-gray-400">
                Select a namespace for B to start comparing.
              </p>
            ) : diff.isLoading ? (
              <p className="text-sm text-gray-500 dark:text-gray-400">Loading…</p>
            ) : diff.isError ? (
              <p className="text-sm text-red-500">Failed to load comparison data.</p>
            ) : tab === 'common' ? (
              diff.common.length === 0 ? (
                <EmptyState />
              ) : (
                <div className="space-y-2">
                  <div className="grid grid-cols-2 gap-2 text-xs font-semibold text-gray-400 dark:text-gray-500 px-1 pb-1">
                    <span className="text-blue-600 dark:text-blue-400">A — {nsA || 'All Namespaces'}</span>
                    <span className="text-purple-600 dark:text-purple-400">B — {nsB || 'All Namespaces'}</span>
                  </div>
                  {diff.common.map((pair, i) => (
                    <div key={i} className="grid grid-cols-2 gap-2">
                      <div className="rounded border border-blue-100 dark:border-blue-900/40 bg-blue-50 dark:bg-blue-900/20 px-2 py-1">
                        {renderRow(pair.a)}
                      </div>
                      <div className="rounded border border-purple-100 dark:border-purple-900/40 bg-purple-50 dark:bg-purple-900/20 px-2 py-1">
                        {renderRow(pair.b)}
                      </div>
                    </div>
                  ))}
                </div>
              )
            ) : (
              (() => {
                const items = tab === 'onlyA' ? diff.onlyInA : diff.onlyInB
                return items.length === 0 ? (
                  <EmptyState />
                ) : (
                  <div className="space-y-1">
                    {items.map((item, i) => (
                      <div key={i} className="rounded border dark:border-gray-700 px-2 py-1">
                        {renderRow(item)}
                      </div>
                    ))}
                  </div>
                )
              })()
            )}
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
