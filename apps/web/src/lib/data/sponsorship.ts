import { apiFetch, isApiEnabled, ApiError } from "@/lib/api/client"
import { getMockSignedInUser } from "@/lib/auth/mock-session"
import { mockCompanies } from "@/lib/mock/companies"
import {
  addContractMenu,
  mockContractMenus,
  removeContractMenu as removeMockContractMenu,
  updateContractMenu as updateMockContractMenu,
} from "@/lib/mock/contract-menus"
import {
  addSponsorshipContract,
  mockSponsorshipContracts,
  updateContractTotalAmount,
} from "@/lib/mock/sponsorship-contracts"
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
  mockYearlyCompanies,
  updateAssignedMember,
  updateContactSnapshot,
} from "@/lib/mock/yearly-companies"
import { toConfirmationDate } from "@/lib/payment-labels"
import { SPONSORSHIP_PROGRESS_LABEL } from "@/lib/yearly-company-labels"
import type { ActivityLog, ContactMethod } from "@/types/activity-log"
import type {
  ContractMenu,
  ContractMenuAcrossYear,
  ContractMenuProductionDepartment,
  ContractMenuProductionType,
  ContractMenuReviewItemResult,
  ContractMenuReviewResult,
  ContractMenuReviewWorkflow,
  ContractMenuStatus,
} from "@/types/contract-menu"
import type { Payment, PaymentAcrossYear, PaymentStatus } from "@/types/payment"
import type { SponsorshipContract } from "@/types/sponsorship-contract"
import type {
  CompanyStatus,
  SponsorshipPhase,
  SponsorshipProgress,
  YearlyCompany,
  YearlyCompanyContact,
} from "@/types/yearly-company"
import type { ContractMenuItemValue } from "@/components/contract-menu-item-fields"

/**
 * Data access for sponsorship domain.
 *
 * Modes (Issue #17):
 * - API mode (`NEXT_PUBLIC_API_BASE_URL` set): MySQL/API only. Errors propagate.
 * - Mock mode (env unset): in-memory mock data for local UI development.
 *
 * Never fall back from API failures to mock reads/writes.
 */

function enrichYearlyCompany(yc: YearlyCompany): YearlyCompany {
  const company = mockCompanies.find((c) => c.id === yc.companyId)
  const member = mockUsers.find((u) => u.id === yc.assignedMemberId)
  const contract = mockSponsorshipContracts.find(
    (c) => c.yearlyCompanyId === yc.id
  )
  return {
    ...yc,
    companyName: yc.companyName || company?.companyName || "(不明な企業)",
    companyNameKana: yc.companyNameKana || company?.companyNameKana || "",
    assignedMemberName: yc.assignedMemberName ?? member?.name ?? null,
    contractTotalAmount: yc.contractTotalAmount ?? contract?.totalAmount ?? null,
    notes: yc.notes ?? "",
  }
}

/** Backend joins Company name/kana and the assigned member onto the DTO (Issue #10). */
type ApiYearlyCompany = {
  id: string
  yearId: string
  companyId: string
  companyName: string
  companyNameKana?: string
  companyStatus: CompanyStatus
  phase: SponsorshipPhase
  progress: SponsorshipProgress
  assignedMemberId: string | null
  assignedMemberName: string | null
  contractTotalAmount: number | string | null
  notes?: string
  postalCode?: string
  address?: string
  phoneNumber?: string
  website?: string
  contactPersonName?: string
  contactEmailOrForm?: string
  memo?: string
}

