import { NavLink, Outlet } from 'react-router-dom'
import { useTheme } from '../hooks/useTheme'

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
  const { theme, toggleTheme } = useTheme()

  return (
    <div className="flex h-screen bg-gray-50 dark:bg-gray-900">
      <aside className="w-56 bg-white dark:bg-gray-800 border-r dark:border-gray-700 flex flex-col shrink-0">
        <div className="px-5 py-4 border-b dark:border-gray-700">
          <span className="font-bold text-blue-700 dark:text-blue-400 text-sm tracking-wide">TRIVY DASHBOARD</span>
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
                    ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400 font-medium'
                    : 'text-gray-600 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700/50'
                }`
              }
            >
              <span>{icon}</span>
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="px-5 py-4 border-t dark:border-gray-700">
          <button
            onClick={toggleTheme}
            aria-label="Toggle dark mode"
            className="flex items-center gap-2 text-sm text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-100 transition-colors"
          >
            <span>{theme === 'dark' ? '☀️' : '🌙'}</span>
            <span>{theme === 'dark' ? 'Light mode' : 'Dark mode'}</span>
          </button>
        </div>
      </aside>
      <main className="flex-1 overflow-y-auto p-6 bg-gray-50 dark:bg-gray-900">
        <Outlet />
      </main>
    </div>
  )
}
