import { apiFetch, isApiEnabled, ApiError } from "@/lib/api/client"
import { csvCell, parseCsv } from "@/lib/csv"
import {
  addCompany as addMockCompany,
  mockCompanies,
  removeCompany as removeMockCompany,
  updateCompany as updateMockCompany,
} from "@/lib/mock/companies"
import { mockYears, registerCompanyToYear } from "@/lib/mock/years"
import type { BulkError, BulkResult } from "@/types/bulk"
import type { CompanyMaster } from "@/types/company-master"
import type { CompanyStatus } from "@/types/company"

export const COMPANY_CSV_HEADERS = [
  "companyName",
  "companyNameKana",
  "postalCode",
  "address",
  "phoneNumber",
  "website",
  "contactPersonName",
  "contactEmailOrForm",
  "firstSponsorshipYear",
  "memo",
  "previousYearContract",
] as const

export const COMPANY_CSV_EXAMPLE_ROW = [
  "株式会社サンプル",
  "サンプル",
  "940-2188",
  "新潟県長岡市上富岡町1603-1",
  "0258-00-0000",
  "https://example.com",
  "山田太郎",
  "yamada@example.com",
  "2026",
  "",
  "なし",
]

/**
 * One imported CompanyMaster. `companyStatus` is the status its Company
 * gets in the active Year; absent when no Year is active
 * (spec/api.md#Bulk Import Companies).
 */
export type CompanyImportRow = CompanyMaster & { companyStatus?: CompanyStatus }

const PREVIOUS_YEAR_CONTRACT_VALUES = ["あり", "なし", ""]

/**
 * Data access for the CompanyMaster domain (spec/frontend.md#CompanyMaster Management).
 *
 * Modes (same convention as lib/data/sponsorship.ts, Issue #17):
 * - API mode (`NEXT_PUBLIC_API_BASE_URL` set): MySQL/API only. Errors propagate.
 * - Mock mode (env unset): in-memory mock data for local UI development.
 *
 * Never fall back from API failures to mock reads/writes.
 */

export type CompanyInput = Omit<CompanyMaster, "id" | "createdAt" | "updatedAt">

export async function listCompanies(): Promise<CompanyMaster[]> {
  if (isApiEnabled()) {
    return apiFetch<CompanyMaster[]>("/company-masters")
  }
  return [...mockCompanies]
}

export async function getCompanyMaster(id: string): Promise<CompanyMaster | null> {
  if (isApiEnabled()) {
    try {
      return await apiFetch<CompanyMaster>(`/company-masters/${id}`)
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  return mockCompanies.find((c) => c.id === id) ?? null
}

export async function createCompany(input: CompanyInput): Promise<CompanyMaster> {
  if (isApiEnabled()) {
    return apiFetch<CompanyMaster>("/company-masters", {
      method: "POST",
      body: JSON.stringify(input),
    })
  }
  return addMockCompany(input)
}

export async function updateCompany(
  id: string,
  input: Partial<CompanyInput>
): Promise<CompanyMaster> {
  if (isApiEnabled()) {
    return apiFetch<CompanyMaster>(`/company-masters/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    })
  }
  return updateMockCompany(id, input as CompanyInput)
}

/**
 * DELETE /companies/{id} (spec/api.md#Delete CompanyMaster). Administrator only;
 * callers must gate the action with `canAccess(roles, ["ADMINISTRATOR"])`.
 * A CompanyMaster with a Company (year-scoped) is rejected by the API with 409 CONFLICT.
 */
export async function deleteCompany(id: string): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/company-masters/${id}`, { method: "DELETE" })
    return
  }
  removeMockCompany(id)
}

function mockBulkImportCompanies(
  rows: string[][],
  dryRun: boolean
): BulkResult<CompanyImportRow> {
  const headerMap = new Map(rows[0].map((header, index) => [header.trim(), index]))
  const errors: BulkError[] = []
  const valid: { input: CompanyInput; companyStatus?: CompanyStatus }[] = []
  const activeYear = mockYears.find((y) => y.isActive)
  const csvNames = new Set<string>()
  const existingNames = new Set(mockCompanies.map((company) => company.companyName))

  for (let i = 1; i < rows.length; i++) {
    const rowNumber = i + 1
    const record = rows[i]
    const companyName = csvCell(record, headerMap, "companyName")
    if (!companyName) {
      errors.push({ rowNumber, message: "企業名は必須です" })
      continue
    }
    const previousYearContract = csvCell(
      record,
      headerMap,
      "previousYearContract"
    )
    if (!PREVIOUS_YEAR_CONTRACT_VALUES.includes(previousYearContract)) {
      errors.push({
        rowNumber,
        message: `前年度契約は「あり」「なし」または空欄で指定してください: ${previousYearContract}`,
      })
      continue
    }
    if (previousYearContract === "あり" && !activeYear) {
      errors.push({
        rowNumber,
        message:
          "前年度契約を反映する年度がありません。先に年度を作成してください",
      })
      continue
    }
    if (csvNames.has(companyName)) {
      errors.push({ rowNumber, message: "CSV内に同じ企業名が存在します" })
      continue
    }
    if (existingNames.has(companyName)) {
      errors.push({
        rowNumber,
        message: `すでに登録されている企業名です: ${companyName}`,
      })
      continue
    }

    csvNames.add(companyName)
    valid.push({
      companyStatus: activeYear
        ? previousYearContract === "あり"
          ? "CONTINUING"
          : "NEW"
        : undefined,
      input: {
        companyName,
        companyNameKana: csvCell(record, headerMap, "companyNameKana"),
        postalCode: csvCell(record, headerMap, "postalCode"),
        address: csvCell(record, headerMap, "address"),
        phoneNumber: csvCell(record, headerMap, "phoneNumber"),
        website: csvCell(record, headerMap, "website"),
        contactPersonName: csvCell(record, headerMap, "contactPersonName"),
        contactEmailOrForm: csvCell(record, headerMap, "contactEmailOrForm"),
        firstSponsorshipYear: csvCell(
          record,
          headerMap,
          "firstSponsorshipYear"
        ),
        memo: csvCell(record, headerMap, "memo"),
      },
    })
  }

  const successfulRows: CompanyImportRow[] = valid.map(
    ({ input, companyStatus }) => {
      if (dryRun) {
        return {
          id: "",
          ...input,
          createdAt: "",
          updatedAt: "",
          companyStatus,
        }
      }
      const company = addMockCompany(input)
      if (activeYear) {
        registerCompanyToYear(company.id, activeYear.id, companyStatus)
      }
      return { ...company, companyStatus }
    }
  )

  return {
    totalCount: rows.length - 1,
    successCount: successfulRows.length,
    errorCount: errors.length,
    successfulRows,
    errors,
  }
}

/**
 * POST /companies/bulk (spec/api.md#Bulk Import Companies). `dryRun: true`
 * previews without writing — the import dialog's Preview step.
 */
export async function bulkImportCompanies(
  file: File,
  dryRun: boolean
): Promise<BulkResult<CompanyImportRow>> {
  if (isApiEnabled()) {
    const body = new FormData()
    body.append("file", file)
    body.append("dryRun", dryRun ? "true" : "false")
    return apiFetch<BulkResult<CompanyImportRow>>("/company-masters/bulk", {
      method: "POST",
      body,
    })
  }
  const rows = parseCsv(await file.text())
  if (rows.length < 2) {
    throw new Error("CSVにヘッダーとデータ行が必要です")
  }
  return mockBulkImportCompanies(rows, dryRun)
}
