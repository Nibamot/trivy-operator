const SEVERITIES = ['CRITICAL', 'HIGH', 'MEDIUM', 'LOW', 'UNKNOWN'] as const

const ACTIVE: Record<string, string> = {
  CRITICAL: 'bg-red-100 text-red-600 border-red-300',
  HIGH:     'bg-orange-100 text-orange-500 border-orange-300',
  MEDIUM:   'bg-yellow-100 text-yellow-500 border-yellow-300',
  LOW:      'bg-blue-100 text-blue-400 border-blue-300',
  UNKNOWN:  'bg-gray-100 text-gray-400 border-gray-300',
}

interface Props {
  value: string[]
  onChange: (severities: string[]) => void
}

export function SeverityFilter({ value, onChange }: Props) {
  function toggle(sv: string) {
    onChange(value.includes(sv) ? value.filter((s) => s !== sv) : [...value, sv])
  }
  return (
    <div className="flex gap-2 flex-wrap">
      {SEVERITIES.map((sv) => {
        const active = value.includes(sv)
        return (
          <button
            key={sv}
            onClick={() => toggle(sv)}
            className={`text-xs px-2 py-1 rounded border font-medium transition-colors ${
              active ? ACTIVE[sv] : 'bg-white text-gray-500 border-gray-200 hover:border-gray-400'
            }`}
          >
            {sv}
          </button>
        )
      })}
    </div>
  )
}
