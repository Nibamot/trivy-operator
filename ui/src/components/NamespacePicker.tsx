import { useNamespaces } from '../hooks/useApi'

interface Props { value: string; onChange: (ns: string) => void }

export function NamespacePicker({ value, onChange }: Props) {
  const { data: namespaces = [] } = useNamespaces()
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="text-sm border rounded-md px-3 py-1.5 bg-white focus:outline-none focus:ring-2 focus:ring-blue-500"
    >
      <option value="">All namespaces</option>
      {namespaces.map((ns) => (
        <option key={ns} value={ns}>{ns}</option>
      ))}
    </select>
  )
}
