import { apiFetch, isApiEnabled, ApiError } from "@/lib/api/client"
import { getMockSignedInUser } from "@/lib/auth/mock-session"
import { mockCompanies } from "@/lib/mock/companies"
import {
  addSponsorshipContent,
  mockSponsorshipContents,
  removeSponsorshipContent as removeMockSponsorshipContent,
  updateSponsorshipContent as updateMockSponsorshipContent,
} from "@/lib/mock/sponsorship-contents"
import {
  addConfirmedSponsorship,
  mockConfirmedSponsorships,
  updateConfirmedSponsorshipTotalAmount,
} from "@/lib/mock/confirmed-sponsorships"
import {
  mockPayments,
  updatePayment as updateMockPayment,
} from "@/lib/mock/payments"
import { mockSponsorshipMenus } from "@/lib/mock/sponsorship-menus"
import { mockUsers } from "@/lib/mock/users"
import {
  addMockActivityLog,
  listMockActivityLogs,
} from "@/lib/mock/activity-logs"
import {
  mockYearCompanies,
  updateAssignedMember,
  updateContactSnapshot,
} from "@/lib/mock/year-companies"
import { toConfirmationDate } from "@/lib/payment-labels"
import { SPONSORSHIP_PROGRESS_LABEL } from "@/lib/company-labels"
import type { ActivityLog, ContactMethod } from "@/types/activity-log"
import type {
  SponsorshipContent,
  SponsorshipContentAcrossYear,
  SponsorshipContentProductionDepartment,
  SponsorshipContentProductionSource,
  SponsorshipContentReviewItemResult,
  SponsorshipContentReviewResult,
  SponsorshipContentReviewWorkflow,
  SponsorshipContentStatus,
} from "@/types/sponsorship-content"
import type { Payment, PaymentAcrossYear, PaymentStatus } from "@/types/payment"
import type { ConfirmedSponsorship } from "@/types/confirmed-sponsorship"
import type {
  CompanyStatus,
  SponsorshipPhase,
  SponsorshipProgress,
  Company,
  CompanyContact,
} from "@/types/company"
import type { SponsorshipContentItemValue } from "@/components/sponsorship-content-item-fields"

/**
 * Data access for sponsorship domain.
 *
 * Modes (Issue #17):
 * - API mode (`NEXT_PUBLIC_API_BASE_URL` set): MySQL/API only. Errors propagate.
 * - Mock mode (env unset): in-memory mock data for local UI development.
 *
 * Never fall back from API failures to mock reads/writes.
 */

function enrichCompany(yc: Company): Company {
  const company = mockCompanies.find((c) => c.id === yc.companyMasterId)
  const member = mockUsers.find((u) => u.id === yc.assignedMemberId)
  const contract = mockConfirmedSponsorships.find(
    (c) => c.companyId === yc.id
  )
  return {
    ...yc,
    companyName: yc.companyName || company?.companyName || "(不明な企業)",
    companyNameKana: yc.companyNameKana || company?.companyNameKana || "",
    assignedMemberName: yc.assignedMemberName ?? member?.name ?? null,
    confirmedTotalAmount: yc.confirmedTotalAmount ?? contract?.totalAmount ?? null,
    notes: yc.notes ?? "",
  }
}

/** Backend joins Company name/kana and the assigned member onto the DTO (Issue #10). */
type ApiCompany = {
  id: string
  yearId: string
  companyMasterId: string
  companyName: string
  companyNameKana?: string
  companyStatus: CompanyStatus
  phase: SponsorshipPhase
  progress: SponsorshipProgress
  assignedMemberId: string | null
  assignedMemberName: string | null
  confirmedTotalAmount: number | string | null
  notes?: string
  postalCode?: string
  address?: string
  phoneNumber?: string
  website?: string
  contactPersonName?: string
  contactEmailOrForm?: string
  memo?: string
}

function mapApiCompany(raw: ApiCompany): Company {
  return {
    id: raw.id,
    yearId: raw.yearId,
    companyMasterId: raw.companyMasterId,
    companyName: raw.companyName,
    companyNameKana: raw.companyNameKana ?? "",
    companyStatus: raw.companyStatus,
    phase: raw.phase,
    progress: raw.progress,
    assignedMemberId: raw.assignedMemberId,
    assignedMemberName: raw.assignedMemberName,
    confirmedTotalAmount:
      raw.confirmedTotalAmount === null || raw.confirmedTotalAmount === undefined
        ? null
        : Number(raw.confirmedTotalAmount),
    notes: raw.notes ?? "",
    postalCode: raw.postalCode ?? "",
    address: raw.address ?? "",
    phoneNumber: raw.phoneNumber ?? "",
    website: raw.website ?? "",
    contactPersonName: raw.contactPersonName ?? "",
    contactEmailOrForm: raw.contactEmailOrForm ?? "",
    memo: raw.memo ?? "",
  }
}

function mapApiConfirmedSponsorship(raw: {
  id: string
  companyId: string
  confirmedDate?: string
  totalAmount: number | string
  remarks?: string
}): ConfirmedSponsorship {
  return {
    id: raw.id,
    companyId: raw.companyId,
    confirmedDate: (raw.confirmedDate ?? "").toString().slice(0, 10),
    totalAmount: Number(raw.totalAmount),
    remarks: raw.remarks ?? "",
  }
}