function mapApiYearlyCompany(raw: ApiYearlyCompany): YearlyCompany {
  return {
    id: raw.id,
    yearId: raw.yearId,
    companyId: raw.companyId,
    companyName: raw.companyName,
    companyNameKana: raw.companyNameKana ?? "",
    companyStatus: raw.companyStatus,
    phase: raw.phase,
    progress: raw.progress,
    assignedMemberId: raw.assignedMemberId,
    assignedMemberName: raw.assignedMemberName,
    contractTotalAmount:
      raw.contractTotalAmount === null || raw.contractTotalAmount === undefined
        ? null
        : Number(raw.contractTotalAmount),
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

function mapApiContract(raw: {
  id: string
  yearlyCompanyId: string
  contractDate?: string
  totalAmount: number | string
  remarks?: string
}): SponsorshipContract {
  return {
    id: raw.id,
    yearlyCompanyId: raw.yearlyCompanyId,
    contractDate: (raw.contractDate ?? "").toString().slice(0, 10),
    totalAmount: Number(raw.totalAmount),
    remarks: raw.remarks ?? "",
  }
}

function mapApiContractMenu(cm: {
  id: string
  contractId: string
  sponsorshipMenuId: string
  quantity: number
  unitPrice: number | string
  isGoodsSponsorship: boolean
  productionType?: string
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
  currentSubmission?: ContractMenu["currentSubmission"]
  reviewIndicator?: ContractMenu["reviewIndicator"]
  remarks?: string
}): ContractMenu {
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
    contractId: cm.contractId,
    sponsorshipMenuId: cm.sponsorshipMenuId,
    quantity: cm.quantity,
    unitPrice: Number(cm.unitPrice),
    isGoodsSponsorship: cm.isGoodsSponsorship,
    // An empty string (stored before Issue #162) also means "none".
    productionType:
      (cm.productionType as ContractMenu["productionType"]) || null,
    productionDepartment:
      (cm.productionDepartment as ContractMenuProductionDepartment | null) ?? null,
    status: cm.status as ContractMenu["status"],
    driveFolderId: cm.driveFolderId ?? null,
    files: files.map((file) => ({
      ...file,
      contractMenuId: file.contractMenuId ?? cm.id,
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

export async function listYearlyCompaniesByYear(
  yearId: string
): Promise<YearlyCompany[]> {
  if (isApiEnabled()) {
    const list = await apiFetch<ApiYearlyCompany[]>(
      `/years/${yearId}/companies`
    )
    return list.map(mapApiYearlyCompany)
  }
  return mockYearlyCompanies
    .filter((yc) => yc.yearId === yearId)
    .map(enrichYearlyCompany)
}

export async function listActivityLogsByYearlyCompany(
  yearlyCompanyId: string
): Promise<ActivityLog[]> {
  if (isApiEnabled()) {
    return apiFetch<ActivityLog[]>(`/yearly-companies/${yearlyCompanyId}/activity-logs`)
  }
  return listMockActivityLogs(yearlyCompanyId)
}

export async function createManualNote(
  yearlyCompanyId: string,
  input: {
    contactMethod: ContactMethod
    message: string
    nextContactDate?: string | null
  }
): Promise<ActivityLog> {
  return apiFetch<ActivityLog>(
    `/yearly-companies/${yearlyCompanyId}/activity-logs`,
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

export async function getYearlyCompany(
  id: string
): Promise<YearlyCompany | null> {
  if (isApiEnabled()) {
    try {
      const raw = await apiFetch<ApiYearlyCompany>(`/yearly-companies/${id}`)
      return mapApiYearlyCompany(raw)
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  const yc = mockYearlyCompanies.find((row) => row.id === id)
  return yc ? enrichYearlyCompany(yc) : null
}

export { getCompany } from "@/lib/data/companies"

export async function getContractByYearlyCompany(
  yearlyCompanyId: string
): Promise<SponsorshipContract | null> {
  if (isApiEnabled()) {
    try {
      const raw = await apiFetch<{
        id: string
        yearlyCompanyId: string
        contractDate?: string
        totalAmount: number | string
        remarks?: string
      }>(`/yearly-companies/${yearlyCompanyId}/contract`)
      return mapApiContract(raw)
    } catch (err) {
      if (err instanceof ApiError && err.status === 404) return null
      throw err
    }
  }
  return (
    mockSponsorshipContracts.find(
      (c) => c.yearlyCompanyId === yearlyCompanyId
    ) ?? null
  )
}

export async function listContractMenus(
  contractId: string
): Promise<ContractMenu[]> {
  if (isApiEnabled()) {
    const list = await apiFetch<
      Array<{
        id: string
        contractId: string
        sponsorshipMenuId: string
        quantity: number
        unitPrice: number | string
        isGoodsSponsorship: boolean
        productionType?: string
        status: string
        driveFolderId?: string
        driveUrl?: string
        driveFileName?: string
        remarks?: string
      }>
    >(`/contracts/${contractId}/menus`)
    return list.map(mapApiContractMenu)
  }
  return mockContractMenus.filter((cm) => cm.contractId === contractId)
}

export type ContractMenuAcrossYearFilters = {
  companyName?: string
  sponsorshipMenuId?: string
  status?: ContractMenuStatus
  productionType?: ContractMenuProductionType
  productionDepartment?: ContractMenuProductionDepartment
}

/**
 * Cross-contract view of every Contract Menu in a Year, joined with its
 * Company / Sponsorship Menu (spec/frontend.md#Contract Menu List,
 * #Ad Material Progress; spec/api.md#List Contract Menus Across a Year).
 */
export async function listContractMenusAcrossYear(
  yearId: string,
  filters: ContractMenuAcrossYearFilters = {}
): Promise<ContractMenuAcrossYear[]> {
  if (isApiEnabled()) {
    const params = new URLSearchParams()
    if (filters.companyName) params.set("companyName", filters.companyName)
    if (filters.sponsorshipMenuId)
      params.set("sponsorshipMenuId", filters.sponsorshipMenuId)
    if (filters.status) params.set("status", filters.status)
    if (filters.productionType)
      params.set("productionType", filters.productionType)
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
        productionType?: string
        productionDepartment?: string | null
        status: string
        driveFolderId?: string
        driveUrl?: string
        driveFileName?: string
        remarks?: string
        companyName: string
        yearlyCompanyId: string
        assignedMemberId?: string | null
        assignedMemberName?: string | null
        sponsorshipMenuName: string
      }>
    >(`/years/${yearId}/contract-menus${qs ? `?${qs}` : ""}`)
    return list.map((cm) => ({
      ...mapApiContractMenu(cm),
      companyName: cm.companyName,
      yearlyCompanyId: cm.yearlyCompanyId,
      assignedMemberId: cm.assignedMemberId ?? null,
      assignedMemberName: cm.assignedMemberName ?? null,
      sponsorshipMenuName: cm.sponsorshipMenuName,
    }))
  }

  return mockContractMenus
    .map((cm): ContractMenuAcrossYear | null => {
      const contract = mockSponsorshipContracts.find(
        (c) => c.id === cm.contractId
      )
      if (!contract) return null
      const yc = mockYearlyCompanies.find(
        (row) => row.id === contract.yearlyCompanyId
      )
      if (!yc || yc.yearId !== yearId) return null
      const menu = mockSponsorshipMenus.find(
        (m) => m.id === cm.sponsorshipMenuId
      )
      return {
        ...cm,
        companyName: yc.companyName,
        yearlyCompanyId: yc.id,
        assignedMemberId: yc.assignedMemberId ?? null,
        assignedMemberName: yc.assignedMemberName ?? null,
        sponsorshipMenuName: menu?.name ?? "(不明なメニュー)",
      }
    })
    .filter((cm): cm is ContractMenuAcrossYear => cm !== null)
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
        !filters.productionType || cm.productionType === filters.productionType
    )
    .filter(
      (cm) =>
        !filters.productionDepartment ||
        cm.productionDepartment === filters.productionDepartment
    )
}

/**
 * PATCH /contract-menus/{id} (spec/api.md#Update Contract Menu) — edits
 * quantity / unitPrice / isGoodsSponsorship / productionType after creation.
 */
export async function updateContractMenu(
  id: string,
  patch: {
    quantity?: number
    unitPrice?: number
    isGoodsSponsorship?: boolean
    productionType?: ContractMenuProductionType | null
  }
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionType?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/contract-menus/${id}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    })
    return mapApiContractMenu(updated)
  }

  const existing = mockContractMenus.find((cm) => cm.id === id)
  if (!existing) throw new Error("contract menu not found")

  const nextIsGoods =
    patch.isGoodsSponsorship ?? existing.isGoodsSponsorship
  const next: Partial<ContractMenu> = { ...patch }
  if (nextIsGoods) {
    next.unitPrice = 0
    next.isGoodsSponsorship = true
  }
  const nextQuantity = next.quantity ?? existing.quantity
  const nextUnitPrice = next.unitPrice ?? existing.unitPrice

  let updated: ContractMenu = existing
  syncMockContractTotal(
    existing.contractId,
    mockContractMenus.map((cm) =>
      cm.id === id ? { ...cm, quantity: nextQuantity, unitPrice: nextUnitPrice } : cm
    ),
    () => {
      updated = updateMockContractMenu(id, next)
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
    addContractMenuLog(
      existing.contractId,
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

function addContractMenuLog(
  contractId: string,
  eventType: "CONTRACT_MENU_ADDED" | "CONTRACT_MENU_UPDATED" | "CONTRACT_MENU_REMOVED",
  message: string
) {
  const contract = mockSponsorshipContracts.find((c) => c.id === contractId)
  if (contract) {
    addMockActivityLog({ yearlyCompanyId: contract.yearlyCompanyId, eventType, message })
  }
}

/**
 * Mock stand-in for the server's total recalculation
 * (spec/api.md#Update Contract → Payment synchronization): the total is the
 * sum of `nextMenus` for the contract; a CONFIRMED Payment that would change
 * is rejected before `apply` runs; a WAITING Payment follows the total, or is
 * removed when the total becomes 0.
 */
function syncMockContractTotal(
  contractId: string,
  nextMenus: ContractMenu[],
  apply: () => void
) {
  const total = nextMenus
    .filter((cm) => cm.contractId === contractId)
    .reduce((sum, cm) => sum + cm.quantity * cm.unitPrice, 0)
  const paymentIndex = mockPayments.findIndex((p) => p.contractId === contractId)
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
      const contract = mockSponsorshipContracts.find((c) => c.id === contractId)
      if (contract) {
        addMockActivityLog({
          yearlyCompanyId: contract.yearlyCompanyId,
          eventType: "PAYMENT_REMOVED",
          message: `契約金額が0円になったため入金を削除（請求額 ${formatYen(payment.amount)}）`,
        })
      }
    } else {
      payment.amount = total
    }
  }
  updateContractTotalAmount(contractId, total)
}

/** PATCH /contract-menus/{id}/status (spec/api.md#Update Contract Menu Status). */
export async function updateContractMenuStatus(
  id: string,
  status: ContractMenuStatus,
  acknowledgeAutomaticState = false
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionType?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/contract-menus/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status, acknowledgeAutomaticState }),
    })
    return mapApiContractMenu(updated)
  }
  return updateMockContractMenu(id, { status })
}

/** PATCH /contract-menus/{id}/production-department. */
export async function updateContractMenuProductionDepartment(
  id: string,
  productionDepartment: ContractMenuProductionDepartment | null
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionType?: string
      productionDepartment?: string | null
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/contract-menus/${id}/production-department`, {
      method: "PATCH",
      body: JSON.stringify({ productionDepartment }),
    })
    return mapApiContractMenu(updated)
  }
  return updateMockContractMenu(id, { productionDepartment })
}

/**
 * PATCH /contract-menus/{id}/production (spec/api.md#Upload Production
 * Information). Registering a Drive folder always finalizes the item —
 * the backend sets `status` to `SUBMITTED` as part of this call, it is
 * never a plain metadata edit.
 */
export async function updateContractMenuProduction(
  id: string,
  input: { driveFolderUrl: string; remarks: string }
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const updated = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionType?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/contract-menus/${id}/production`, {
      method: "PATCH",
      body: JSON.stringify(input),
    })
    return mapApiContractMenu(updated)
  }
  const current = mockContractMenus.find((menu) => menu.id === id)
  const files = [
    ...(current?.files ?? []),
    {
      id: crypto.randomUUID(),
      contractMenuId: id,
      driveFileId: null,
      driveUrl: input.driveFolderUrl,
      driveFileName: "資料",
    },
  ]
  return updateMockContractMenu(id, {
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
 * POST /contract-menus/{id}/drive-upload - Uploads a file to Google Drive and sets production type/submits
 */
export async function uploadContractMenuToDrive(
  id: string,
  files: File[],
  folderId: string,
  category?: string
): Promise<ContractMenu> {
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
      productionType?: string
      status: string
      driveFolderId?: string
      driveUrl?: string
      driveFileName?: string
      remarks?: string
    }>(`/contract-menus/${id}/drive-upload`, {
      method: "POST",
      body: formData,
    })
    return mapApiContractMenu(updated)
  }
  return updateMockContractMenu(id, {
    files: [
      ...((mockContractMenus.find((menu) => menu.id === id)?.files) ?? []),
      ...files.map((file) => ({
        id: crypto.randomUUID(),
        contractMenuId: id,
        driveFileId: null,
        driveUrl: "http://mock.drive.url",
        driveFileName: file.name,
      })),
    ],
    fileCount:
      (mockContractMenus.find((menu) => menu.id === id)?.fileCount ?? 0) +
      files.length,
    isSubmitted: true,
    status: "PROVISIONAL_SUBMITTED",
  })
}

export async function deleteContractMenuDriveFile(
  contractMenuId: string,
  fileId: string
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const updated = await apiFetch<Parameters<typeof mapApiContractMenu>[0]>(
      `/contract-menus/${contractMenuId}/production/files/${fileId}`,
      { method: "DELETE" }
    )
    return mapApiContractMenu(updated)
  }

  const current = mockContractMenus.find((menu) => menu.id === contractMenuId)
  if (!current) throw new Error("contract menu not found")
  const files = current.files.filter((file) => file.id !== fileId)
  return updateMockContractMenu(contractMenuId, {
    files,
    fileCount: files.length,
    isSubmitted: files.length > 0,
    status: files.length > 0 ? "PROVISIONAL_SUBMITTED" : "WAITING",
    driveUrl: files[0]?.driveUrl ?? null,
    driveFileName: files[0]?.driveFileName ?? null,
  })
}

