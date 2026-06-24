# Design: Dark Mode & Comparison View

**Date:** 2026-06-24
**Branch:** feat/dashboard
**Status:** Approved

---

## Overview

Two UX features for the trivy-operator dashboard:

1. **Dark mode** — Tailwind class-based theme toggle, persisted in localStorage
2. **Comparison view** — Per-page overlay to diff findings between two namespaces

Both are frontend-only. No backend changes required.

---

## 1. Dark Mode

### Approach

Tailwind `darkMode: 'class'` — toggling a `dark` class on `<html>` activates `dark:` variants across all utility classes. Persisted in localStorage; defaults to system `prefers-color-scheme` on first visit.

### Components

**`src/hooks/useTheme.ts`** (new)
- Reads theme from localStorage on mount
- Falls back to `prefers-color-scheme` if no stored preference
- Sets/removes `dark` class on `document.documentElement`
- Exports `{ theme, toggleTheme }`

**`tailwind.config.js`**
- Add `darkMode: 'class'`

**`src/components/Layout.tsx`**
- Import `useTheme`
- Add sun/moon toggle button pinned to bottom of sidebar
- Add `dark:` variants to sidebar, nav links, and main container

**All 8 page files + shared components**
- Add `dark:` Tailwind variants to all background, text, and border classes

### Color Mapping

| Role | Light | Dark |
|---|---|---|
| Page background | `bg-gray-50` | `dark:bg-gray-900` |
| Card / panel | `bg-white` | `dark:bg-gray-800` |
| Body text | `text-gray-600` | `dark:text-gray-300` |
| Heading text | `text-gray-900` | `dark:text-gray-100` |
| Border | `border-gray-200` | `dark:border-gray-700` |
| Active nav item | `bg-blue-50 text-blue-700` | `dark:bg-blue-900/30 dark:text-blue-400` |
| Table row hover | `hover:bg-gray-50` | `dark:hover:bg-gray-700/50` |

### No New Dependencies

Pure Tailwind. No CSS variables, no additional libraries.

---

## 2. Comparison View

### Approach

Client-side diff. Each report page fetches both namespaces' data via existing endpoints using `limit=0`, diffs them in the browser using a stable per-item key, and renders the result in a modal overlay.

### Components

**`src/hooks/useCompareDiff.ts`** (new)

Generic hook:
```ts
useCompareDiff<T>({
  namespaceA: string | null,   // null = all namespaces
  namespaceB: string | null,
  fetchFn: (namespace: string | null) => Promise<{ items: T[]; total: number }>,
  keyFn: (item: T) => string,
})
// returns: { onlyA: T[], onlyB: T[], common: T[], isLoading, error }
```

`fetchFn` calls the existing endpoint with `limit=0` and returns the full API response shape. The hook extracts `.items` internally.

Diff algorithm: build a `Map<key, T>` for each namespace, then partition into three sets.

**`src/components/CompareModal.tsx`** (new)

- Uses `@radix-ui/react-dialog` (already a dependency)
- Props: `{ open, onClose, namespaceA, namespaces, reportType, ... }`
- **Namespace picker logic:**
  - If a specific namespace is pre-selected → A is shown as a read-only label, user picks B
  - If "All Namespaces" is active → user picks both A and B
- **Three tabs:** "Only in A" / "Only in B" / "Common" — each with a count badge
- Table in each tab uses the same column definitions as the parent page
- Severity filter shown and active for pages that have one (Vulnerabilities, ConfigAudits, ExposedSecrets, InfraAssessments); not shown for RBAC and SBOM which are namespace-only

**All 8 page files**
- Add "Compare" button to the filter bar
- Wire `CompareModal` with the page's fetch function and key function

### Diff Keys Per Report Type

| Report | Stable Key |
|---|---|
| Vulnerabilities | `resourceName/containerName/vulnerabilityId` |
| Config Audits | `resourceName/checkId` |
| Exposed Secrets | `resourceName/ruleId` |
| Infra Assessments | `resourceName/checkId` |
| RBAC Assessments | `resourceName/checkId` |
| SBOM Reports | `resourceName/packageName/packageVersion` |

### Data Fetching

Reuses `apiFetch` and `buildQuery` (already exported from `useApi`). Calls existing endpoints with `limit=0` to fetch all items for a namespace:

```
GET /api/v1/vulnerabilities?namespace=production&limit=0
GET /api/v1/vulnerabilities?namespace=staging&limit=0
```

No new API endpoints needed.

### Compliance Page

The Compliance page has a different data structure (summary-level, not per-finding rows). Comparison view is not added to the Compliance page.

---

## Files Changed

| File | Change |
|---|---|
| `ui/tailwind.config.js` | Add `darkMode: 'class'` |
| `ui/src/hooks/useTheme.ts` | New — theme toggle hook |
| `ui/src/hooks/useCompareDiff.ts` | New — generic diff hook |
| `ui/src/components/Layout.tsx` | Dark variants + theme toggle button |
| `ui/src/components/CompareModal.tsx` | New — comparison overlay component |
| `ui/src/pages/Vulnerabilities.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/ConfigAudits.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/ExposedSecrets.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/InfraAssessments.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/RbacAssessments.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/SbomReports.tsx` | Dark variants + Compare button + modal wiring |
| `ui/src/pages/Overview.tsx` | Dark variants only |
| `ui/src/pages/Compliance.tsx` | Dark variants only |

---

## Out of Scope

- Server-side theme preference
- Comparison across different report types simultaneously
- Persisting comparison selections across sessions
- Compliance page comparison (different data model)