function mapApiSponsorshipContent(cm: {
  id: string
  contractId: string
  sponsorshipMenuId: string
  quantity: number
  unitPrice: number | string
  isGoodsSponsorship: boolean
  productionSource?: string
  productionDepartment?: string | null
  status: string
  driveFolderId?: string
  driveUrl?: string
  driveFileName?: string
  files?: Array<{
    id: string
    contractMenuId?: string
    submissionId?: string | null
    uploadedById?: string | null
    driveFileId?: string | null
    driveUrl: string
    driveFileName: string
    createdAt?: string
    updatedAt?: string
  }>
  fileCount?: number
  isSubmitted?: boolean
  allowUpload?: boolean
  allowDelete?: boolean
  allowReview?: boolean
  allowStatusChange?: boolean
  currentSubmission?: SponsorshipContent["currentSubmission"]
  reviewIndicator?: SponsorshipContent["reviewIndicator"]
  remarks?: string
}): SponsorshipContent {
  const files = cm.files ?? (cm.driveUrl
    ? [{
        id: `legacy-${cm.id}`,
        contractMenuId: cm.id,
        driveFileId: null,
        driveUrl: cm.driveUrl,
        driveFileName: cm.driveFileName ?? "資料",
      }]
    : [])
  const isSubmitted = cm.isSubmitted ?? files.length > 0
  return {
    id: cm.id,
    confirmedSponsorshipId: cm.contractId,
    sponsorshipMenuId: cm.sponsorshipMenuId,
    quantity: cm.quantity,
    unitPrice: Number(cm.unitPrice),
    isGoodsSponsorship: cm.isGoodsSponsorship,
    // An empty string (stored before Issue #162) also means "none".
    productionSource:
      (cm.productionSource as SponsorshipContent["productionSource"]) || null,
    productionDepartment:
      (cm.productionDepartment as SponsorshipContentProductionDepartment | null) ?? null,
    status: cm.status as SponsorshipContent["status"],
    driveFolderId: cm.driveFolderId ?? null,
    files: files.map((file) => ({
      ...file,
      sponsorshipContentId: file.contractMenuId ?? cm.id,
      submissionId: file.submissionId ?? null,
      uploadedById: file.uploadedById ?? null,
      driveFileId: file.driveFileId ?? null,
    })),
    fileCount: cm.fileCount ?? files.length,
    isSubmitted,
    allowUpload: cm.allowUpload ?? true,
    allowDelete: cm.allowDelete ?? true,
    allowReview: cm.allowReview ?? false,
    allowStatusChange: cm.allowStatusChange ?? false,
    currentSubmission: cm.currentSubmission ?? null,
    reviewIndicator: cm.reviewIndicator ?? "NONE",
    driveUrl: files[0]?.driveUrl ?? null,
    driveFileName: files[0]?.driveFileName ?? null,
    remarks: cm.remarks ?? "",
  }
}

export async function listCompaniesByYear(
  yearId: string
): Promise<Company[]> {
  if (isApiEnabled()) {
    const list = await apiFetch<ApiCompany[]>(
      `/years/${yearId}/companies`
    )
    return list.map(mapApiCompany)
  }
  return mockYearCompanies
    .filter((yc) => yc.yearId === yearId)
    .map(enrichCompany)
}

export async function listActivityLogsByCompany(
  companyId: string
): Promise<ActivityLog[]> {
  if (isApiEnabled()) {
    return apiFetch<ActivityLog[]>(`/companies/${companyId}/activity-logs`)
  }
  return listMockActivityLogs(companyId)
}

export async function createManualNote(
  companyId: string,
  input: {
    contactMethod: ContactMethod
    message: string
    nextContactDate?: string | null
  }
): Promise<ActivityLog> {
  return apiFetch<ActivityLog>(
    `/companies/${companyId}/activity-logs`,
    {
      method: "POST",
      body: JSON.stringify(input),
    }
  )
}