export async function getContractMenuReviewWorkflow(
  contractMenuId: string
): Promise<ContractMenuReviewWorkflow> {
  if (!isApiEnabled()) {
    return { checklist: [], submissions: [], events: [] }
  }
  const workflow = await apiFetch<ContractMenuReviewWorkflow>(
    `/contract-menus/${contractMenuId}/review-workflow`
  )
  return normalizeContractMenuReviewWorkflow(workflow)
}

function normalizeContractMenuReviewWorkflow(
  workflow: ContractMenuReviewWorkflow
): ContractMenuReviewWorkflow {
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

export async function reviewContractMenuSubmission(
  contractMenuId: string,
  submissionId: string,
  files: Array<{
    fileId: string
    items: Record<string, ContractMenuReviewItemResult>
  }>,
  note = ""
): Promise<ContractMenuReviewResult> {
  const result = await apiFetch<ContractMenuReviewResult>(
    `/contract-menus/${contractMenuId}/submissions/${submissionId}/review`,
    {
      method: "POST",
      body: JSON.stringify({ files, note }),
    }
  )
  return {
    ...result,
    workflow: normalizeContractMenuReviewWorkflow(result.workflow),
  }
}

export async function getPaymentByContract(
  contractId: string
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
      }>(`/contracts/${contractId}/payment`)
      return {
        id: raw.id,
        contractId: raw.contractId,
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
  return mockPayments.find((p) => p.contractId === contractId) ?? null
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
        yearlyCompanyId: string
        assignedMemberName?: string | null
      }>
    >(`/years/${yearId}/payments${qs ? `?${qs}` : ""}`)
    return list.map((p) => ({
      id: p.id,
      contractId: p.contractId,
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
      yearlyCompanyId: p.yearlyCompanyId,
      assignedMemberName: p.assignedMemberName ?? null,
    }))
  }

  return mockPayments
    .map((p): PaymentAcrossYear | null => {
      const contract = mockSponsorshipContracts.find(
        (c) => c.id === p.contractId
      )
      if (!contract) return null
      const yc = mockYearlyCompanies.find(
        (row) => row.id === contract.yearlyCompanyId
      )
      if (!yc || yc.yearId !== yearId) return null
      return {
        ...p,
        companyName: yc.companyName,
        companyNameKana:
          mockCompanies.find((c) => c.id === yc.companyId)?.companyNameKana ??
          "",
        yearlyCompanyId: yc.id,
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
      contractId: updated.contractId,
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
  yearlyCompanyId: string,
  userId: string | null
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/yearly-companies/${yearlyCompanyId}/assignments`, {
      method: "POST",
      body: JSON.stringify({ userId }),
    })
    return
  }
  updateAssignedMember(yearlyCompanyId, userId)
  addMockActivityLog({
    yearlyCompanyId,
    eventType: "ASSIGNMENT_UPDATED",
    message: userId ? "担当メンバーを更新" : "担当メンバーを未割当に変更",
  })
}

export async function updateYearlyCompanyProgress(
  yearlyCompanyId: string,
  progress: SponsorshipProgress
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/yearly-companies/${yearlyCompanyId}/progress`, {
      method: "PATCH",
      body: JSON.stringify({ progress }),
    })
    return
  }
  const yc = mockYearlyCompanies.find((row) => row.id === yearlyCompanyId)
  if (yc) {
    yc.progress = progress
    addMockActivityLog({
      yearlyCompanyId,
      eventType: "PROGRESS_UPDATED",
      message: `進捗を「${SPONSORSHIP_PROGRESS_LABEL[progress]}」に更新`,
    })
  }
}

