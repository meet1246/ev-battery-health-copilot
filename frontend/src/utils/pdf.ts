import { jsPDF } from 'jspdf'
import autoTable from 'jspdf-autotable'

import type { BatteryAnalysis, RiskFactor, AgentReport } from '../types/analysis'

export interface ReportPdfData {
  sessionName?: string
  createdAt?: string
  analysis: BatteryAnalysis
  riskFactors: RiskFactor[]
  agentReport: AgentReport | null
}

const MARGIN = 40
const LINE = 12

function pageHeight(doc: jsPDF): number {
  return doc.internal.pageSize.getHeight()
}

function pageWidth(doc: jsPDF): number {
  return doc.internal.pageSize.getWidth()
}

// Add a page break if `needed` points won't fit; returns the (possibly reset) y.
function ensureSpace(doc: jsPDF, y: number, needed: number): number {
  if (y + needed > pageHeight(doc) - MARGIN) {
    doc.addPage()
    return MARGIN
  }
  return y
}

// y just below the last autoTable.
function afterTable(doc: jsPDF): number {
  const last = (doc as jsPDF & { lastAutoTable?: { finalY: number } }).lastAutoTable
  return (last ? last.finalY : MARGIN) + 16
}

function paragraph(doc: jsPDF, text: string, y: number, width: number): number {
  const lines = doc.splitTextToSize(text, width)
  for (const line of lines) {
    y = ensureSpace(doc, y, LINE)
    doc.text(line, MARGIN, y)
    y += LINE
  }
  return y
}

function bulletList(doc: jsPDF, title: string, items: string[], y: number, width: number): number {
  if (items.length === 0) return y
  y = ensureSpace(doc, y, LINE + 4)
  doc.setFont('helvetica', 'bold')
  doc.text(title, MARGIN, y)
  doc.setFont('helvetica', 'normal')
  y += LINE
  for (const item of items) {
    const lines = doc.splitTextToSize(`•  ${item}`, width - 8)
    for (const line of lines) {
      y = ensureSpace(doc, y, LINE)
      doc.text(line, MARGIN + 8, y)
      y += LINE
    }
  }
  return y + 4
}

/** Generates and downloads a one-page-ish PDF battery report. */
export function exportReportPdf(data: ReportPdfData): void {
  const a = data.analysis
  const doc = new jsPDF({ unit: 'pt', format: 'a4' })
  const width = pageWidth(doc) - MARGIN * 2
  let y = MARGIN

  doc.setFontSize(18)
  doc.text('EV Battery Health Report', MARGIN, y)
  y += 18

  doc.setFontSize(10)
  doc.setTextColor(120)
  const sub = [data.sessionName, data.createdAt].filter(Boolean).join('  ·  ')
  if (sub) {
    doc.text(sub, MARGIN, y)
    y += 14
  }
  doc.text('Educational analysis — not a manufacturer-certified diagnosis.', MARGIN, y)
  y += 16
  doc.setTextColor(0)

  autoTable(doc, {
    startY: y,
    head: [['Score summary', '']],
    body: [
      ['Battery Health Score', `${a.battery_health_score} / 100`],
      ['Risk Level', a.risk_level],
      ['Estimated Degradation', `${a.estimated_degradation_percent}%`],
      ['Max Battery Temp', `${a.max_battery_temp} °C`],
    ],
    theme: 'grid',
    headStyles: { fillColor: [14, 165, 233] },
    styles: { fontSize: 9 },
  })
  y = afterTable(doc)

  autoTable(doc, {
    startY: y,
    head: [['Metric', 'Value']],
    body: [
      ['Record count', String(a.record_count)],
      ['Avg battery temp', `${a.avg_battery_temp} °C`],
      ['Average SOC', `${a.avg_soc}%`],
      ['Fast charging events', String(a.fast_charging_events)],
      ['High temperature events', String(a.high_temp_events)],
      ['Time above 80% SOC', `${a.time_above_80_percent}%`],
      ['Time below 10% SOC', `${a.time_below_10_percent}%`],
      ['Max charging power', `${a.max_charging_power} kW`],
      [
        'Stress (thermal / charging / SOC)',
        `${a.thermal_stress_score} / ${a.charging_stress_score} / ${a.soc_stress_score}`,
      ],
    ],
    theme: 'striped',
    headStyles: { fillColor: [30, 41, 59] },
    styles: { fontSize: 9 },
  })
  y = afterTable(doc)

  if (data.riskFactors.length > 0) {
    autoTable(doc, {
      startY: y,
      head: [['Risk factor', 'Severity', 'Evidence']],
      body: data.riskFactors.map((f) => [f.title, f.severity, f.evidence]),
      theme: 'grid',
      headStyles: { fillColor: [30, 41, 59] },
      styles: { fontSize: 8, overflow: 'linebreak' },
      columnStyles: { 0: { cellWidth: 130 }, 1: { cellWidth: 60 } },
    })
    y = afterTable(doc)
  }

  const report = data.agentReport
  if (report) {
    y = ensureSpace(doc, y, 40)
    doc.setFontSize(12)
    doc.text('AI Copilot Report', MARGIN, y)
    y += 14
    doc.setFontSize(9)
    if (report.summary) y = paragraph(doc, report.summary, y, width) + 6
    y = bulletList(doc, 'Main causes', report.main_causes ?? [], y, width)
    y = bulletList(doc, 'Recommendations', report.recommendations ?? [], y, width)
    if (report.maintenance_note) {
      y = ensureSpace(doc, y, LINE)
      doc.setFont('helvetica', 'bold')
      doc.text('Maintenance note', MARGIN, y)
      doc.setFont('helvetica', 'normal')
      y += LINE
      y = paragraph(doc, report.maintenance_note, y, width) + 6
    }
    if (report.educational_disclaimer) {
      doc.setTextColor(120)
      doc.setFontSize(8)
      y = paragraph(doc, report.educational_disclaimer, y, width)
      doc.setTextColor(0)
    }
  }

  const safeName = (data.sessionName || 'analysis').replace(/[^a-z0-9-_]+/gi, '_')
  doc.save(`battery-report-${safeName}.pdf`)
}
