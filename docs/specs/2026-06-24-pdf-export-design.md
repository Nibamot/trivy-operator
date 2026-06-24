# PDF Export Design

**Date:** 2026-06-24
**Feature:** Download full report as PDF from any dashboard report page

## Summary

Add a "Download PDF" button to all six report pages (Vulnerabilities, Config Audits, Exposed Secrets, Infra Assessments, RBAC Assessments, SBOM Reports). Clicking it fetches the full dataset for the current filters (bypassing pagination) and generates a timestamped PDF client-side using jsPDF + jspdf-autotable.

## Architecture

### Backend change — support `limit=0`

`parsePagination` in the Go backend currently always enforces a limit. Add one rule: if the client sends `limit=0`, `paginate()` is skipped and all items are returned. This applies to all six existing report handlers with no structural changes.

File: `pkg/dashboard/handlers/vulnerabilities.go` — `parsePagination` is defined there (line ~93) alongside the `paginate[T]` generic helper. Both are package-level and used by all handlers in the package, so the change is in one place.

### Frontend additions

**New dependency:** `jspdf` + `jspdf-autotable`

**New hook:** `ui/src/hooks/useExportPdf.ts`

**Modified pages (6):** each gains a "Download PDF" button and column config wired to the hook.

## Hook API

```ts
function useExportPdf<T>(config: {
  fetchAll: () => Promise<T[]>
  columns: { header: string; accessor: (item: T) => string }[]
  filename: string        // e.g. "vulnerabilities-2026-06-24.pdf"
  title: string           // e.g. "Vulnerability Reports"
  filterSummary?: string  // e.g. "Namespace: kube-system | Severity: CRITICAL"
}): { download: () => void; isExporting: boolean }
```

`fetchAll` is a plain async function — not a React Query hook — constructed as a closure over the page's current filter state. The hook owns all PDF generation logic; pages only provide data shape and column definitions.

On error, the hook logs to console and resets `isExporting` so the button recovers without crashing the page.

## PDF Format

- **Orientation:** landscape for wide tables (Vulnerabilities, Config Audits, Exposed Secrets), portrait for narrower ones (Infra, RBAC, SBOM)
- **Header rows:** title (page name) + filter summary (if any active filters)
- **Body:** full data table via `autoTable`
- **Filename:** `<slug>-YYYY-MM-DD.pdf`, e.g. `sbom-reports-2026-06-24.pdf`

## Per-page Column Definitions

| Page | PDF Columns |
|---|---|
| Vulnerabilities | Workload, Kind, Namespace, Crit, High, Med, Low, Unk, Scanned |
| Config Audits | Workload, Kind, Namespace, Crit, High, Med, Low, Unk, Scanned |
| Exposed Secrets | Workload, Kind, Namespace, Crit, High, Med, Low, Unk, Scanned |
| Infra Assessments | Name, Namespace, Crit, High, Med, Low, Unk, Scanned |
| RBAC Assessments | Name, Namespace, Crit, High, Med, Low, Unk, Scanned |
| SBOM Reports | Name, Namespace, Image, Components, Dependencies, Scanned |

## Per-page fetchAll Pattern

Each page constructs `fetchAll` with `useCallback` over its current filter state. `apiFetch` and `buildQuery` are currently unexported in `useApi.ts` — they will be exported (or a combined `apiFetchWithParams` wrapper exported) as part of this work:

```ts
const fetchAll = useCallback(
  () => apiFetch<VulnerabilitiesResponse>(
    '/api/v1/vulnerabilities' + buildQuery({ namespace, severity: severities.join(',') || undefined, limit: 0 })
  ).then(r => r.items),
  [namespace, severities]
)
```

## Button Placement & UX

- Placed in the existing filter bar row (next to `NamespacePicker`) on all 6 pages
- Label: "Download PDF" → "Exporting…" (disabled) while generating
- On completion: button re-enables, browser download dialog triggers automatically

## Filter Summary String

Built from active filters so the PDF is self-describing:
- Namespace filter active: `"Namespace: kube-system"`
- Severity filter active: `"Severity: CRITICAL, HIGH"`
- Both: `"Namespace: kube-system | Severity: CRITICAL, HIGH"`
- Neither: omitted (no filter summary row in PDF)

## Error Handling

- Network error during `fetchAll`: log to console, reset `isExporting`, show no UI crash
- Empty dataset: generate PDF with zero-row table and a "No data" note (not block the download)

## Testing

- Unit test `useExportPdf`: mock `fetchAll` and `jsPDF`, verify `download()` triggers fetch + PDF generation + `isExporting` state transitions
- Unit test backend `parsePagination`: verify `limit=0` returns all items untruncated
- Manual smoke test: download PDF from each of the 6 pages, verify table content matches the on-screen filtered view
