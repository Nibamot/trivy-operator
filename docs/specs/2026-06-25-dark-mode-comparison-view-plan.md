# Dark Mode & Comparison View Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a dark mode toggle and a per-page namespace comparison overlay to the trivy-operator dashboard.

**Architecture:** Dark mode uses Tailwind's `darkMode: 'class'` strategy — a `useTheme` hook manages a `dark` class on `<html>` and persists to localStorage. Comparison view is a generic `CompareModal` component driven by a `useCompareDiff` hook that fetches both namespaces via existing endpoints with `limit=0` and partitions results into onlyA/onlyB/common sets client-side.

**Tech Stack:** React 18, TypeScript, Tailwind CSS v3, TanStack Query v5, Radix UI Dialog (already installed), Vitest + Testing Library.

## Global Constraints

- All changes are inside `ui/` — no backend modifications
- Tests run with: `cd ui && npm test`
- TypeScript must compile cleanly: `cd ui && npx tsc --noEmit`
- Follow existing test patterns: `QueryClientProvider` + `MemoryRouter` wrappers for component tests; plain `renderHook` for hook tests (see `ui/src/hooks/useExportPdf.test.ts`)
- No new npm dependencies — everything needed is already installed
- Dark mode uses `dark:` Tailwind prefix exclusively — no CSS variables, no inline styles
- Commits after each task

---

## File Map

**Created:**
- `ui/src/hooks/useTheme.ts` — reads/writes `dark` class on `<html>`, persists to localStorage
- `ui/src/hooks/useTheme.test.ts` — unit tests for useTheme
- `ui/src/hooks/useCompareDiff.ts` — generic two-namespace diff hook using TanStack Query
- `ui/src/hooks/useCompareDiff.test.ts` — unit tests for diff logic
- `ui/src/components/CompareModal.tsx` — generic comparison overlay (Radix Dialog)
- `ui/src/components/__tests__/CompareModal.test.tsx` — smoke + interaction tests

**Modified:**
- `ui/tailwind.config.js` — add `darkMode: 'class'`
- `ui/src/components/Layout.tsx` — dark variants + sun/moon toggle button
- `ui/src/pages/Overview.tsx` — dark variants
- `ui/src/pages/Compliance.tsx` — dark variants
- `ui/src/pages/Vulnerabilities.tsx` — dark variants + Compare button + modal wiring
- `ui/src/pages/ConfigAudits.tsx` — dark variants + Compare button + modal wiring
- `ui/src/pages/ExposedSecrets.tsx` — dark variants + Compare button + modal wiring
- `ui/src/pages/InfraAssessments.tsx` — dark variants + Compare button + modal wiring
- `ui/src/pages/RbacAssessments.tsx` — dark variants + Compare button + modal wiring
- `ui/src/pages/SbomReports.tsx` — dark variants + Compare button + modal wiring

---

## Task 1: Dark mode foundation — Tailwind config + useTheme hook

**Files:**
- Modify: `ui/tailwind.config.js`
- Create: `ui/src/hooks/useTheme.ts`
- Create: `ui/src/hooks/useTheme.test.ts`

**Interfaces:**
- Produces: `useTheme(): { theme: 'light' | 'dark'; toggleTheme: () => void }`

- [ ] **Step 1: Write the failing tests**

Create `ui/src/hooks/useTheme.test.ts`:

```ts
import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, beforeEach } from 'vitest'

// Import after vi.mock calls if needed — here no mocking required
import { useTheme } from './useTheme'

function setMatchMedia(prefersDark: boolean) {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
      matches: prefersDark && query === '(prefers-color-scheme: dark)',
      media: query,
      addListener: () => {},
      removeEventListener: () => {},
    }),
  })
}

describe('useTheme', () => {
  beforeEach(() => {
    localStorage.clear()
    document.documentElement.classList.remove('dark')
    setMatchMedia(false)
  })

  it('defaults to light when no stored preference and system is light', () => {
    const { result } = renderHook(() => useTheme())
    expect(result.current.theme).toBe('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })

  it('defaults to dark when system prefers dark and no stored preference', () => {
    setMatchMedia(true)
    const { result } = renderHook(() => useTheme())
    expect(result.current.theme).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('reads stored theme from localStorage on mount', () => {
    localStorage.setItem('theme', 'dark')
    const { result } = renderHook(() => useTheme())
    expect(result.current.theme).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('localStorage preference overrides system preference', () => {
    setMatchMedia(true)
    localStorage.setItem('theme', 'light')
    const { result } = renderHook(() => useTheme())
    expect(result.current.theme).toBe('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })

  it('toggleTheme switches light → dark and persists', () => {
    const { result } = renderHook(() => useTheme())
    act(() => { result.current.toggleTheme() })
    expect(result.current.theme).toBe('dark')
    expect(localStorage.getItem('theme')).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('toggleTheme switches dark → light and persists', () => {
    localStorage.setItem('theme', 'dark')
    const { result } = renderHook(() => useTheme())
    act(() => { result.current.toggleTheme() })
    expect(result.current.theme).toBe('light')
    expect(localStorage.getItem('theme')).toBe('light')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })
})
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "useTheme"
```