export async function updateManualNote(
  id: string,
  input: {
    contactMethod?: ContactMethod
    message?: string
    nextContactDate?: string | null
  }
): Promise<ActivityLog> {
  return apiFetch<ActivityLog>(`/activity-logs/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  })
}

export async function deleteManualNote(id: string): Promise<void> {
  await apiFetch(`/activity-logs/${id}`, { method: "DELETE" })
}

export async function getCompany(
  id: string
): Promise<Company | null> {
  if (isApiEnabled()) {
    try {
      const raw = await apiFetch<ApiCompany>(`/companies/${id}`)
      return mapApiCompany(raw)
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  const yc = mockYearCompanies.find((row) => row.id === id)
  return yc ? enrichCompany(yc) : null
}

export { getCompanyMaster } from "@/lib/data/companies"

export async function getConfirmedSponsorshipByCompany(
  companyId: string
): Promise<ConfirmedSponsorship | null> {
  if (isApiEnabled()) {
    try {
      const raw = await apiFetch<{
        id: string
        companyId: string
        confirmedDate?: string
        totalAmount: number | string
        remarks?: string
      }>(`/companies/${companyId}/confirmed-sponsorship`)
      return mapApiConfirmedSponsorship(raw)
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  return (
    mockConfirmedSponsorships.find(
      (c) => c.companyId === companyId
    ) ?? null
  )
}

export async function listSponsorshipContents(
  confirmedSponsorshipId: string
): Promise<SponsorshipContent[]> {
  if (isApiEnabled()) {
    const list = await apiFetch<
      Array<{
        id: string
        contractId: string
        sponsorshipMenuId: string
        quantity: number
        unitPrice: number | string
        isGoodsSponsorship: boolean
        productionSource?: string
        status: string
        driveFolderId?: string
        driveUrl?: string
        driveFileName?: string
        remarks?: string
      }>
    >(`/confirmed-sponsorships/${confirmedSponsorshipId}/sponsorship-contents`)
    return list.map(mapApiSponsorshipContent)
  }
  return mockSponsorshipContents.filter((sc) => sc.confirmedSponsorshipId === confirmedSponsorshipId)
}

export type SponsorshipContentAcrossYearFilters = {
  companyName?: string
  sponsorshipMenuId?: string
  status?: SponsorshipContentStatus
  productionSource?: SponsorshipContentProductionSource
  productionDepartment?: SponsorshipContentProductionDepartment
}

/**
 * Cross-contract view of every Contract Menu in a Year, joined with its
 * Company / Sponsorship Menu (spec/frontend.md#Contract Menu List,
 * #Ad Material Progress; spec/api.md#List Contract Menus Across a Year).
 */
export async function listSponsorshipContentsAcrossYear(
  yearId: string,
  filters: SponsorshipContentAcrossYearFilters = {}
): Promise<SponsorshipContentAcrossYear[]> {
  if (isApiEnabled()) {
    const params = new URLSearchParams()
    if (filters.companyName) params.set("companyName", filters.companyName)
    if (filters.sponsorshipMenuId)
      params.set("sponsorshipMenuId", filters.sponsorshipMenuId)
    if (filters.status) params.set("status", filters.status)
    if (filters.productionSource)
      params.set("productionSource", filters.productionSource)
    if (filters.productionDepartment)
      params.set("productionDepartment", filters.productionDepartment)
    const qs = params.toString()
    const list = await apiFetch<
      Array<{
        id: string
        contractId: string
        sponsorshipMenuId: string
        quantity: number
        unitPrice: number | string
        isGoodsSponsorship: boolean
        productionSource?: string
        productionDepartment?: string | null
        status: string
        driveFolderId?: string
        driveUrl?: string
        driveFileName?: string
        remarks?: string
        companyName: string
        companyId: string
        assignedMemberId?: string | null
        assignedMemberName?: string | null
        sponsorshipMenuName: string
      }>
    >(`/years/${yearId}/sponsorship-contents${qs ? `?${qs}` : ""}`)
    return list.map((cm) => ({
      ...mapApiSponsorshipContent(cm),
      companyName: cm.companyName,
      companyId: cm.companyId,
      assignedMemberId: cm.assignedMemberId ?? null,
      assignedMemberName: cm.assignedMemberName ?? null,
      sponsorshipMenuName: cm.sponsorshipMenuName,
    }))
  }

  return mockSponsorshipContents
    .map((cm): SponsorshipContentAcrossYear | null => {
      const contract = mockConfirmedSponsorships.find(
        (c) => c.id === cm.confirmedSponsorshipId
      )
      if (!contract) return null
      const yc = mockYearCompanies.find(
        (row) => row.id === contract.companyId
      )
      if (!yc || yc.yearId !== yearId) return null
      const menu = mockSponsorshipMenus.find(
        (m) => m.id === cm.sponsorshipMenuId
      )
      return {
        ...cm,
        companyName: yc.companyName,
        companyId: yc.id,
        assignedMemberId: yc.assignedMemberId ?? null,
        assignedMemberName: yc.assignedMemberName ?? null,
        sponsorshipMenuName: menu?.name ?? "(不明なメニュー)",
      }
    })
    .filter((cm): cm is SponsorshipContentAcrossYear => cm !== null)
    .filter(
      (cm) =>
        !filters.companyName ||
        cm.companyName.toLowerCase().includes(filters.companyName.toLowerCase())
    )
    .filter(
      (cm) =>
        !filters.sponsorshipMenuId ||
        cm.sponsorshipMenuId === filters.sponsorshipMenuId
    )
    .filter((cm) => !filters.status || cm.status === filters.status)
    .filter(
      (cm) =>
        !filters.productionSource || cm.productionSource === filters.productionSource
    )
    .filter(
      (cm) =>
        !filters.productionDepartment ||
        cm.productionDepartment === filters.productionDepartment
    )
}

/**
 * PATCH /sponsorship-contents/{id} (spec/api.md#Update Contract Menu) — edits
 * quantity / unitPrice / isGoodsSponsorship / productionSource? after creation.
 */
export async function updateSponsorshipContent(
  id: string,
  patch: {
    quantity?: number
    unitPrice?: number
    isGoodsSponsorship?: boolean
    productionSource?: SponsorshipContentProductionSource | null
  }
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/sponsorship-contents/${id}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    })
    return mapApiSponsorshipContent(updated)
  }

  const existing = mockSponsorshipContents.find((cm) => cm.id === id)
  if (!existing) throw new Error("contract menu not found")

  const nextIsGoods =
    patch.isGoodsSponsorship ?? existing.isGoodsSponsorship
  const next: Partial<SponsorshipContent> = { ...patch }
  if (nextIsGoods) {
    next.unitPrice = 0
    next.isGoodsSponsorship = true
  }
  const nextQuantity = next.quantity ?? existing.quantity
  const nextUnitPrice = next.unitPrice ?? existing.unitPrice

  let updated: SponsorshipContent = existing
  syncMockConfirmedSponsorshipTotal(
    existing.confirmedSponsorshipId,
    mockSponsorshipContents.map((cm) =>
      cm.id === id ? { ...cm, quantity: nextQuantity, unitPrice: nextUnitPrice } : cm
    ),
    () => {
      updated = updateMockSponsorshipContent(id, next)
    }
  )

  const changes: string[] = []
  if (nextQuantity !== existing.quantity) {
    changes.push(`数量を「${existing.quantity}」から「${nextQuantity}」に`)
  }
  if (nextUnitPrice !== existing.unitPrice) {
    changes.push(`単価を「${formatYen(existing.unitPrice)}」から「${formatYen(nextUnitPrice)}」に`)
  }
  if (changes.length > 0) {
    addSponsorshipContentLog(
      existing.confirmedSponsorshipId,
      "CONTRACT_MENU_UPDATED",
      `「${sponsorshipMenuName(existing.sponsorshipMenuId)}」の${changes.join("、")}更新`
    )
  }
  return updated
}

function formatYen(amount: number): string {
  return `¥${amount.toLocaleString("ja-JP")}`
}

function sponsorshipMenuName(sponsorshipMenuId: string): string {
  return (
    mockSponsorshipMenus.find((menu) => menu.id === sponsorshipMenuId)?.name ??
    "協賛メニュー"
  )
}

function addSponsorshipContentLog(
  confirmedSponsorshipId: string,
  eventType: "CONTRACT_MENU_ADDED" | "CONTRACT_MENU_UPDATED" | "CONTRACT_MENU_REMOVED",
  message: string
) {
  const contract = mockConfirmedSponsorships.find((c) => c.id === confirmedSponsorshipId)
  if (contract) {
    addMockActivityLog({ companyId: contract.companyId, eventType, message })
  }
}

/**
 * Mock stand-in for the server's total recalculation
 * (spec/api.md#Update Contract → Payment synchronization): the total is the
 * sum of `nextMenus` for the contract; a CONFIRMED Payment that would change
 * is rejected before `apply` runs; a WAITING Payment follows the total, or is
 * removed when the total becomes 0.
 */
function syncMockConfirmedSponsorshipTotal(
  confirmedSponsorshipId: string,
  nextMenus: SponsorshipContent[],
  apply: () => void
) {
  const total = nextMenus
    .filter((cm) => cm.confirmedSponsorshipId === confirmedSponsorshipId)
    .reduce((sum, cm) => sum + cm.quantity * cm.unitPrice, 0)
  const paymentIndex = mockPayments.findIndex((p) => p.confirmedSponsorshipId === confirmedSponsorshipId)
  const payment = paymentIndex >= 0 ? mockPayments[paymentIndex] : null
  if (payment?.status === "CONFIRMED" && payment.amount !== total) {
    throw new ApiError(
      409,
      "confirmed payment amount would no longer match contract total",
      "CONFLICT"
    )
  }
  apply()
  if (payment?.status === "WAITING") {
    if (total === 0) {
      mockPayments.splice(paymentIndex, 1)
      const contract = mockConfirmedSponsorships.find((c) => c.id === confirmedSponsorshipId)
      if (contract) {
        addMockActivityLog({
          companyId: contract.companyId,
          eventType: "PAYMENT_REMOVED",
          message: `契約金額が0円になったため入金を削除（請求額 ${formatYen(payment.amount)}）`,
        })
      }
    } else {
      payment.amount = total
    }
  }
  updateConfirmedSponsorshipTotalAmount(confirmedSponsorshipId, total)
}

/** PATCH /sponsorship-contents/{id}/status (spec/api.md#Update Contract Menu Status). */
export async function updateSponsorshipContentStatus(
  id: string,
  status: SponsorshipContentStatus,
  acknowledgeAutomaticState = false
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/sponsorship-contents/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status, acknowledgeAutomaticState }),
    })
    return mapApiSponsorshipContent(updated)
  }
  return updateMockSponsorshipContent(id, { status })
}

/** PATCH /sponsorship-contents/{id}/production-department. */
export async function updateSponsorshipContentProductionDepartment(
  id: string,
  productionDepartment: SponsorshipContentProductionDepartment | null
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      productionDepartment?: string | null
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/sponsorship-contents/${id}/production-department`, {
      method: "PATCH",
      body: JSON.stringify({ productionDepartment }),
    })
    return mapApiSponsorshipContent(updated)
  }
  return updateMockSponsorshipContent(id, { productionDepartment })
}

