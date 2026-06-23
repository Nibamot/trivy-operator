import '@testing-library/jest-dom'

// Polyfill ResizeObserver for jsdom (used by recharts ResponsiveContainer)
;(window as unknown as Record<string, unknown>)['ResizeObserver'] = class ResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}