Expected: `FAIL` — `useTheme` does not exist yet.

- [ ] **Step 3: Implement useTheme hook**

Create `ui/src/hooks/useTheme.ts`:

```ts
import { useState, useEffect } from 'react'

type Theme = 'light' | 'dark'

function getInitialTheme(): Theme {
  const stored = localStorage.getItem('theme')
  if (stored === 'light' || stored === 'dark') return stored
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function useTheme(): { theme: Theme; toggleTheme: () => void } {
  const [theme, setTheme] = useState<Theme>(getInitialTheme)

  useEffect(() => {
    if (theme === 'dark') {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
    localStorage.setItem('theme', theme)
  }, [theme])

  function toggleTheme() {
    setTheme(t => (t === 'dark' ? 'light' : 'dark'))
  }

  return { theme, toggleTheme }
}
```

- [ ] **Step 4: Enable Tailwind dark mode**

Edit `ui/tailwind.config.js` — change:

```js
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: { extend: {} },
  plugins: [],
}
```

To:

```js
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: { extend: {} },
  plugins: [],
}
```

- [ ] **Step 5: Run tests to confirm they pass**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "useTheme"
```

Expected: all 6 `useTheme` tests PASS.

- [ ] **Step 6: Commit**

```bash
git add ui/tailwind.config.js ui/src/hooks/useTheme.ts ui/src/hooks/useTheme.test.ts
git commit -m "feat(dashboard): add useTheme hook and enable Tailwind dark mode"
```

---

## Task 2: Dark mode in Layout — toggle button + dark variants

**Files:**
- Modify: `ui/src/components/Layout.tsx`

**Interfaces:**
- Consumes: `useTheme(): { theme: 'light' | 'dark'; toggleTheme: () => void }` from `../hooks/useTheme`

- [ ] **Step 1: Replace Layout.tsx with dark-mode-aware version**

Full replacement of `ui/src/components/Layout.tsx`:

```tsx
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
```

- [ ] **Step 2: Verify TypeScript compiles**

```bash
cd ui && npx tsc --noEmit 2>&1
```

Expected: no errors.

- [ ] **Step 3: Run full test suite**

```bash
cd ui && npm test 2>&1 | tail -5
```

Expected: all tests pass (toggle button is not tested here — Layout tests would require full DOM setup; the hook is already tested).

- [ ] **Step 4: Commit**

```bash
git add ui/src/components/Layout.tsx
git commit -m "feat(dashboard): add dark mode toggle button to sidebar"
```

---

## Task 3: Dark mode variants on all pages

**Files:**
- Modify: `ui/src/pages/Overview.tsx`
- Modify: `ui/src/pages/Compliance.tsx`
- Modify: `ui/src/pages/Vulnerabilities.tsx`
- Modify: `ui/src/pages/ConfigAudits.tsx`
- Modify: `ui/src/pages/ExposedSecrets.tsx`
- Modify: `ui/src/pages/InfraAssessments.tsx`
- Modify: `ui/src/pages/RbacAssessments.tsx`
- Modify: `ui/src/pages/SbomReports.tsx`

**Dark variant mapping (apply to every page):**

| Original class | Add alongside |
|---|---|
| `text-gray-800` or `text-gray-900` | `dark:text-gray-100` |
| `text-gray-600` or `text-gray-500` | `dark:text-gray-300` |
| `text-gray-400` | `dark:text-gray-500` |
| `bg-white` | `dark:bg-gray-800` |
| `bg-gray-50` (table header) | `dark:bg-gray-700/50` |
| `border` or `border-gray-200` | `dark:border-gray-700` |
| `hover:bg-blue-50` (table row) | `dark:hover:bg-blue-900/20` |
| `hover:bg-gray-50` (buttons) | `dark:hover:bg-gray-700` |
| `rounded-lg border bg-white` (table wrapper) | add `dark:bg-gray-800 dark:border-gray-700` |
| `px-3 py-1 text-sm border rounded disabled:opacity-40` (pagination) | add `dark:border-gray-600 dark:text-gray-300` |
| `text-sm border rounded bg-white` (PDF button) | add `dark:bg-gray-700 dark:border-gray-600 dark:text-gray-200 dark:hover:bg-gray-600` |

For each file in Steps 1-4: read the file, find every class string that matches the left column of the mapping table, and append the corresponding `dark:` class alongside it. Example transformation:

```tsx
// Before
<h1 className="text-xl font-semibold text-gray-800">

// After
<h1 className="text-xl font-semibold text-gray-800 dark:text-gray-100">
```

```tsx
// Before
<div className="rounded-lg border bg-white overflow-hidden">

// After
<div className="rounded-lg border dark:border-gray-700 bg-white dark:bg-gray-800 overflow-hidden">
```

```tsx
// Before
<thead className="bg-gray-50 text-gray-500 text-xs uppercase">

// After
<thead className="bg-gray-50 dark:bg-gray-700/50 text-gray-500 dark:text-gray-400 text-xs uppercase">
```

```tsx
// Before (table rows)
<tr className="border-t hover:bg-blue-50 cursor-pointer">

