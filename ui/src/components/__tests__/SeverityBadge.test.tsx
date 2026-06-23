import { render, screen } from '@testing-library/react'
import { SeverityBadge } from '../SeverityBadge'

test('renders CRITICAL badge with red styling', () => {
  render(<SeverityBadge severity="CRITICAL" />)
  const badge = screen.getByText('CRITICAL')
  expect(badge).toBeInTheDocument()
  expect(badge).toHaveClass('bg-red-100')
})

test('renders UNKNOWN badge', () => {
  render(<SeverityBadge severity="UNKNOWN" />)
  expect(screen.getByText('UNKNOWN')).toHaveClass('bg-gray-100')
})
