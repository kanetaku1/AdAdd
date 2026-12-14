import type { CompanyMaster } from "@/types/company-master"
import { mockCompanies } from "@/lib/mock/companies"
import { mockUsers } from "@/lib/mock/users"
import type { Company, CompanyContact } from "@/types/company"

function companyMasterById(companyId: string): CompanyMaster {
  const master = mockCompanies.find((c) => c.id === companyId)
  if (!master) {
    throw new Error(`mock data error: no CompanyMaster found for id ${companyId}`)
  }
  return master
}

/** Copy CompanyMaster contact onto a Company (spec/model.md#Company). */
export function contactSnapshotFromCompanyMaster(
  master: CompanyMaster
): Pick<Company, "companyName" | "companyNameKana"> &
  CompanyContact {
  return {
    companyName: master.companyName,
    companyNameKana: master.companyNameKana,
    postalCode: master.postalCode,
    address: master.address,
    phoneNumber: master.phoneNumber,
    website: master.website,
    contactPersonName: master.contactPersonName,
    contactEmailOrForm: master.contactEmailOrForm,
    memo: master.memo,
  }
}

function memberName(userId: string | null): string | null {
  if (!userId) return null
  const user = mockUsers.find((u) => u.id === userId)
  if (!user) {
    throw new Error(`mock data error: no User found for id ${userId}`)
  }
  return user.name
}

/**
 * Placeholder data matching the GET /years/{yearId}/companies response shape (spec/api.md).
 * Contact fields are a copy taken from mockCompanies at "creation" — Detail
 * edits this snapshot and the CompanyMaster, not other Years.
 *
 * confirmedTotalAmount is always `null` here — lib/data/sponsorship.ts's
 * enrichCompany() looks it up from the live mockConfirmedSponsorships
 * array on every call instead.
 */
export const mockYearCompanies: Company[] = [
  {
    id: "yc_001",
    yearId: "year_2026",
    companyMasterId: "c_001",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_001")),
    companyStatus: "CONTINUING",
    phase: "PHASE_1",
    progress: "INVOICE_SENT",
    assignedMemberId: "user_001",
    assignedMemberName: memberName("user_001"),
    confirmedTotalAmount: null,
    notes: "",
  },
  {
    id: "yc_002",
    yearId: "year_2026",
    companyMasterId: "c_002",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_002")),
    companyStatus: "NEW",
    phase: "PHASE_2",
    progress: "MATERIALS_SENT",
    assignedMemberId: "user_002",
    assignedMemberName: memberName("user_002"),
    confirmedTotalAmount: null,
    notes: "",
  },
  {
    id: "yc_003",
    yearId: "year_2026",
    companyMasterId: "c_003",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_003")),
    companyStatus: "DO_NOT_CONTACT",
    phase: "PHASE_3",
    progress: "NOT_CONTACTED",
    assignedMemberId: null,
    assignedMemberName: null,
    confirmedTotalAmount: null,
    notes: "",
  },
  {
    id: "yc_004",
    yearId: "year_2026",
    companyMasterId: "c_004",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_004")),
    companyStatus: "CONTINUING",
    phase: "PHASE_1",
    progress: "PAYMENT_RECEIVED",
    assignedMemberId: "user_001",
    assignedMemberName: memberName("user_001"),
    confirmedTotalAmount: null,
    notes: "",
  },
  {
    id: "yc_005",
    yearId: "year_2026",
    companyMasterId: "c_005",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_005")),
    companyStatus: "NEW",
    phase: "PHASE_2",
    progress: "CONFIRMED",
    assignedMemberId: "user_002",
    assignedMemberName: memberName("user_002"),
    confirmedTotalAmount: null,
    notes: "",
  },
  {
    id: "yc_2025_001",
    yearId: "year_2025",
    companyMasterId: "c_001",
    ...contactSnapshotFromCompanyMaster(companyMasterById("c_001")),
    phoneNumber: "0258-99-2025",
    companyStatus: "CONTINUING",
    phase: "PHASE_3",
    progress: "RECEIPT_SENT",
    assignedMemberId: null,
    assignedMemberName: null,
    confirmedTotalAmount: null,
    notes: "",
  },
]

/**
 * Mutates the shared mock array so reassigning a Company's assigned
 * member persists for the rest of the browser session (spec/usecase.md UC-04).
 */
export function updateAssignedMember(
  companyId: string,
  userId: string | null
): void {
  const company = mockYearCompanies.find(
    (yc) => yc.id === companyId
  )
  if (company) {
    company.assignedMemberId = userId
    company.assignedMemberName = memberName(userId)
  }
}

/**
 * Updates this Year's contact snapshot. Does not touch other Companies.
 * CompanyMaster write-through is applied by the caller.
 */
export function updateContactSnapshot(
  companyId: string,
  contact: CompanyContact
): Company | null {
  const company = mockYearCompanies.find(
    (yc) => yc.id === companyId
  )
  if (!company) return null
  Object.assign(company, contact)
  return company
}
