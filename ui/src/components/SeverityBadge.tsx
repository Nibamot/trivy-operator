const SEVERITY_CLASSES: Record<string, string> = {
  CRITICAL: 'text-red-600 bg-red-100',
  HIGH:     'text-orange-500 bg-orange-100',
  MEDIUM:   'text-yellow-500 bg-yellow-100',
  LOW:      'text-blue-400 bg-blue-100',
  UNKNOWN:  'text-gray-400 bg-gray-100',
}

interface Props { severity: string }

export function SeverityBadge({ severity }: Props) {
  const cls = SEVERITY_CLASSES[severity.toUpperCase()] ?? SEVERITY_CLASSES.UNKNOWN
  return (
    <span className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-semibold ${cls}`}>
      {severity.toUpperCase()}
    </span>
  )
}