// After
<tr className="border-t dark:border-gray-700 hover:bg-blue-50 dark:hover:bg-blue-900/20 cursor-pointer">
```

```tsx
// Before (PDF/action button)
className="px-3 py-1.5 text-sm border rounded bg-white hover:bg-gray-50 disabled:opacity-40"

// After
className="px-3 py-1.5 text-sm border dark:border-gray-600 rounded bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 dark:text-gray-200 disabled:opacity-40"
```

```tsx
// Before (pagination buttons)
className="px-3 py-1 text-sm border rounded disabled:opacity-40"

// After
className="px-3 py-1 text-sm border dark:border-gray-600 dark:text-gray-300 rounded disabled:opacity-40"
```

```tsx
// Before (pagination span)
className="px-3 py-1 text-sm text-gray-500"

// After
className="px-3 py-1 text-sm text-gray-500 dark:text-gray-400"
```

- [ ] **Step 1: Apply dark variants to Overview.tsx and Compliance.tsx**

Read each file, apply all relevant transformations from the example blocks above. Both pages have cards/panels (`bg-white rounded-lg border`), headings (`text-gray-800`/`text-gray-900`), and body text (`text-gray-500`/`text-gray-600`) — apply the mapping table to each.

- [ ] **Step 2: Apply dark variants to Vulnerabilities.tsx**

Read the file (already reviewed in context). Apply all transformations: heading, table wrapper, thead, tbody rows, td text classes, PDF button, pagination buttons, and pagination span.

- [ ] **Step 3: Apply dark variants to ConfigAudits.tsx and ExposedSecrets.tsx**

Read each file. These share the same structure as Vulnerabilities.tsx. Apply the same set of transformations.

- [ ] **Step 4: Apply dark variants to InfraAssessments.tsx, RbacAssessments.tsx, and SbomReports.tsx**

Read each file. Apply all transformations. SbomReports.tsx has a `font-mono` image column — add `dark:text-gray-400` to any `text-gray-500 font-mono` class strings.

- [ ] **Step 5: Verify TypeScript compiles**

```bash
cd ui && npx tsc --noEmit 2>&1
```

Expected: no errors.

- [ ] **Step 6: Run full test suite**

```bash
cd ui && npm test 2>&1 | tail -5
```

Expected: all tests pass. (Dark class strings are just strings — no logic change.)

- [ ] **Step 7: Commit**

```bash
git add ui/src/pages/
git commit -m "feat(dashboard): apply dark mode variants to all pages"
```

---

## Task 4: useCompareDiff hook

**Files:**
- Create: `ui/src/hooks/useCompareDiff.ts`
- Create: `ui/src/hooks/useCompareDiff.test.ts`

**Interfaces:**
- Produces:
```ts
export interface UseCompareDiffParams<T> {
  namespaceA: string | null   // null = all namespaces
  namespaceB: string | null
  fetchFn: (namespace: string | null) => Promise<{ items: T[]; total: number }>
  keyFn: (item: T) => string
  enabled: boolean
}

export interface UseCompareDiffResult<T> {
  onlyA: T[]
  onlyB: T[]
  common: T[]
  isLoading: boolean
  error: Error | null
}

export function useCompareDiff<T>(params: UseCompareDiffParams<T>): UseCompareDiffResult<T>
```

- [ ] **Step 1: Write the failing tests**

Create `ui/src/hooks/useCompareDiff.test.ts`:

```ts
import { renderHook, waitFor } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import React from 'react'
import { useCompareDiff } from './useCompareDiff'

function makeWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: React.ReactNode }) =>
    React.createElement(QueryClientProvider, { client: qc }, children)
}

interface Item { id: string; label: string }

const itemA1: Item = { id: '1', label: 'alpha' }
const itemA2: Item = { id: '2', label: 'beta' }   // shared
const itemB1: Item = { id: '2', label: 'beta' }   // same key as itemA2
const itemB2: Item = { id: '3', label: 'gamma' }

