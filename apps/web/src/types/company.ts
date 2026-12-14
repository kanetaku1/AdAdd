/**
 * CompanyStatus (spec/model.md#Enumerations) — relationship history, informed by past data.
 */
export type CompanyStatus = "CONTINUING" | "NEW" | "DO_NOT_CONTACT"

/**
 * SponsorshipPhase (spec/model.md#Enumerations) — outreach priority ranking for the current
 * Year, set by the Company Management Team during the preparation period (UC-02). Independent
 * of CompanyStatus.
 */
export type SponsorshipPhase = "PHASE_1" | "PHASE_2" | "PHASE_3" | "PHASE_4"

/**
 * SponsorshipProgress (spec/model.md#Enumerations).
 */
export type SponsorshipProgress =
  | "NOT_CONTACTED"
  | "MATERIALS_SENT"
  | "CONFIRMED"
  | "INVOICE_SENT"
  | "PAYMENT_RECEIVED"
  | "RECEIPT_SENT"
  | "DECLINED"
  | "PENDING"

/**
 * Per-Year contact snapshot copied from CompanyMaster at Company creation
 * (spec/model.md#Company). Detail edits write this snapshot and the
 * CompanyMaster; other Years are left unchanged.
 */
export type CompanyContact = {
  postalCode: string
  address: string
  phoneNumber: string
  website: string
  contactPersonName: string
  contactEmailOrForm: string
  memo: string
}

/**
 * Company (spec/model.md#Company) — the central year-scoped aggregate of AdAdd.
 * Denormalized with companyName/companyNameKana/assignedMemberName for list
 * display convenience; the backend API joins CompanyMaster/CompanyAssignment.
 *
 * assignedMemberId/assignedMemberName represent the single assignee from
 * CompanyAssignment (0..1 — spec/model.md#CompanyAssignment).
 *
 * confirmedTotalAmount is joined from the Company's ConfirmedSponsorship
 * (0..1, 1:1 — spec/model.md); null when no contract exists yet. See
 * spec/api.md#List Companies.
 *
 * Contact fields are this Year's snapshot, not a live CompanyMaster join.
 * `notes` is unused in the UI; handover text is `memo`.
 */
export type Company = {
  id: string
  yearId: string
  companyMasterId: string
  companyName: string
  companyNameKana: string
  companyStatus: CompanyStatus
  phase: SponsorshipPhase
  progress: SponsorshipProgress
  assignedMemberId: string | null
  assignedMemberName: string | null
  confirmedTotalAmount: number | null
  notes: string
} & CompanyContact
