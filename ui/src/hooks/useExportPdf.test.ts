import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'

const { mockSave, mockText, mockSetFontSize, mockSetTextColor, mockAutoTable } = vi.hoisted(() => ({
  mockSave: vi.fn(),
  mockText: vi.fn(),
  mockSetFontSize: vi.fn(),
  mockSetTextColor: vi.fn(),
  mockAutoTable: vi.fn(),
}))

vi.mock('jspdf', () => ({
  default: vi.fn().mockImplementation(() => ({
    setFontSize: mockSetFontSize,
    setTextColor: mockSetTextColor,
    text: mockText,
    save: mockSave,
  })),
}))

vi.mock('jspdf-autotable', () => ({ default: mockAutoTable }))

import { useExportPdf } from './useExportPdf'

describe('useExportPdf', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('starts with isExporting false', () => {
    const { result } = renderHook(() =>
      useExportPdf({
        fetchAll: vi.fn().mockResolvedValue([]),
        columns: [],
        filename: 'test.pdf',
        title: 'Test',
      })
    )
    expect(result.current.isExporting).toBe(false)
  })

  it('calls fetchAll, builds table, and saves PDF', async () => {
    const items = [{ name: 'pod-a', ns: 'default' }]
    const fetchAll = vi.fn().mockResolvedValue(items)
    const columns = [
      { header: 'Name', accessor: (x: typeof items[0]) => x.name },
      { header: 'NS',   accessor: (x: typeof items[0]) => x.ns },
    ]

    const { result } = renderHook(() =>
      useExportPdf({ fetchAll, columns, filename: 'out-2026-06-24.pdf', title: 'My Report' })
    )

    await act(async () => { result.current.download() })

    expect(fetchAll).toHaveBeenCalledOnce()
    expect(mockAutoTable).toHaveBeenCalledOnce()
    expect(mockSave).toHaveBeenCalledWith('out-2026-06-24.pdf')
    expect(result.current.isExporting).toBe(false)
  })

  it('includes filterSummary text when provided', async () => {
    const fetchAll = vi.fn().mockResolvedValue([])
    const { result } = renderHook(() =>
      useExportPdf({
        fetchAll,
        columns: [],
        filename: 'test.pdf',
        title: 'Report',
        filterSummary: 'Namespace: kube-system',
      })
    )

    await act(async () => { result.current.download() })

    expect(mockText).toHaveBeenCalledWith('Namespace: kube-system', 14, expect.any(Number))
  })

  it('is true during export and false after', async () => {
    let resolvePromise!: (v: never[]) => void
    const fetchAll = vi.fn().mockReturnValue(
      new Promise<never[]>(r => { resolvePromise = r })
    )

    const { result } = renderHook(() =>
      useExportPdf({ fetchAll, columns: [], filename: 'test.pdf', title: 'T' })
    )

    act(() => { result.current.download() })
    expect(result.current.isExporting).toBe(true)

    await act(async () => { resolvePromise([]) })
    expect(result.current.isExporting).toBe(false)
  })

  it('resets isExporting and logs on fetchAll error', async () => {
    const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const fetchAll = vi.fn().mockRejectedValue(new Error('network error'))

    const { result } = renderHook(() =>
      useExportPdf({ fetchAll, columns: [], filename: 'test.pdf', title: 'T' })
    )

    await act(async () => { result.current.download() })

    expect(result.current.isExporting).toBe(false)
    expect(consoleSpy).toHaveBeenCalledWith('PDF export failed:', expect.any(Error))
    consoleSpy.mockRestore()
  })
})