/**
 * PATCH /sponsorship-contents/{id}/production (spec/api.md#Upload Production
 * Information). Registering a Drive folder always finalizes the item —
 * the backend sets `status` to `SUBMITTED` as part of this call, it is
 * never a plain metadata edit.
 */
export async function updateSponsorshipContentProduction(
  id: string,
  input: { driveFolderUrl: string; remarks: string }
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/sponsorship-contents/${id}/production`, {
      method: "PATCH",
      body: JSON.stringify(input),
    })
    return mapApiSponsorshipContent(updated)
  }
  const current = mockSponsorshipContents.find((menu) => menu.id === id)
  const files = [
    ...(current?.files ?? []),
    {
      id: crypto.randomUUID(),
      sponsorshipContentId: id,
      driveFileId: null,
      driveUrl: input.driveFolderUrl,
      driveFileName: "資料",
    },
  ]
  return updateMockSponsorshipContent(id, {
    files,
    fileCount: files.length,
    isSubmitted: true,
    driveUrl: files[0].driveUrl,
    driveFileName: files[0].driveFileName,
    remarks: input.remarks,
    status: "PROVISIONAL_SUBMITTED",
  })
}

/**
 * POST /sponsorship-contents/{id}/drive-upload - Uploads a file to Google Drive and sets production type/submits
 */
export async function uploadSponsorshipContentToDrive(
  id: string,
  files: File[],
  folderId: string,
  category?: string
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const formData = new FormData()
    files.forEach((file, index) => {
      // The first file keeps the legacy key so a rolling deployment remains
      // compatible with the former single-file API. New servers also accept
      // additional repeated `files` parts.
      formData.append(index === 0 ? "file" : "files", file)
    })
    formData.append("folderId", folderId)
    if (category) {
      formData.append("category", category)
    }

    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/sponsorship-contents/${id}/drive-upload`, {
      method: "POST",
      body: formData,
    })
    return mapApiSponsorshipContent(updated)
  }
  return updateMockSponsorshipContent(id, {
    files: [
      ...((mockSponsorshipContents.find((menu) => menu.id === id)?.files) ?? []),
      ...files.map((file) => ({
        id: crypto.randomUUID(),
        sponsorshipContentId: id,
        driveFileId: null,
        driveUrl: "http://mock.drive.url",
        driveFileName: file.name,
      })),
    ],
    fileCount:
      (mockSponsorshipContents.find((menu) => menu.id === id)?.fileCount ?? 0) +
      files.length,
    isSubmitted: true,
    status: "PROVISIONAL_SUBMITTED",
  })
}