describe('useCompareDiff', () => {
  it('partitions items into onlyA, common, onlyB', async () => {
    const fetchFn = vi.fn().mockImplementation(async (ns: string | null) =>
      ns === 'ns-a'
        ? { items: [itemA1, itemA2], total: 2 }
        : { items: [itemB1, itemB2], total: 2 }
    )

    const { result } = renderHook(
      () => useCompareDiff<Item>({
        namespaceA: 'ns-a',
        namespaceB: 'ns-b',
        fetchFn,
        keyFn: (item) => item.id,
        enabled: true,
      }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))

    expect(result.current.onlyA).toEqual([itemA1])
    expect(result.current.common).toEqual([itemA2])
    expect(result.current.onlyB).toEqual([itemB2])
    expect(result.current.error).toBeNull()
  })

  it('returns empty arrays and isLoading false when enabled is false', () => {
    const fetchFn = vi.fn()

    const { result } = renderHook(
      () => useCompareDiff<Item>({
        namespaceA: 'ns-a',
        namespaceB: null,
        fetchFn,
        keyFn: (item) => item.id,
        enabled: false,
      }),
      { wrapper: makeWrapper() }
    )

    expect(result.current.onlyA).toEqual([])
    expect(result.current.onlyB).toEqual([])
    expect(result.current.common).toEqual([])
    expect(result.current.isLoading).toBe(false)
    expect(fetchFn).not.toHaveBeenCalled()
  })

  it('sets error when fetchFn rejects', async () => {
    const fetchFn = vi.fn().mockRejectedValue(new Error('network error'))

    const { result } = renderHook(
      () => useCompareDiff<Item>({
        namespaceA: 'ns-a',
        namespaceB: 'ns-b',
        fetchFn,
        keyFn: (item) => item.id,
        enabled: true,
      }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.error).toBeInstanceOf(Error)
  })

  it('handles case where all items are unique to each namespace', async () => {
    const fetchFn = vi.fn().mockImplementation(async (ns: string | null) =>
      ns === 'ns-a'
        ? { items: [itemA1], total: 1 }
        : { items: [itemB2], total: 1 }
    )

    const { result } = renderHook(
      () => useCompareDiff<Item>({
        namespaceA: 'ns-a',
        namespaceB: 'ns-b',
        fetchFn,
        keyFn: (item) => item.id,
        enabled: true,
      }),
      { wrapper: makeWrapper() }
    )

    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.onlyA).toEqual([itemA1])
    expect(result.current.onlyB).toEqual([itemB2])
    expect(result.current.common).toEqual([])
  })
})
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "useCompareDiff"
```

Expected: FAIL — `useCompareDiff` does not exist yet.

- [ ] **Step 3: Implement useCompareDiff**

Create `ui/src/hooks/useCompareDiff.ts`:

```ts
import { useQuery } from '@tanstack/react-query'
import { useMemo } from 'react'

export interface UseCompareDiffParams<T> {
  namespaceA: string | null
  namespaceB: string | null
  fetchFn: (namespace: string | null) => Promise<{ items: T[]; total: number }>
  keyFn: (item: T) => string
  enabled: boolean
}

export interface UseCompareDiffResult<T> {
  onlyA: T[]
  onlyB: T[]
  common: T[]
  isLoading: boolean
  error: Error | null
}

