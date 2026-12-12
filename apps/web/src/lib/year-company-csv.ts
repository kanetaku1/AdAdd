import { downloadCsv } from "@/lib/csv"
import {
  COMPANY_STATUS_LABEL,
  SPONSORSHIP_PHASE_LABEL,
  SPONSORSHIP_PROGRESS_LABEL,
} from "@/lib/company-labels"
import type { CompanyMaster } from "@/types/company-master"
import type { Company } from "@/types/company"

/**
 * Company List CSV (spec/frontend.md#CSV Import / Export,
 * Issue #133). Japanese headers; Advisor is a filter only, not a column.
 */
export const COMPANY_CSV_HEADERS = [
  "会社名",
  "企業ステータス",
  "協賛フェーズ",
  "担当者",
  "進捗",
  "協賛可否",
  "契約金額",
  "郵便番号",
  "住所",
  "電話番号",
  "Webサイト",
  "引継ぎ事項",
] as const

function contractAmountCell(amount: number | null): string {
  if (amount === null) return ""
  return String(amount)
}

export function companyCsvRow(
  company: Company,
  master: CompanyMaster | undefined
): string[] {
  return [
    company.companyName,
    COMPANY_STATUS_LABEL[company.companyStatus],
    SPONSORSHIP_PHASE_LABEL[company.phase],
    company.assignedMemberName ?? "",
    SPONSORSHIP_PROGRESS_LABEL[company.progress],
    company.confirmedTotalAmount !== null ? "契約あり" : "契約なし",
    contractAmountCell(company.confirmedTotalAmount),
    master?.postalCode ?? "",
    master?.address ?? "",
    master?.phoneNumber ?? "",
    master?.website ?? "",
    master?.memo ?? "",
  ]
}

export function downloadCompanyCsv(
  yearName: string,
  companies: Company[],
  masters: CompanyMaster[]
): void {
  const byId = new Map(masters.map((m) => [m.id, m]))
  const rows = companies.map((company) =>
    companyCsvRow(company, byId.get(company.companyMasterId))
  )
  downloadCsv(`協賛企業-${yearName}.csv`, [...COMPANY_CSV_HEADERS], rows)
}