export async function deleteSponsorshipContentDriveFile(
  sponsorshipContentId: string,
  fileId: string
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const updated = await apiFetch<Parameters<typeof mapApiSponsorshipContent>[0]>(
      `/sponsorship-contents/${sponsorshipContentId}/production/files/${fileId}`,
      { method: "DELETE" }
    )
    return mapApiSponsorshipContent(updated)
  }

  const current = mockSponsorshipContents.find((menu) => menu.id === sponsorshipContentId)
  if (!current) throw new Error("sponsorship content not found")
  const files = current.files.filter((file) => file.id !== fileId)
  return updateMockSponsorshipContent(sponsorshipContentId, {
    files,
    fileCount: files.length,
    isSubmitted: files.length > 0,
    status: files.length > 0 ? "PROVISIONAL_SUBMITTED" : "WAITING",
    driveUrl: files[0]?.driveUrl ?? null,
    driveFileName: files[0]?.driveFileName ?? null,
  })
}

export async function getSponsorshipContentReviewWorkflow(
  sponsorshipContentId: string
): Promise<SponsorshipContentReviewWorkflow> {
  if (!isApiEnabled()) {
    return { checklist: [], submissions: [], events: [] }
  }
  const workflow = await apiFetch<SponsorshipContentReviewWorkflow>(
    `/sponsorship-contents/${sponsorshipContentId}/review-workflow`
  )
  return normalizeSponsorshipContentReviewWorkflow(workflow)
}

function normalizeSponsorshipContentReviewWorkflow(
  workflow: SponsorshipContentReviewWorkflow
): SponsorshipContentReviewWorkflow {
  return {
    ...workflow,
    checklist: workflow.checklist ?? [],
    submissions: (workflow.submissions ?? []).map((submission) => ({
      ...submission,
      reviewNote: submission.reviewNote ?? null,
      files: submission.files ?? [],
      reviews: (submission.reviews ?? []).map((review) => ({
        ...review,
        items: review.items ?? [],
      })),
    })),
    events: workflow.events ?? [],
  }
}

export async function reviewSponsorshipContentSubmission(
  sponsorshipContentId: string,
  submissionId: string,
  files: Array<{
    fileId: string
    items: Record<string, SponsorshipContentReviewItemResult>
  }>,
  note = ""
): Promise<SponsorshipContentReviewResult> {
  const result = await apiFetch<SponsorshipContentReviewResult>(
    `/sponsorship-contents/${sponsorshipContentId}/submissions/${submissionId}/review`,
    {
      method: "POST",
      body: JSON.stringify({ files, note }),
    }
  )
  return {
    ...result,
    workflow: normalizeSponsorshipContentReviewWorkflow(result.workflow),
  }
}