export async function updateYearlyCompanyStatus(
  yearlyCompanyId: string,
  companyStatus: CompanyStatus
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/yearly-companies/${yearlyCompanyId}/company-status`, {
      method: "PATCH",
      body: JSON.stringify({ companyStatus }),
    })
    return
  }
  const yc = mockYearlyCompanies.find((row) => row.id === yearlyCompanyId)
  if (yc) yc.companyStatus = companyStatus
}

export async function updateYearlyCompanyPhase(
  yearlyCompanyId: string,
  phase: SponsorshipPhase
): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/yearly-companies/${yearlyCompanyId}/phase`, {
      method: "PATCH",
      body: JSON.stringify({ phase }),
    })
    return
  }
  const yc = mockYearlyCompanies.find((row) => row.id === yearlyCompanyId)
  if (yc) yc.phase = phase
}

export async function updateYearlyCompanyContact(
  yearlyCompanyId: string,
  contact: YearlyCompanyContact
): Promise<YearlyCompany> {
  if (isApiEnabled()) {
    const raw = await apiFetch<ApiYearlyCompany>(
      `/yearly-companies/${yearlyCompanyId}/company-contact`,
      {
        method: "PATCH",
        body: JSON.stringify(contact),
      }
    )
    return mapApiYearlyCompany(raw)
  }
  const yc = updateContactSnapshot(yearlyCompanyId, contact)
  if (!yc) {
    throw new Error("yearly company not found")
  }
  const company = mockCompanies.find((c) => c.id === yc.companyId)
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
  return enrichYearlyCompany(yc)
}

