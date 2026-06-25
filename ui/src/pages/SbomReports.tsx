import { useState } from 'react'
import { useSbomReports, apiFetch, buildQuery } from '../hooks/useApi'
import { useExportPdf } from '../hooks/useExportPdf'
import type { SbomReportsResponse, SbomReportItem } from '../types/api'
import { NamespacePicker } from '../components/NamespacePicker'
import { Drawer } from '../components/Drawer'
import { CompareModal } from '../components/CompareModal'
import { ErrorBanner } from '../components/ErrorBanner'
import { EmptyState } from '../components/EmptyState'
import { SkeletonTable } from '../components/SkeletonTable'

export function SbomReports() {
  const [namespace, setNamespace] = useState('')
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<SbomReportItem | null>(null)
  const [compareOpen, setCompareOpen] = useState(false)
  const limit = 20

  const fetchAll = () =>
    apiFetch<SbomReportsResponse>(
      '/api/v1/sbomreports' +
        buildQuery({
          namespace: namespace || undefined,
          limit: 0,
        })
    ).then(r => r.items)

  const filterSummary = namespace ? `Namespace: ${namespace}` : undefined

  const { download, isExporting } = useExportPdf({
    fetchAll,
    columns: [
      { header: 'Name',         accessor: x => x.name },
      { header: 'Namespace',    accessor: x => x.namespace },
      { header: 'Image',        accessor: x => x.artifact.repository },
      { header: 'Components',   accessor: x => String(x.summary.componentsCount) },
      { header: 'Dependencies', accessor: x => String(x.summary.dependenciesCount) },
      { header: 'Scanned',      accessor: x => x.scannedAt.slice(0, 10) },
    ],
    filename: `sbom-reports-${new Date().toISOString().slice(0, 10)}.pdf`,
    title: 'SBOM Reports',
    filterSummary,
    orientation: 'portrait',
  })

  const { data, isLoading, isError, refetch } = useSbomReports({
    namespace: namespace || undefined,
    page,
    limit,
  })

  const totalPages = data ? Math.ceil(data.total / limit) : 0

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-semibold text-gray-800 dark:text-gray-100">SBOM Reports</h1>

      <div className="flex flex-wrap gap-3 items-center">
        <NamespacePicker value={namespace} onChange={(ns) => { setNamespace(ns); setPage(1) }} />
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

      {isError && <ErrorBanner message="Failed to load SBOM reports" onRetry={refetch} />}

      <div className="rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden">
        <table className="min-w-full text-sm">
          <thead className="bg-gray-50 dark:bg-gray-700/50 text-gray-500 dark:text-gray-400 text-xs uppercase">
            <tr>
              <th className="px-3 py-2 text-left">Name</th>
              <th className="px-3 py-2 text-left">Namespace</th>
              <th className="px-3 py-2 text-left">Image</th>
              <th className="px-3 py-2 text-center">Components</th>
              <th className="px-3 py-2 text-center">Dependencies</th>
              <th className="px-3 py-2 text-left">Scanned</th>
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
                  onClick={() => setSelected(item)}>
                  <td className="px-3 py-2 font-medium dark:text-gray-100">{item.name}</td>
                  <td className="px-3 py-2 text-gray-500 dark:text-gray-300">{item.namespace}</td>
                  <td className="px-3 py-2 text-gray-500 dark:text-gray-400 font-mono text-xs truncate max-w-xs"
                    title={item.artifact.repository}>
                    {item.artifact.repository}
                  </td>
                  <td className="px-3 py-2 text-center text-gray-700 dark:text-gray-300">{item.summary.componentsCount}</td>
                  <td className="px-3 py-2 text-center text-gray-700 dark:text-gray-300">{item.summary.dependenciesCount}</td>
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

      <CompareModal<SbomReportItem>
        open={compareOpen}
        onClose={() => setCompareOpen(false)}
        title="SBOM Reports"
        initialNamespace={namespace}
        fetchFn={(ns) =>
          apiFetch<SbomReportsResponse>(
            '/api/v1/sbomreports' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
          ).then((r) => r.items)
        }
        getKey={(item) => item.artifact.repository}
        renderRow={(item) => (
          <div className="flex items-center justify-between gap-2 text-sm">
            <span className="font-medium dark:text-gray-100 font-mono text-xs truncate">
              {item.artifact.repository}
            </span>
            <span className="text-xs text-gray-500 dark:text-gray-400 shrink-0">{item.namespace}</span>
          </div>
        )}
      />

      <Drawer
        open={selected !== null}
        onClose={() => setSelected(null)}
        title={selected ? `${selected.name} — Components` : ''}
      >
        {selected && (
          <div className="space-y-3">
            <div className="text-xs text-gray-500 dark:text-gray-400 font-mono break-all">
              {selected.artifact.repository}
              {selected.artifact.digest && (
                <span className="ml-1 text-gray-400 dark:text-gray-500">@{selected.artifact.digest.slice(0, 16)}…</span>
              )}
            </div>
            <div className="flex gap-4 text-sm text-gray-600 dark:text-gray-300">
              <span>{selected.summary.componentsCount} components</span>
              <span>{selected.summary.dependenciesCount} dependencies</span>
            </div>
            {(!selected.bom.components || selected.bom.components.length === 0) ? (
              <p className="text-sm text-gray-400">No component data available.</p>
            ) : (
              <div className="divide-y dark:divide-gray-700">
                {selected.bom.components.map((c, i) => (
                  <div key={c.purl ?? i} className="py-2 text-sm">
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-gray-800 dark:text-gray-100">{c.name}</span>
                      {c.version && <span className="text-gray-400 dark:text-gray-500 text-xs">{c.version}</span>}
                      {c.type && (
                        <span className="text-xs bg-gray-100 dark:bg-gray-700 text-gray-500 dark:text-gray-400 px-1 rounded">{c.type}</span>
                      )}
                    </div>
                    {c.purl && (
                      <div className="text-xs text-gray-400 dark:text-gray-500 font-mono mt-0.5 truncate" title={c.purl}>
                        {c.purl}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </Drawer>
    </div>
  )
}
