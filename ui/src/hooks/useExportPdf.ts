import { useState } from 'react'
import jsPDF from 'jspdf'
import autoTable from 'jspdf-autotable'

export interface PdfColumn<T> {
  header: string
  accessor: (item: T) => string
}

export interface UseExportPdfConfig<T> {
  fetchAll: () => Promise<T[]>
  columns: PdfColumn<T>[]
  filename: string
  title: string
  filterSummary?: string
  orientation?: 'landscape' | 'portrait'
}

export function useExportPdf<T>(config: UseExportPdfConfig<T>): {
  download: () => void
  isExporting: boolean
} {
  const [isExporting, setIsExporting] = useState(false)

  const download = async () => {
    setIsExporting(true)
    try {
      const items = await config.fetchAll()
      const doc = new jsPDF({ orientation: config.orientation ?? 'portrait' })
      let y = 14
      doc.setFontSize(14)
      doc.text(config.title, 14, y)
      y += 8
      if (config.filterSummary) {
        doc.setFontSize(9)
        doc.setTextColor(100)
        doc.text(config.filterSummary, 14, y)
        doc.setTextColor(0)
        y += 6
      }
      const body =
        items.length > 0
          ? items.map(item => config.columns.map(c => c.accessor(item)))
          : [['No data', ...Array(Math.max(0, config.columns.length - 1)).fill('')]]
      autoTable(doc, {
        startY: y,
        head: [config.columns.map(c => c.header)],
        body,
        styles: { fontSize: 8 },
        headStyles: { fillColor: [55, 65, 81] },
      })
      doc.save(config.filename)
    } catch (err) {
      console.error('PDF export failed:', err)
    } finally {
      setIsExporting(false)
    }
  }

  return { download, isExporting }
}