/**
 * POST /yearly-companies/{id}/contract (spec/api.md#Create Contract) — the
 * contract and every Contract Menu in one request. The server creates all or
 * nothing and calculates totalAmount; the client never sends a total.
 */
export async function createContractWithMenus(
  yearlyCompanyId: string,
  input: {
    contractDate: string
    remarks: string
    items: ContractMenuItemValue[]
  }
): Promise<SponsorshipContract> {
  const items = input.items.filter((item) => item.sponsorshipMenuId)

  if (isApiEnabled()) {
    const contract = await apiFetch<{
      id: string
      yearlyCompanyId: string
      contractDate?: string
      totalAmount: number | string
      remarks?: string
    }>(`/yearly-companies/${yearlyCompanyId}/contract`, {
      method: "POST",
      body: JSON.stringify({
        contractDate: input.contractDate,
        remarks: input.remarks,
        contractMenus: items.map(contractMenuRequestBody),
      }),
    })
    return mapApiContract(contract)
  }

  if (items.length === 0) {
    throw new ApiError(400, "contractMenus must contain at least one item", "INVALID_REQUEST")
  }
  if (mockSponsorshipContracts.some((c) => c.yearlyCompanyId === yearlyCompanyId)) {
    throw new ApiError(409, "contract already exists for this YearlyCompany", "CONFLICT")
  }
  const yc = mockYearlyCompanies.find((row) => row.id === yearlyCompanyId)
  const contractId = crypto.randomUUID()
  const menus = items.map((item) => newMockContractMenu(contractId, item))
  const total = menus.reduce((sum, cm) => sum + cm.quantity * cm.unitPrice, 0)
  const contract: SponsorshipContract = {
    id: contractId,
    yearlyCompanyId,
    contractDate: input.contractDate,
    totalAmount: total,
    remarks: input.remarks,
  }
  addSponsorshipContract(contract)
  menus.forEach(addContractMenu)
  const lines = menus.map(
    (cm) =>
      `${sponsorshipMenuName(cm.sponsorshipMenuId)} ×${cm.quantity}${cm.isGoodsSponsorship ? "（物品協賛）" : ""}`
  )
  addMockActivityLog({
    yearlyCompanyId,
    eventType: "CONTRACT_CREATED",
    message: `契約を作成（${lines.join("、")}、合計 ${formatYen(total)}）`,
  })
  if (yc && yc.progress !== "CONFIRMED") {
    addMockActivityLog({
      yearlyCompanyId,
      eventType: "PROGRESS_UPDATED",
      message: `進捗を「${SPONSORSHIP_PROGRESS_LABEL[yc.progress]}」から「${SPONSORSHIP_PROGRESS_LABEL.CONFIRMED}」に更新`,
    })
  }
  if (yc) yc.progress = "CONFIRMED"
  return contract
}