export function useCompareDiff<T>({
  namespaceA,
  namespaceB,
  fetchFn,
  keyFn,
  enabled,
}: UseCompareDiffParams<T>): UseCompareDiffResult<T> {
  const queryA = useQuery({
    queryKey: ['compare', 'a', namespaceA],
    queryFn: () => fetchFn(namespaceA).then(r => r.items),
    enabled,
  })

  const queryB = useQuery({
    queryKey: ['compare', 'b', namespaceB],
    queryFn: () => fetchFn(namespaceB).then(r => r.items),
    enabled: enabled && namespaceB !== null,
  })

  const result = useMemo<Pick<UseCompareDiffResult<T>, 'onlyA' | 'onlyB' | 'common'>>(() => {
    const itemsA = queryA.data ?? []
    const itemsB = queryB.data ?? []

    if (itemsA.length === 0 && itemsB.length === 0) {
      return { onlyA: [], onlyB: [], common: [] }
    }

    const mapA = new Map<string, T>(itemsA.map(item => [keyFn(item), item]))
    const mapB = new Map<string, T>(itemsB.map(item => [keyFn(item), item]))

    const onlyA: T[] = []
    const common: T[] = []
    for (const [key, item] of mapA) {
      if (mapB.has(key)) common.push(item)
      else onlyA.push(item)
    }
    const onlyB = itemsB.filter(item => !mapA.has(keyFn(item)))

    return { onlyA, common, onlyB }
  }, [queryA.data, queryB.data, keyFn])

  return {
    ...result,
    isLoading: (enabled && queryA.isLoading) || (enabled && namespaceB !== null && queryB.isLoading),
    error: (queryA.error as Error | null) ?? (queryB.error as Error | null),
  }
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "useCompareDiff"
```

Expected: all 4 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/src/hooks/useCompareDiff.ts ui/src/hooks/useCompareDiff.test.ts
git commit -m "feat(dashboard): add useCompareDiff hook for namespace diffing"
```

---

## Task 5: CompareModal component

**Files:**
- Create: `ui/src/components/CompareModal.tsx`
- Create: `ui/src/components/__tests__/CompareModal.test.tsx`

**Interfaces:**
- Consumes: `useCompareDiff<T>` from `../../hooks/useCompareDiff`
- Consumes: `useNamespaces()` from `../../hooks/useApi` (for namespace picker options — or accepts `namespaces` prop to avoid coupling)
- Produces:
```ts
export interface CompareColumn<T> {
  header: string
  cell: (item: T) => React.ReactNode
  className?: string
}

export interface CompareModalProps<T> {
  open: boolean
  onClose: () => void
  namespaceA: string         // '' = "All Namespaces" was selected on the page
  namespaces: string[]       // full list for pickers
  fetchFn: (namespace: string | null) => Promise<{ items: T[]; total: number }>
  keyFn: (item: T) => string
  columns: CompareColumn<T>[]
  title: string
}
```

- [ ] **Step 1: Write the failing tests**

Create `ui/src/components/__tests__/CompareModal.test.tsx`:

```tsx
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import React from 'react'
import { CompareModal } from '../CompareModal'

function Wrapper({ children }: { children: React.ReactNode }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return (
    <QueryClientProvider client={qc}>
      <MemoryRouter>{children}</MemoryRouter>
    </QueryClientProvider>
  )
}

const namespaces = ['production', 'staging', 'dev']
const columns = [
  { header: 'Name', cell: (item: { name: string }) => item.name },
  { header: 'NS',   cell: (item: { name: string; ns: string }) => item.ns },
]
const fetchFn = vi.fn().mockResolvedValue({ items: [], total: 0 })
const keyFn = (item: { name: string }) => item.name

describe('CompareModal', () => {
  it('does not render when closed', () => {
    render(
      <Wrapper>
        <CompareModal
          open={false} onClose={() => {}}
          namespaceA="production" namespaces={namespaces}
          fetchFn={fetchFn} keyFn={keyFn}
          columns={columns} title="Compare Vulnerabilities"
        />
      </Wrapper>
    )
    expect(screen.queryByText('Compare Vulnerabilities')).not.toBeInTheDocument()
  })

  it('shows A as read-only label and a B picker when A is pre-selected', () => {
    render(
      <Wrapper>
        <CompareModal
          open={true} onClose={() => {}}
          namespaceA="production" namespaces={namespaces}
          fetchFn={fetchFn} keyFn={keyFn}
          columns={columns} title="Compare Vulnerabilities"
        />
      </Wrapper>
    )
    expect(screen.getByText('production')).toBeInTheDocument()
    expect(screen.getByLabelText('Namespace B')).toBeInTheDocument()
  })

  it('shows two pickers when namespaceA is empty (All Namespaces)', () => {
    render(
      <Wrapper>
        <CompareModal
          open={true} onClose={() => {}}
          namespaceA="" namespaces={namespaces}
          fetchFn={fetchFn} keyFn={keyFn}
          columns={columns} title="Compare Vulnerabilities"
        />
      </Wrapper>
    )
    expect(screen.getByLabelText('Namespace A')).toBeInTheDocument()
    expect(screen.getByLabelText('Namespace B')).toBeInTheDocument()
  })

  it('renders three tabs once a comparison is set up', async () => {
    render(
      <Wrapper>
        <CompareModal
          open={true} onClose={() => {}}
          namespaceA="production" namespaces={namespaces}
          fetchFn={fetchFn} keyFn={keyFn}
          columns={columns} title="Compare Vulnerabilities"
        />
      </Wrapper>
    )
    // Pick namespace B
    fireEvent.change(screen.getByLabelText('Namespace B'), { target: { value: 'staging' } })
    await waitFor(() => {
      expect(screen.getByRole('tab', { name: /Only in production/i })).toBeInTheDocument()
      expect(screen.getByRole('tab', { name: /Only in staging/i })).toBeInTheDocument()
      expect(screen.getByRole('tab', { name: /Common/i })).toBeInTheDocument()
    })
  })

  it('calls onClose when the close button is clicked', () => {
    const onClose = vi.fn()
    render(
      <Wrapper>
        <CompareModal
          open={true} onClose={onClose}
          namespaceA="production" namespaces={namespaces}
          fetchFn={fetchFn} keyFn={keyFn}
          columns={columns} title="Compare Vulnerabilities"
        />
      </Wrapper>
    )
    fireEvent.click(screen.getByLabelText('Close'))
    expect(onClose).toHaveBeenCalled()
  })
})
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "CompareModal"
```

Expected: FAIL — `CompareModal` does not exist yet.

- [ ] **Step 3: Implement CompareModal**

Create `ui/src/components/CompareModal.tsx`:

```tsx
import { useState, useEffect } from 'react'
import * as Dialog from '@radix-ui/react-dialog'
import { useCompareDiff } from '../hooks/useCompareDiff'

export interface CompareColumn<T> {
  header: string
  cell: (item: T) => React.ReactNode
  className?: string
}

export interface CompareModalProps<T> {
  open: boolean
  onClose: () => void
  namespaceA: string
  namespaces: string[]
  fetchFn: (namespace: string | null) => Promise<{ items: T[]; total: number }>
  keyFn: (item: T) => string
  columns: CompareColumn<T>[]
  title: string
}

type Tab = 'onlyA' | 'common' | 'onlyB'

export function CompareModal<T>({
  open,
  onClose,
  namespaceA,
  namespaces,
  fetchFn,
  keyFn,
  columns,
  title,
}: CompareModalProps<T>) {
  const isAllNamespaces = namespaceA === ''
  const [pickedA, setPickedA] = useState('')
  const [pickedB, setPickedB] = useState('')
  const [activeTab, setActiveTab] = useState<Tab>('onlyA')

  // Reset pickers when modal opens/closes
  useEffect(() => {
    if (!open) {
      setPickedA('')
      setPickedB('')
      setActiveTab('onlyA')
    }
  }, [open])

  const effectiveA = isAllNamespaces ? pickedA : namespaceA
  const effectiveB = pickedB
  const enabled = effectiveA !== '' && effectiveB !== '' && effectiveA !== effectiveB

  const { onlyA, onlyB, common, isLoading, error } = useCompareDiff<T>({
    namespaceA: effectiveA || null,
    namespaceB: effectiveB || null,
    fetchFn,
    keyFn,
    enabled,
  })

  const tabs: { id: Tab; label: string; items: T[] }[] = [
    { id: 'onlyA', label: `Only in ${effectiveA || '…'}`, items: onlyA },
    { id: 'common', label: 'Common', items: common },
    { id: 'onlyB', label: `Only in ${effectiveB || '…'}`, items: onlyB },
  ]

  return (
    <Dialog.Root open={open} onOpenChange={(o) => { if (!o) onClose() }}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-black/50 z-40" />
        <Dialog.Content
          className="fixed inset-4 sm:inset-10 bg-white dark:bg-gray-800 rounded-xl shadow-2xl z-50 flex flex-col overflow-hidden"
          aria-describedby={undefined}
        >
          {/* Header */}
          <div className="flex items-center justify-between px-6 py-4 border-b dark:border-gray-700 shrink-0">
            <Dialog.Title className="text-lg font-semibold text-gray-900 dark:text-gray-100">
              {title} — Compare Namespaces
            </Dialog.Title>
            <Dialog.Close
              aria-label="Close"
              className="text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 text-2xl leading-none"
            >
              ×
            </Dialog.Close>
          </div>

          {/* Namespace pickers */}
          <div className="flex items-center gap-4 px-6 py-3 border-b dark:border-gray-700 bg-gray-50 dark:bg-gray-900/40 shrink-0 flex-wrap">
            {isAllNamespaces ? (
              <label className="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
                <span className="font-medium">A:</span>
                <select
                  aria-label="Namespace A"
                  value={pickedA}
                  onChange={e => { setPickedA(e.target.value); setActiveTab('onlyA') }}
                  className="text-sm border dark:border-gray-600 rounded px-2 py-1 bg-white dark:bg-gray-700 dark:text-gray-200"
                >
                  <option value="">Select namespace…</option>
                  {namespaces.filter(ns => ns !== pickedB).map(ns => (
                    <option key={ns} value={ns}>{ns}</option>
                  ))}
                </select>
              </label>
            ) : (
              <div className="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
                <span className="font-medium">A:</span>
                <span className="px-2 py-1 bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 rounded font-medium">
                  {namespaceA}
                </span>
              </div>
            )}

            <span className="text-gray-400 dark:text-gray-500">vs</span>

            <label className="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
              <span className="font-medium">B:</span>
              <select
                aria-label="Namespace B"
                value={pickedB}
                onChange={e => { setPickedB(e.target.value); setActiveTab('onlyA') }}
                className="text-sm border dark:border-gray-600 rounded px-2 py-1 bg-white dark:bg-gray-700 dark:text-gray-200"
              >
                <option value="">Select namespace…</option>
                {namespaces.filter(ns => ns !== effectiveA).map(ns => (
                  <option key={ns} value={ns}>{ns}</option>
                ))}
              </select>
            </label>
          </div>

          {/* Tabs */}
          {enabled && (
            <div className="flex border-b dark:border-gray-700 shrink-0 px-6">
              {tabs.map(tab => (
                <button
                  key={tab.id}
                  role="tab"
                  aria-selected={activeTab === tab.id}
                  onClick={() => setActiveTab(tab.id)}
                  className={`px-4 py-2 text-sm border-b-2 transition-colors ${
                    activeTab === tab.id
                      ? 'border-blue-600 text-blue-600 dark:text-blue-400 font-medium'
                      : 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-200'
                  }`}
                >
                  {tab.label}
                  <span className="ml-1.5 text-xs bg-gray-100 dark:bg-gray-700 dark:text-gray-300 text-gray-500 rounded-full px-1.5 py-0.5">
                    {tab.items.length}
                  </span>
                </button>
              ))}
            </div>
          )}

          {/* Body */}
          <div className="flex-1 overflow-y-auto px-6 py-4">
            {!enabled && (
              <p className="text-sm text-gray-400 dark:text-gray-500 text-center mt-12">
                Select two different namespaces to compare.
              </p>
            )}

            {enabled && isLoading && (
              <p className="text-sm text-gray-400 dark:text-gray-500 text-center mt-12">Loading…</p>
            )}

            {enabled && error && (
              <p className="text-sm text-red-500 text-center mt-12">Failed to load comparison data.</p>
            )}

            {enabled && !isLoading && !error && (() => {
              const activeItems = tabs.find(t => t.id === activeTab)?.items ?? []
              return activeItems.length === 0 ? (
                <p className="text-sm text-gray-400 dark:text-gray-500 text-center mt-12">No items in this set.</p>
              ) : (
                <div className="rounded-lg border dark:border-gray-700 overflow-hidden">
                  <table className="min-w-full text-sm">
                    <thead className="bg-gray-50 dark:bg-gray-700/50 text-gray-500 dark:text-gray-400 text-xs uppercase">
                      <tr>
                        {columns.map(col => (
                          <th key={col.header} className={`px-3 py-2 text-left ${col.className ?? ''}`}>
                            {col.header}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {activeItems.map((item, i) => (
                        <tr key={keyFn(item) + i} className="border-t dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700/40">
                          {columns.map(col => (
                            <td key={col.header} className={`px-3 py-2 text-gray-700 dark:text-gray-300 ${col.className ?? ''}`}>
                              {col.cell(item)}
                            </td>
                          ))}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )
            })()}
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
```

- [ ] **Step 4: Run tests to confirm they pass**

```bash
cd ui && npm test -- --reporter=verbose 2>&1 | grep -A3 "CompareModal"
```

Expected: all 5 tests PASS.

- [ ] **Step 5: Verify TypeScript compiles**

```bash
cd ui && npx tsc --noEmit 2>&1
```

Expected: no errors.

- [ ] **Step 6: Commit**

```bash
git add ui/src/components/CompareModal.tsx ui/src/components/__tests__/CompareModal.test.tsx
git commit -m "feat(dashboard): add generic CompareModal component"
```

---

## Task 6: Wire comparison to severity-filter pages

Pages: Vulnerabilities, ConfigAudits, ExposedSecrets, InfraAssessments.

**Files:**
- Modify: `ui/src/pages/Vulnerabilities.tsx`
- Modify: `ui/src/pages/ConfigAudits.tsx`
- Modify: `ui/src/pages/ExposedSecrets.tsx`
- Modify: `ui/src/pages/InfraAssessments.tsx`

**Interfaces:**
- Consumes: `CompareModal, CompareColumn` from `../components/CompareModal`
- Consumes: `useNamespaces` from `../hooks/useApi`
- Consumes: `apiFetch, buildQuery` from `../hooks/useApi`

For each page, three changes are needed:
1. Import `CompareModal` and `CompareColumn`, import `useNamespaces`
2. Add `compareOpen` state, a `compareFetchFn`, a `keyFn`, and `columns` definition for the modal
3. Add "Compare" button in the filter bar + mount `<CompareModal>`

- [ ] **Step 1: Wire Vulnerabilities.tsx**

Add these imports at the top:
```tsx
import { CompareModal } from '../components/CompareModal'
import type { CompareColumn } from '../components/CompareModal'
import { useNamespaces } from '../hooks/useApi'
import type { VulnerabilityItem } from '../types/api'
```

Add inside the `Vulnerabilities` component, after existing state:
```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<VulnerabilitiesResponse>(
    '/api/v1/vulnerabilities' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: VulnerabilityItem) =>
  `${item.workload || item.name}/${item.workloadKind}`

const compareColumns: CompareColumn<VulnerabilityItem>[] = [
  { header: 'Workload', cell: x => <><span className="text-xs text-gray-400 mr-1">{x.workloadKind}</span>{x.workload || x.name}</> },
  { header: 'Namespace', cell: x => x.namespace },
  { header: 'CRIT', cell: x => String(x.summary.critical), className: 'text-center' },
  { header: 'HIGH', cell: x => String(x.summary.high), className: 'text-center' },
  { header: 'MED',  cell: x => String(x.summary.medium), className: 'text-center' },
  { header: 'LOW',  cell: x => String(x.summary.low), className: 'text-center' },
]
```

Add "Compare" button in the filter bar div (after the "Download PDF" button):
```tsx
<button
  onClick={() => setCompareOpen(true)}
  className="px-3 py-1.5 text-sm border rounded bg-white dark:bg-gray-700 dark:border-gray-600 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-gray-600"
>
  Compare
</button>
```

Add `<CompareModal>` just before the closing `</div>` of the component return:
```tsx
<CompareModal
  open={compareOpen}
  onClose={() => setCompareOpen(false)}
  namespaceA={namespace}
  namespaces={namespaces}
  fetchFn={compareFetchFn}
  keyFn={compareKeyFn}
  columns={compareColumns}
  title="Vulnerability Reports"
/>
```

- [ ] **Step 2: Wire ConfigAudits.tsx**

Same pattern. Add imports. Add state + helpers:

```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<ConfigAuditsResponse>(
    '/api/v1/configaudits' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: ConfigAuditItem) =>
  `${item.workload || item.name}/${item.workloadKind}`

const compareColumns: CompareColumn<ConfigAuditItem>[] = [
  { header: 'Workload',   cell: x => <><span className="text-xs text-gray-400 mr-1">{x.workloadKind}</span>{x.workload || x.name}</> },
  { header: 'Namespace',  cell: x => x.namespace },
  { header: 'CRIT',       cell: x => String(x.summary.critical), className: 'text-center' },
  { header: 'HIGH',       cell: x => String(x.summary.high), className: 'text-center' },
  { header: 'MED',        cell: x => String(x.summary.medium), className: 'text-center' },
  { header: 'LOW',        cell: x => String(x.summary.low), className: 'text-center' },
]
```

Add Compare button and `<CompareModal>` with `title="Config Audit Reports"`.

- [ ] **Step 3: Wire ExposedSecrets.tsx**

```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<ExposedSecretsResponse>(
    '/api/v1/exposedsecrets' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: ExposedSecretItem) =>
  `${item.workload || item.name}/${item.workloadKind}`

const compareColumns: CompareColumn<ExposedSecretItem>[] = [
  { header: 'Workload',   cell: x => <><span className="text-xs text-gray-400 mr-1">{x.workloadKind}</span>{x.workload || x.name}</> },
  { header: 'Namespace',  cell: x => x.namespace },
  { header: 'CRIT',       cell: x => String(x.summary.critical), className: 'text-center' },
  { header: 'HIGH',       cell: x => String(x.summary.high), className: 'text-center' },
  { header: 'MED',        cell: x => String(x.summary.medium), className: 'text-center' },
  { header: 'LOW',        cell: x => String(x.summary.low), className: 'text-center' },
]
```

Add Compare button and `<CompareModal>` with `title="Exposed Secrets Reports"`.

- [ ] **Step 4: Wire InfraAssessments.tsx**

```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<InfraAssessmentsResponse>(
    '/api/v1/infraassessments' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: InfraAssessmentItem) =>
  `${item.workload || item.name}/${item.workloadKind}`

const compareColumns: CompareColumn<InfraAssessmentItem>[] = [
  { header: 'Workload',   cell: x => <><span className="text-xs text-gray-400 mr-1">{x.workloadKind}</span>{x.workload || x.name}</> },
  { header: 'Namespace',  cell: x => x.namespace },
  { header: 'CRIT',       cell: x => String(x.summary.critical), className: 'text-center' },
  { header: 'HIGH',       cell: x => String(x.summary.high), className: 'text-center' },
  { header: 'MED',        cell: x => String(x.summary.medium), className: 'text-center' },
  { header: 'LOW',        cell: x => String(x.summary.low), className: 'text-center' },
]
```

Add Compare button and `<CompareModal>` with `title="Infra Assessments"`.

- [ ] **Step 5: Verify TypeScript compiles**

```bash
cd ui && npx tsc --noEmit 2>&1
```

Expected: no errors.

- [ ] **Step 6: Run full test suite**

```bash
cd ui && npm test 2>&1 | tail -5
```

Expected: all tests pass.

- [ ] **Step 7: Commit**

```bash
git add ui/src/pages/Vulnerabilities.tsx ui/src/pages/ConfigAudits.tsx ui/src/pages/ExposedSecrets.tsx ui/src/pages/InfraAssessments.tsx
git commit -m "feat(dashboard): wire comparison view to severity-filter report pages"
```

---

## Task 7: Wire comparison to namespace-only pages

Pages: RbacAssessments, SbomReports.

**Files:**
- Modify: `ui/src/pages/RbacAssessments.tsx`
- Modify: `ui/src/pages/SbomReports.tsx`

- [ ] **Step 1: Wire RbacAssessments.tsx**

Add imports for `CompareModal`, `CompareColumn`, `useNamespaces`.

Add inside component:
```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<RbacAssessmentsResponse>(
    '/api/v1/rbacassessments' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: RbacAssessmentItem) =>
  `${item.workload || item.name}/${item.workloadKind}`

const compareColumns: CompareColumn<RbacAssessmentItem>[] = [
  { header: 'Workload',   cell: x => <><span className="text-xs text-gray-400 mr-1">{x.workloadKind}</span>{x.workload || x.name}</> },
  { header: 'Namespace',  cell: x => x.namespace },
  { header: 'CRIT',       cell: x => String(x.summary.critical), className: 'text-center' },
  { header: 'HIGH',       cell: x => String(x.summary.high), className: 'text-center' },
  { header: 'MED',        cell: x => String(x.summary.medium), className: 'text-center' },
  { header: 'LOW',        cell: x => String(x.summary.low), className: 'text-center' },
]
```

Add Compare button and `<CompareModal>` with `title="RBAC Assessments"`.

- [ ] **Step 2: Wire SbomReports.tsx**

Add imports for `CompareModal`, `CompareColumn`, `useNamespaces`, and `SbomReportItem`.

Add inside component:
```tsx
const [compareOpen, setCompareOpen] = useState(false)
const { data: namespaces = [] } = useNamespaces()

const compareFetchFn = (ns: string | null) =>
  apiFetch<SbomReportsResponse>(
    '/api/v1/sbomreports' + buildQuery({ namespace: ns ?? undefined, limit: 0 })
  )

const compareKeyFn = (item: SbomReportItem) => item.artifact.repository

const compareColumns: CompareColumn<SbomReportItem>[] = [
  { header: 'Name',         cell: x => x.name },
  { header: 'Namespace',    cell: x => x.namespace },
  { header: 'Image',        cell: x => <span className="font-mono text-xs truncate max-w-xs block" title={x.artifact.repository}>{x.artifact.repository}</span> },
  { header: 'Components',   cell: x => String(x.summary.componentsCount), className: 'text-center' },
  { header: 'Dependencies', cell: x => String(x.summary.dependenciesCount), className: 'text-center' },
]
```

Add Compare button and `<CompareModal>` with `title="SBOM Reports"`.

- [ ] **Step 3: Verify TypeScript compiles**

```bash
cd ui && npx tsc --noEmit 2>&1
```

Expected: no errors.

- [ ] **Step 4: Run full test suite**

```bash
cd ui && npm test 2>&1 | tail -5
```

Expected: all tests pass.

- [ ] **Step 5: Commit**

```bash
git add ui/src/pages/RbacAssessments.tsx ui/src/pages/SbomReports.tsx
git commit -m "feat(dashboard): wire comparison view to RBAC and SBOM report pages"
```
