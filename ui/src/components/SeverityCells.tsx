import type { SeverityCounts } from '../types/api'

interface Props { summary: SeverityCounts }

const num = (n: number) =>
  n > 0 ? <span className="font-medium">{n}</span> : <span className="text-gray-300">—</span>

export function SeverityCells({ summary }: Props) {
  return (
    <>
      <td className="px-3 py-2 text-center text-red-600">{num(summary.critical)}</td>
      <td className="px-3 py-2 text-center text-orange-500">{num(summary.high)}</td>
      <td className="px-3 py-2 text-center text-yellow-500">{num(summary.medium)}</td>
      <td className="px-3 py-2 text-center text-blue-400">{num(summary.low)}</td>
      <td className="px-3 py-2 text-center text-gray-400">{num(summary.unknown)}</td>
    </>
  )
}