export async function getPaymentByConfirmedSponsorship(
  confirmedSponsorshipId: string
): Promise<Payment | null> {
  if (isApiEnabled()) {
    try {
      const raw = await apiFetch<{
        id: string
        contractId: string
        amount: number | string
        receivedAmount?: number | string | null
        remarks?: string | null
        status: string
        confirmedAt?: string | null
        confirmedById?: string | null
        confirmedByName?: string | null
      }>(`/confirmed-sponsorships/${confirmedSponsorshipId}/payment`)
      return {
        id: raw.id,
        confirmedSponsorshipId: raw.contractId,
        amount: Number(raw.amount),
        receivedAmount:
          raw.receivedAmount == null ? null : Number(raw.receivedAmount),
        remarks: raw.remarks ?? "",
        status: raw.status as Payment["status"],
        confirmedAt: toConfirmationDate(raw.confirmedAt),
        confirmedById: raw.confirmedById ?? null,
        confirmedByName: raw.confirmedByName ?? null,
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  return mockPayments.find((p) => p.confirmedSponsorshipId === confirmedSponsorshipId) ?? null
}

export type PaymentAcrossYearFilters = {
  status?: PaymentStatus
}

/**
 * Cross-contract view of every Payment in a Year, joined with its Company
 * (spec/frontend.md#Finance Management, #Dashboard; spec/api.md#List
 * Payments Across a Year).
 */
export async function listPaymentsByYear(
  yearId: string,
  filters: PaymentAcrossYearFilters = {}
): Promise<PaymentAcrossYear[]> {
  if (isApiEnabled()) {
    const params = new URLSearchParams()
    if (filters.status) params.set("status", filters.status)
    const qs = params.toString()
    const list = await apiFetch<
      Array<{
        id: string
        contractId: string
        amount: number | string
        receivedAmount?: number | string | null
        remarks?: string | null
        status: string
        confirmedAt?: string | null
        confirmedById?: string | null
        confirmedByName?: string | null
        companyName: string
        companyNameKana?: string
        companyId: string
        assignedMemberName?: string | null
      }>
    >(`/years/${yearId}/payments${qs ? `?${qs}` : ""}`)
    return list.map((p) => ({
      id: p.id,
      confirmedSponsorshipId: p.contractId,
      amount: Number(p.amount),
      receivedAmount:
        p.receivedAmount == null ? null : Number(p.receivedAmount),
      remarks: p.remarks ?? "",
      status: p.status as PaymentStatus,
      confirmedAt: toConfirmationDate(p.confirmedAt),
      confirmedById: p.confirmedById ?? null,
      confirmedByName: p.confirmedByName ?? null,
      companyName: p.companyName,
      companyNameKana: p.companyNameKana ?? "",
      companyId: p.companyId,
      assignedMemberName: p.assignedMemberName ?? null,
    }))
  }

  return mockPayments
    .map((p): PaymentAcrossYear | null => {
      const contract = mockConfirmedSponsorships.find(
        (c) => c.id === p.confirmedSponsorshipId
      )
      if (!contract) return null
      const yc = mockYearCompanies.find(
        (row) => row.id === contract.companyId
      )
      if (!yc || yc.yearId !== yearId) return null
      return {
        ...p,
        companyName: yc.companyName,
        companyNameKana:
          mockCompanies.find((c) => c.id === yc.companyMasterId)?.companyNameKana ??
          "",
        companyId: yc.id,
        assignedMemberName: yc.assignedMemberName,
      }
    })
    .filter((p): p is PaymentAcrossYear => p !== null)
    .filter((p) => !filters.status || p.status === filters.status)
}

/**
 * PATCH /payments/{id} (spec/api.md#Update Payment Status). confirmedAt/
 * confirmedById are set/cleared server-side from the authenticated user —
 * never sent in the request body.
 */
export async function updatePayment(
  id: string,
  changes: {
    status?: PaymentStatus
    receivedAmount?: number | null
    remarks?: string
  }
): Promise<Payment> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      amount: number | string
      receivedAmount?: number | string | null
      remarks?: string | null
      status: string
      confirmedAt?: string | null
      confirmedById?: string | null
    }>(`/payments/${id}`, {
      method: "PATCH",
      body: JSON.stringify(changes),
    })
    return {
      id: updated.id,
      confirmedSponsorshipId: updated.contractId,
      amount: Number(updated.amount),
      receivedAmount:
        updated.receivedAmount == null ? null : Number(updated.receivedAmount),
      remarks: updated.remarks ?? "",
      status: updated.status as PaymentStatus,
      confirmedAt: toConfirmationDate(updated.confirmedAt),
      confirmedById: updated.confirmedById ?? null,
      confirmedByName: null,
    }
  }
  const currentUser =
    changes.status === "CONFIRMED" ? getMockSignedInUser() : null
  const currentUserId = currentUser?.id ?? null
  const currentUserName = currentUser?.name ?? null
  return updateMockPayment(id, changes, currentUserId, currentUserName)
}

export { listSponsorshipMenus } from "@/lib/data/sponsorship-menus"

export { listUsers } from "@/lib/data/users"

