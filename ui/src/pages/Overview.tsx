import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer, Cell } from 'recharts'
import { useSummary } from '../hooks/useApi'
import { ErrorBanner } from '../components/ErrorBanner'
import type { SeverityCounts, ComplianceCounts } from '../types/api'

const SEV_COLORS: Record<string, string> = {
  critical: '#dc2626', high: '#f97316', medium: '#eab308', low: '#60a5fa', unknown: '#9ca3af',
}

function SummaryCard({ title, counts, link }: { title: string; counts: SeverityCounts | null; link: string }) {
  const total = counts?.total ?? 0
  return (
    <a href={link} className="block rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 p-5 hover:shadow transition-shadow">
      <div className="text-sm text-gray-500 dark:text-gray-400 mb-1">{title}</div>
      <div className="text-3xl font-bold text-gray-900 dark:text-gray-100 mb-3">{total}</div>
      {counts && (
        <div className="flex gap-3 text-xs">
          {(['critical', 'high', 'medium', 'low'] as const).map((s) => (
            <span key={s} style={{ color: SEV_COLORS[s] }}>
              {s.charAt(0).toUpperCase()}: {counts[s]}
            </span>
          ))}
        </div>
      )}
    </a>
  )
}

function ComplianceCard({ counts }: { counts: ComplianceCounts | null }) {
  return (
    <a href="/compliance" className="block rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 p-5 hover:shadow transition-shadow">
      <div className="text-sm text-gray-500 dark:text-gray-400 mb-1">Compliance</div>
      <div className="text-3xl font-bold text-gray-900 dark:text-gray-100 mb-3">{counts?.total ?? 0}</div>
      <div className="flex gap-3 text-xs">
        <span className="text-green-600">Pass: {counts?.pass ?? 0}</span>
        <span className="text-red-600">Fail: {counts?.fail ?? 0}</span>
      </div>
    </a>
  )
}

function buildChartData(_label: string, counts: SeverityCounts) {
  return [
    { name: 'Critical', value: counts.critical, fill: SEV_COLORS.critical },
    { name: 'High',     value: counts.high,     fill: SEV_COLORS.high     },
    { name: 'Medium',   value: counts.medium,   fill: SEV_COLORS.medium   },
    { name: 'Low',      value: counts.low,      fill: SEV_COLORS.low      },
    { name: 'Unknown',  value: counts.unknown,  fill: SEV_COLORS.unknown  },
  ]
}

export function Overview() {
  const { data, isLoading, isError, refetch } = useSummary()

  if (isError) return <ErrorBanner message="Failed to load summary" onRetry={refetch} />

  const placeholder: SeverityCounts = { critical: 0, high: 0, medium: 0, low: 0, unknown: 0, total: 0 }
  const vuln   = data?.vulnerabilities   ?? placeholder
  const audit  = data?.configAudits      ?? placeholder
  const secret = data?.exposedSecrets    ?? placeholder
  const infra  = data?.infraAssessments  ?? placeholder
  const rbac   = data?.rbacAssessments   ?? placeholder
  const comp   = data?.compliance ?? null

  return (
    <div className="space-y-6">
      <h1 className="text-xl font-semibold text-gray-800 dark:text-gray-100">Cluster Security Overview</h1>

      <div className={`grid grid-cols-2 gap-4 lg:grid-cols-3 ${isLoading ? 'opacity-50 pointer-events-none' : ''}`}>
        <SummaryCard title="Vulnerabilities"   counts={data ? vuln : null}   link="/vulnerabilities"   />
        <SummaryCard title="Config Audits"     counts={data ? audit : null}  link="/config-audits"     />
        <SummaryCard title="Exposed Secrets"   counts={data ? secret : null} link="/exposed-secrets"   />
        <SummaryCard title="Infra Assessments" counts={data ? infra : null}  link="/infra-assessments" />
        <SummaryCard title="RBAC Assessments"  counts={data ? rbac : null}   link="/rbac-assessments"  />
        <ComplianceCard counts={comp} />
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
        {[
          { label: 'Vulnerabilities',   counts: vuln  },
          { label: 'Config Audits',     counts: audit },
          { label: 'Exposed Secrets',   counts: secret },
          { label: 'Infra Assessments', counts: infra },
          { label: 'RBAC Assessments',  counts: rbac  },
        ].map(({ label, counts }) => (
          <div key={label} className="rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 p-4">
            <p className="text-sm font-medium text-gray-600 dark:text-gray-300 mb-3">{label}</p>
            <ResponsiveContainer width="100%" height={120}>
              <BarChart data={buildChartData(label, counts)} margin={{ top: 0, right: 0, left: -20, bottom: 0 }}>
                <XAxis dataKey="name" tick={{ fontSize: 10 }} />
                <YAxis tick={{ fontSize: 10 }} />
                <Tooltip />
                <Bar dataKey="value">
                  {buildChartData(label, counts).map((entry, i) => (
                    <Cell key={i} fill={entry.fill} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        ))}
      </div>
    </div>
  )
}