function contractMenuRequestBody(item: ContractMenuItemValue) {
  return {
    sponsorshipMenuId: item.sponsorshipMenuId,
    quantity: item.quantity,
    unitPrice: item.isGoodsSponsorship ? 0 : item.unitPrice,
    isGoodsSponsorship: item.isGoodsSponsorship,
    productionType: item.productionType,
  }
}

function newMockContractMenu(
  contractId: string,
  item: ContractMenuItemValue
): ContractMenu {
  return {
    id: crypto.randomUUID(),
    contractId,
    sponsorshipMenuId: item.sponsorshipMenuId,
    quantity: item.quantity,
    unitPrice: item.isGoodsSponsorship ? 0 : item.unitPrice,
    isGoodsSponsorship: item.isGoodsSponsorship,
    productionType: item.productionType,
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

export async function addContractMenuToContract(
  contractId: string,
  item: ContractMenuItemValue
): Promise<ContractMenu> {
  if (isApiEnabled()) {
    const created = await apiFetch<{
      id: string
      contractId: string
      sponsorshipMenuId: string
      quantity: number
      unitPrice: number | string
      isGoodsSponsorship: boolean
      productionType?: string
      status: string
      driveUrl?: string
      remarks?: string
    }>(`/contracts/${contractId}/menus`, {
      method: "POST",
      body: JSON.stringify(contractMenuRequestBody(item)),
    })
    return mapApiContractMenu(created)
  }

  const menu = newMockContractMenu(contractId, item)
  syncMockContractTotal(contractId, [...mockContractMenus, menu], () =>
    addContractMenu(menu)
  )
  const menuName = sponsorshipMenuName(menu.sponsorshipMenuId)
  addContractMenuLog(
    contractId,
    "CONTRACT_MENU_ADDED",
    menu.isGoodsSponsorship
      ? `「${menuName}」を物品協賛として追加（数量 ${menu.quantity}）`
      : `「${menuName}」を追加（数量 ${menu.quantity}、単価 ${formatYen(menu.unitPrice)}）`
  )
  return menu
}

/**
 * DELETE /contract-menus/{id} (spec/api.md#Delete Contract Menu) — removes a
 * Contract Menu and recalculates the parent Contract's totalAmount.
 * Administrator only; callers must gate the action with
 * `canAccess(roles, ["ADMINISTRATOR"])` to match the backend's RequireRoles.
 */
export async function deleteContractMenu(id: string): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/contract-menus/${id}`, { method: "DELETE" })
    return
  }
  const existing = mockContractMenus.find((cm) => cm.id === id)
  if (!existing) return
  syncMockContractTotal(
    existing.contractId,
    mockContractMenus.filter((cm) => cm.id !== id),
    () => {
      removeMockContractMenu(id)
    }
  )
  addContractMenuLog(
    existing.contractId,
    "CONTRACT_MENU_REMOVED",
    `「${sponsorshipMenuName(existing.sponsorshipMenuId)}」を削除`
  )
}

export async function createPayment(contractId: string): Promise<Payment> {
  if (isApiEnabled()) {
    const raw = await apiFetch<{
      id: string
      contractId: string
      amount: number | string
      status: string
    }>(`/contracts/${contractId}/payment`, { method: "POST", body: "{}" })
    return {
      id: raw.id,
      contractId: raw.contractId,
      amount: Number(raw.amount),
      receivedAmount: null,
      remarks: "",
      status: raw.status as Payment["status"],
      confirmedAt: null,
      confirmedById: null,
      confirmedByName: null,
    }
  }

  const contract = mockSponsorshipContracts.find((c) => c.id === contractId)
  if (!contract) {
    throw new ApiError(404, "contract not found", "NOT_FOUND")
  }
  if (
    !mockContractMenus.some((cm) => cm.contractId === contractId) ||
    contract.totalAmount <= 0
  ) {
    throw new ApiError(409, "cannot create payment for this contract", "CONFLICT")
  }
  if (mockPayments.some((p) => p.contractId === contractId)) {
    throw new Error("payment already exists")
  }
  const payment: Payment = {
    id: crypto.randomUUID(),
    contractId,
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
