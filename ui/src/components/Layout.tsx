import { NavLink, Outlet } from 'react-router-dom'

const NAV = [
  { to: '/',                   label: 'Overview',          icon: '⬡' },
  { to: '/vulnerabilities',    label: 'Vulnerabilities',   icon: '🛡' },
  { to: '/config-audits',      label: 'Config Audits',     icon: '⚙' },
  { to: '/exposed-secrets',    label: 'Exposed Secrets',   icon: '🔑' },
  { to: '/compliance',         label: 'Compliance',        icon: '✓' },
  { to: '/infra-assessments',  label: 'Infra Assessments', icon: '🖥' },
  { to: '/rbac-assessments',   label: 'RBAC Assessments',  icon: '🔒' },
  { to: '/sbom-reports',       label: 'SBOM Reports',      icon: '📦' },
]

export function Layout() {
  return (
    <div className="flex h-screen bg-gray-50">
      <aside className="w-56 bg-white border-r flex flex-col shrink-0">
        <div className="px-5 py-4 border-b">
          <span className="font-bold text-blue-700 text-sm tracking-wide">TRIVY DASHBOARD</span>
        </div>
        <nav className="flex-1 py-3">
          {NAV.map(({ to, label, icon }) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/'}
              className={({ isActive }) =>
                `flex items-center gap-3 px-5 py-2 text-sm transition-colors ${
                  isActive
                    ? 'bg-blue-50 text-blue-700 font-medium'
                    : 'text-gray-600 hover:bg-gray-50'
                }`
              }
            >
              <span>{icon}</span>
              {label}
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="flex-1 overflow-y-auto p-6">
        <Outlet />
      </main>
    </div>
  )
}
