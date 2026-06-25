import { useState } from 'react'
import { useComplianceList, useComplianceDetail } from '../hooks/useApi'
import { SeverityBadge } from '../components/SeverityBadge'
import { Drawer } from '../components/Drawer'
import { ErrorBanner } from '../components/ErrorBanner'
import { EmptyState } from '../components/EmptyState'
import { SkeletonTable } from '../components/SkeletonTable'

export function Compliance() {
  const [page, setPage] = useState(1)
  const [selectedName, setSelectedName] = useState('')
  const limit = 20

  const { data, isLoading, isError, refetch } = useComplianceList({ page, limit })
  const { data: detail } = useComplianceDetail(selectedName)

  const totalPages = data ? Math.ceil(data.total / limit) : 0

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-semibold text-gray-800 dark:text-gray-100">Compliance Reports</h1>

      {isError && <ErrorBanner message="Failed to load compliance reports" onRetry={refetch} />}

      <div className="rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden">
        <table className="min-w-full text-sm">
          <thead className="bg-gray-50 dark:bg-gray-700/50 text-gray-500 dark:text-gray-400 text-xs uppercase">
            <tr>
              <th className="px-3 py-2 text-left">Report</th>
              <th className="px-3 py-2 text-left">Framework</th>
              <th className="px-3 py-2 text-center">Pass</th>
              <th className="px-3 py-2 text-center">Fail</th>
              <th className="px-3 py-2 text-center">Total</th>
              <th className="px-3 py-2 text-left">Last Run</th>
            </tr>
          </thead>
          {isLoading ? (
            <SkeletonTable cols={6} />
          ) : data && data.items.length === 0 ? (
            <tbody><tr><td colSpan={6}><EmptyState /></td></tr></tbody>
          ) : (
            <tbody>
              {(data?.items ?? []).map((item) => (
                <tr key={item.name} className="border-t dark:border-gray-700 hover:bg-blue-50 dark:hover:bg-blue-900/20 cursor-pointer"
                  onClick={() => setSelectedName(item.name)}>
                  <td className="px-3 py-2 font-medium dark:text-gray-100">{item.name}</td>
                  <td className="px-3 py-2 text-gray-500 dark:text-gray-300">{item.framework}</td>
                  <td className="px-3 py-2 text-center text-green-600">{item.summary.pass}</td>
                  <td className="px-3 py-2 text-center text-red-600">{item.summary.fail}</td>
                  <td className="px-3 py-2 text-center text-gray-500 dark:text-gray-300">{item.summary.total}</td>
                  <td className="px-3 py-2 text-gray-400 dark:text-gray-500 text-xs">{item.lastRun.slice(0, 10)}</td>
                </tr>
              ))}
            </tbody>
          )}
        </table>
      </div>

      {totalPages > 1 && (
        <div className="flex justify-center gap-2">
          <button disabled={page <= 1} onClick={() => setPage(p => p - 1)}
            className="px-3 py-1 text-sm border dark:border-gray-600 dark:text-gray-300 rounded disabled:opacity-40">← Prev</button>
          <span className="px-3 py-1 text-sm text-gray-500 dark:text-gray-400">Page {page} of {totalPages}</span>
          <button disabled={page >= totalPages} onClick={() => setPage(p => p + 1)}
            className="px-3 py-1 text-sm border dark:border-gray-600 dark:text-gray-300 rounded disabled:opacity-40">Next →</button>
        </div>
      )}

      <Drawer
        open={selectedName !== ''}
        onClose={() => setSelectedName('')}
        title={detail ? `${detail.framework} — Controls` : 'Loading…'}
      >
        {detail && (
          <div className="space-y-1">
            <div className="flex gap-4 text-sm mb-4">
              <span className="text-green-600 font-medium">Pass: {detail.summary.pass}</span>
              <span className="text-red-600 font-medium">Fail: {detail.summary.fail}</span>
            </div>
            {detail.controls.map((c) => (
              <div key={c.id}
                className={`flex items-start gap-3 py-2 border-b dark:border-gray-700 last:border-0 text-sm ${
                  c.status === 'FAIL' ? 'text-gray-800 dark:text-gray-200' : 'text-gray-400 dark:text-gray-500'
                }`}
              >
                <span className={`mt-0.5 text-xs font-bold w-10 shrink-0 ${
                  c.status === 'PASS' ? 'text-green-600' : 'text-red-600'
                }`}>
                  {c.status}
                </span>
                <div className="min-w-0">
                  <div className="flex items-center gap-2">
                    <span className="font-mono text-xs text-gray-400 dark:text-gray-500">{c.id}</span>
                    <SeverityBadge severity={c.severity} />
                  </div>
                  <div className="font-medium truncate">{c.name}</div>
                  {c.description && (
                    <div className="text-xs text-gray-400 mt-0.5 line-clamp-2">{c.description}</div>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </Drawer>
    </div>
  )
}