export async function assignMember(
  companyId: string,
  userId: string | null
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/companies/${companyId}/assignments`, {
      method: "POST",
      body: JSON.stringify({ userId }),
    })
    return
  }
  updateAssignedMember(companyId, userId)
  addMockActivityLog({
    companyId,
    eventType: "ASSIGNMENT_UPDATED",
    message: userId ? "担当メンバーを更新" : "担当メンバーを未割当に変更",
  })
}

export async function updateCompanyProgress(
  companyId: string,
  progress: SponsorshipProgress
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/companies/${companyId}/progress`, {
      method: "PATCH",
      body: JSON.stringify({ progress }),
    })
    return
  }
  const yc = mockYearCompanies.find((row) => row.id === companyId)
  if (yc) {
    yc.progress = progress
    addMockActivityLog({
      companyId,
      eventType: "PROGRESS_UPDATED",
      message: `進捗を「${SPONSORSHIP_PROGRESS_LABEL[progress]}」に更新`,
    })
  }
}

export async function updateCompanyStatus(
  companyId: string,
  companyStatus: CompanyStatus
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/companies/${companyId}/company-status`, {
      method: "PATCH",
      body: JSON.stringify({ companyStatus }),
    })
    return
  }
  const yc = mockYearCompanies.find((row) => row.id === companyId)
  if (yc) yc.companyStatus = companyStatus
}

export async function updateCompanyPhase(
  companyId: string,
  phase: SponsorshipPhase
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/companies/${companyId}/phase`, {
      method: "PATCH",
      body: JSON.stringify({ phase }),
    })
    return
  }
  const yc = mockYearCompanies.find((row) => row.id === companyId)
  if (yc) yc.phase = phase
}

export async function updateCompanyContact(
  companyId: string,
  contact: CompanyContact
): Promise<Company> {
  if (isApiEnabled()) {
    const raw = await apiFetch<ApiCompany>(
      `/companies/${companyId}/company-contact`,
      {
        method: "PATCH",
        body: JSON.stringify(contact),
      }
    )
    return mapApiCompany(raw)
  }
  const yc = updateContactSnapshot(companyId, contact)
  if (!yc) {
    throw new Error("company not found")
  }
  const company = mockCompanies.find((c) => c.id === yc.companyMasterId)
  if (company) {
    company.postalCode = contact.postalCode
    company.address = contact.address
    company.phoneNumber = contact.phoneNumber
    company.website = contact.website
    company.contactPersonName = contact.contactPersonName
    company.contactEmailOrForm = contact.contactEmailOrForm
    company.memo = contact.memo
    company.updatedAt = new Date().toISOString()
  }
  return enrichCompany(yc)
}

/**
 * POST /companies/{id}/confirmed-sponsorship (spec/api.md#Create Confirmed Sponsorship) — the
 * confirmed sponsorship and every Sponsorship Content in one request. The server creates all or
 * nothing and calculates totalAmount; the client never sends a total.
 */
export async function createConfirmedSponsorshipWithContents(
  companyId: string,
  input: {
    confirmedDate: string
    remarks: string
    items: SponsorshipContentItemValue[]
  }
): Promise<ConfirmedSponsorship> {
  const items = input.items.filter((item) => item.sponsorshipMenuId)

  if (isApiEnabled()) {
    const contract = await apiFetch<{
      id: string
      companyId: string
      confirmedDate?: string
      totalAmount: number | string
      remarks?: string
    }>(`/companies/${companyId}/confirmed-sponsorship`, {
      method: "POST",
      body: JSON.stringify({
        confirmedDate: input.confirmedDate,
        remarks: input.remarks,
        sponsorshipContents: items.map(sponsorshipContentRequestBody),
      }),
    })
    return mapApiConfirmedSponsorship(contract)
  }

  if (items.length === 0) {
    throw new ApiError(400, "sponsorshipContents must contain at least one item", "INVALID_REQUEST")
  }
  if (mockConfirmedSponsorships.some((c) => c.companyId === companyId)) {
    throw new ApiError(409, "contract already exists for this Company", "CONFLICT")
  }
  const yc = mockYearCompanies.find((row) => row.id === companyId)
  const confirmedSponsorshipId = crypto.randomUUID()
  const menus = items.map((item) => newMockSponsorshipContent(confirmedSponsorshipId, item))
  const total = menus.reduce((sum, cm) => sum + cm.quantity * cm.unitPrice, 0)
  const contract: ConfirmedSponsorship = {
    id: confirmedSponsorshipId,
    companyId,
    confirmedDate: input.confirmedDate,
    totalAmount: total,
    remarks: input.remarks,
  }
  addConfirmedSponsorship(contract)
  menus.forEach(addSponsorshipContent)
  const lines = menus.map(
    (cm) =>
      `${sponsorshipMenuName(cm.sponsorshipMenuId)} ×${cm.quantity}${cm.isGoodsSponsorship ? "（物品協賛）" : ""}`
  )
  addMockActivityLog({
    companyId,
    eventType: "CONTRACT_CREATED",
    message: `契約を作成（${lines.join("、")}、合計 ${formatYen(total)}）`,
  })
  if (yc && yc.progress !== "CONFIRMED") {
    addMockActivityLog({
      companyId,
      eventType: "PROGRESS_UPDATED",
      message: `進捗を「${SPONSORSHIP_PROGRESS_LABEL[yc.progress]}」から「${SPONSORSHIP_PROGRESS_LABEL.CONFIRMED}」に更新`,
    })
  }
  if (yc) yc.progress = "CONFIRMED"
  return contract
}

