import { useState } from 'react'
import { useConfigAudits, apiFetch, buildQuery } from '../hooks/useApi'
import { useExportPdf } from '../hooks/useExportPdf'
import type { ConfigAuditsResponse, ConfigAuditItem } from '../types/api'
import { NamespacePicker } from '../components/NamespacePicker'
import { SeverityFilter } from '../components/SeverityFilter'
import { SeverityCells } from '../components/SeverityCells'
import { SeverityBadge } from '../components/SeverityBadge'
import { Drawer } from '../components/Drawer'
import { CompareModal } from '../components/CompareModal'
import { ErrorBanner } from '../components/ErrorBanner'
import { EmptyState } from '../components/EmptyState'
import { SkeletonTable } from '../components/SkeletonTable'

export function ConfigAudits() {
  const [namespace, setNamespace] = useState('')
  const [severities, setSeverities] = useState<string[]>([])
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<ConfigAuditItem | null>(null)
  const [compareOpen, setCompareOpen] = useState(false)
  const limit = 20

  const fetchAll = () =>
    apiFetch<ConfigAuditsResponse>(
      '/api/v1/configaudits' +
        buildQuery({
          namespace: namespace || undefined,
          severity: severities.length ? severities.join(',') : undefined,
          limit: 0,
        })
    ).then(r => r.items)

  const filterSummary =
    [
      namespace ? `Namespace: ${namespace}` : null,
      severities.length ? `Severity: ${severities.join(', ')}` : null,
    ]
      .filter(Boolean)
      .join(' | ') || undefined

  const { download, isExporting } = useExportPdf({
    fetchAll,
    columns: [
      { header: 'Workload',  accessor: x => x.workload || x.name },
      { header: 'Kind',      accessor: x => x.workloadKind },
      { header: 'Namespace', accessor: x => x.namespace },
      { header: 'Crit',      accessor: x => String(x.summary.critical) },
      { header: 'High',      accessor: x => String(x.summary.high) },
      { header: 'Med',       accessor: x => String(x.summary.medium) },
      { header: 'Low',       accessor: x => String(x.summary.low) },
      { header: 'Unk',       accessor: x => String(x.summary.unknown) },
      { header: 'Scanned',   accessor: x => x.scannedAt.slice(0, 10) },
    ],
    filename: `config-audits-${new Date().toISOString().slice(0, 10)}.pdf`,
    title: 'Config Audit Reports',
    filterSummary,
    orientation: 'landscape',
  })

  const { data, isLoading, isError, refetch } = useConfigAudits({
    namespace: namespace || undefined,
    severity: severities.length ? severities.join(',') : undefined,
    page,
    limit,
  })

  const totalPages = data ? Math.ceil(data.total / limit) : 0

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-semibold text-gray-800 dark:text-gray-100">Config Audit Reports</h1>

      <div className="flex flex-wrap gap-3 items-center">
        <NamespacePicker value={namespace} onChange={(ns) => { setNamespace(ns); setPage(1) }} />
        <SeverityFilter value={severities} onChange={(sv) => { setSeverities(sv); setPage(1) }} />
        <button
          onClick={download}
          disabled={isExporting}
          className="px-3 py-1.5 text-sm border dark:border-gray-600 rounded bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 dark:text-gray-200 disabled:opacity-40"
        >
          {isExporting ? 'Exporting…' : 'Download PDF'}
        </button>
        <button
          onClick={() => setCompareOpen(true)}
          className="px-3 py-1.5 text-sm border dark:border-gray-600 rounded bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 dark:text-gray-200"
        >
          Compare
        </button>
      </div>

      {isError && <ErrorBanner message="Failed to load config audit reports" onRetry={refetch} />}

      <div className="rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden">
        <table className="min-w-full text-sm">
          <thead className="bg-gray-50 dark:bg-gray-700/50 text-gray-500 dark:text-gray-400 text-xs uppercase">
            <tr>
              <th className="px-3 py-2 text-left">Workload</th>
              <th className="px-3 py-2 text-left">Namespace</th>
              <th className="px-3 py-2 text-center">CRIT</th>
              <th className="px-3 py-2 text-center">HIGH</th>
              <th className="px-3 py-2 text-center">MED</th>
              <th className="px-3 py-2 text-center">LOW</th>
              <th className="px-3 py-2 text-left">Scanned</th>
            </tr>
          </thead>
          {isLoading ? (
            <SkeletonTable cols={7} />
          ) : data && data.items.length === 0 ? (
            <tbody><tr><td colSpan={7}><EmptyState /></td></tr></tbody>
          ) : (
            <tbody>
              {(data?.items ?? []).map((item) => (
                <tr key={item.name} className="border-t dark:border-gray-700 hover:bg-blue-50 dark:hover:bg-blue-900/20 cursor-pointer"
                  onClick={() => setSelected(item)}>
                  <td className="px-3 py-2 font-medium">
                    <span className="text-xs text-gray-400 dark:text-gray-500 mr-1">{item.workloadKind}</span>
                    {item.workload || item.name}
                  </td>
                  <td className="px-3 py-2 text-gray-500 dark:text-gray-300">{item.namespace}</td>
                  <SeverityCells summary={item.summary} />
                  <td className="px-3 py-2 text-gray-400 dark:text-gray-500 text-xs">{item.scannedAt.slice(0, 10)}</td>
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

      <CompareModal<ConfigAuditItem>
        open={compareOpen}
        onClose={() => setCompareOpen(false)}
        title="Config Audit Reports"
        initialNamespace={namespace}
        fetchFn={(ns) =>
          apiFetch<ConfigAuditsResponse>(
            '/api/v1/configaudits' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
          ).then((r) => r.items)
        }
        getKey={(item) => item.workload || item.name}
        renderRow={(item) => (
          <div className="flex items-center justify-between gap-2 text-sm">
            <span className="font-medium dark:text-gray-100 truncate">
              <span className="text-xs text-gray-400 dark:text-gray-500 mr-1">{item.workloadKind}</span>
              {item.workload || item.name}
            </span>
            <span className="text-xs text-gray-500 dark:text-gray-400 shrink-0">{item.namespace}</span>
          </div>
        )}
      />

      <Drawer
        open={selected !== null}
        onClose={() => setSelected(null)}
        title={selected ? `${selected.workload || selected.name} — Failed Checks` : ''}
      >
        {selected && (
          <div className="space-y-3">
            {selected.checks.length === 0 && (
              <p className="text-sm text-gray-400">No checks in current filter.</p>
            )}
            {selected.checks.map((c) => (
              <div key={c.id} className="border dark:border-gray-700 rounded p-3 text-sm space-y-1">
                <div className="flex items-center gap-2">
                  <SeverityBadge severity={c.severity} />
                  <span className="font-mono font-medium">{c.id}</span>
                  {c.success && <span className="text-xs text-green-600">PASS</span>}
                </div>
                <div className="text-gray-700 dark:text-gray-200 font-medium">{c.title}</div>
                {c.description && <div className="text-gray-500 dark:text-gray-400 text-xs">{c.description}</div>}
                {c.remediation && (
                  <div className="text-xs text-blue-700 dark:text-blue-300 bg-blue-50 dark:bg-blue-900/20 rounded p-2 mt-1">
                    <span className="font-semibold">Remediation: </span>{c.remediation}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </Drawer>
    </div>
  )
}