function sponsorshipContentRequestBody(item: SponsorshipContentItemValue) {
  return {
    sponsorshipMenuId: item.sponsorshipMenuId,
    quantity: item.quantity,
    unitPrice: item.isGoodsSponsorship ? 0 : item.unitPrice,
    isGoodsSponsorship: item.isGoodsSponsorship,
    productionSource: item.productionSource,
  }
}

function newMockSponsorshipContent(
  confirmedSponsorshipId: string,
  item: SponsorshipContentItemValue
): SponsorshipContent {
  return {
    id: crypto.randomUUID(),
    confirmedSponsorshipId,
    sponsorshipMenuId: item.sponsorshipMenuId,
    quantity: item.quantity,
    unitPrice: item.isGoodsSponsorship ? 0 : item.unitPrice,
    isGoodsSponsorship: item.isGoodsSponsorship,
    productionSource: item.productionSource,
    productionDepartment: null,
    status: "WAITING",
    driveFolderId: null,
    files: [],
    fileCount: 0,
    isSubmitted: false,
    allowUpload: true,
    allowDelete: true,
    driveUrl: null,
    driveFileName: null,
    remarks: "",
  }
}

export async function addSponsorshipContentToConfirmedSponsorship(
  confirmedSponsorshipId: string,
  item: SponsorshipContentItemValue
): Promise<SponsorshipContent> {
  if (isApiEnabled()) {
    const created = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionSource?: string
      status: string
      driveUrl?: string
      remarks?: string
    }>(`/confirmed-sponsorships/${confirmedSponsorshipId}/sponsorship-contents`, {
      method: "POST",
      body: JSON.stringify(sponsorshipContentRequestBody(item)),
    })
    return mapApiSponsorshipContent(created)
  }

  const menu = newMockSponsorshipContent(confirmedSponsorshipId, item)
  syncMockConfirmedSponsorshipTotal(confirmedSponsorshipId, [...mockSponsorshipContents, menu], () =>
    addSponsorshipContent(menu)
  )
  const menuName = sponsorshipMenuName(menu.sponsorshipMenuId)
  addSponsorshipContentLog(
    confirmedSponsorshipId,
    "CONTRACT_MENU_ADDED",
    menu.isGoodsSponsorship
      ? `「${menuName}」を物品協賛として追加（数量 ${menu.quantity}）`
      : `「${menuName}」を追加（数量 ${menu.quantity}、単価 ${formatYen(menu.unitPrice)}）`
  )
  return menu
}

/**
 * DELETE /sponsorship-contents/{id} (spec/api.md#Delete Contract Menu) — removes a
 * Contract Menu and recalculates the parent Contract's totalAmount.
 * Administrator only; callers must gate the action with
 * `canAccess(roles, ["ADMINISTRATOR"])` to match the backend's RequireRoles.
 */
export async function deleteSponsorshipContent(id: string): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/sponsorship-contents/${id}`, { method: "DELETE" })
    return
  }
  const existing = mockSponsorshipContents.find((cm) => cm.id === id)
  if (!existing) return
  syncMockConfirmedSponsorshipTotal(
    existing.confirmedSponsorshipId,
    mockSponsorshipContents.filter((cm) => cm.id !== id),
    () => {
      removeMockSponsorshipContent(id)
    }
  )
  addSponsorshipContentLog(
    existing.confirmedSponsorshipId,
    "CONTRACT_MENU_REMOVED",
    `「${sponsorshipMenuName(existing.sponsorshipMenuId)}」を削除`
  )
}

export async function createPayment(confirmedSponsorshipId: string): Promise<Payment> {
  if (isApiEnabled()) {
    const raw = await apiFetch<{
      id: string
      contractId: string
      amount: number | string
      status: string
    }>(`/confirmed-sponsorships/${confirmedSponsorshipId}/payment`, { method: "POST", body: "{}" })
    return {
      id: raw.id,
      confirmedSponsorshipId: raw.contractId,
      amount: Number(raw.amount),
      receivedAmount: null,
      remarks: "",
      status: raw.status as Payment["status"],
      confirmedAt: null,
      confirmedById: null,
      confirmedByName: null,
    }
  }

  const contract = mockConfirmedSponsorships.find((c) => c.id === confirmedSponsorshipId)
  if (!contract) {
    throw new ApiError(404, "confirmed sponsorship not found", "NOT_FOUND")
  }
  if (
    !mockSponsorshipContents.some((cm) => cm.confirmedSponsorshipId === confirmedSponsorshipId) ||
    contract.totalAmount <= 0
  ) {
    throw new ApiError(409, "cannot create payment for this confirmed sponsorship", "CONFLICT")
  }
  if (mockPayments.some((p) => p.confirmedSponsorshipId === confirmedSponsorshipId)) {
    throw new Error("payment already exists")
  }
  const payment: Payment = {
    id: crypto.randomUUID(),
    confirmedSponsorshipId,
    amount: contract.totalAmount,
    receivedAmount: null,
    remarks: "",
    status: "WAITING",
    confirmedAt: null,
    confirmedById: null,
    confirmedByName: null,
  }
  mockPayments.push(payment)
  return payment
}
