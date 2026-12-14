/**
 * SponsorshipContentProductionSource (spec/model.md#Enumerations).
 * Only applies when the referenced Sponsorship Menu has requiresSubmission
 * = true; null for menus like Booth that never require submission.
 */
export type SponsorshipContentProductionSource = "COMPANY" | "INTERNAL" | "CONTINUED"

export type SponsorshipContentProductionDepartment =
  | "DOCUMENT_CREATION_DEPARTMENT"
  | "PRODUCTION_BUREAU"
  | "SOCIAL_MEDIA_DEPARTMENT"

/**
 * SponsorshipContentStatus (spec/model.md#Enumerations).
 */
export type SponsorshipContentStatus =
  | "WAITING"
  | "PROVISIONAL_SUBMITTED"
  | "MATERIAL_COMPLETED"
  | "REQUESTED"
  | "COMPANY_REVIEWING"
  | "PRODUCING"
  | "COMPLETED"
  | "SUBMITTED"

export type SponsorshipContentReviewItemResult =
  | "PASS"
  | "FAIL"
  | "NOT_APPLICABLE"

export type AdDataFile = {
  id: string
  sponsorshipContentId: string
  submissionId?: string | null
  uploadedById?: string | null
  driveFileId: string | null
  driveUrl: string
  driveFileName: string
  createdAt?: string
  updatedAt?: string
}

export type AdDataSubmissionSummary = {
  id: string
  sponsorshipContentId: string
  kind: "AD_DATA" | "MATERIAL" | "FINAL_DATA"
  sequence: number
  submittedById: string | null
  submittedAt: string
  reviewedById: string | null
  reviewedAt: string | null
  reviewStatus: "PENDING" | "APPROVED" | "CHANGES_REQUESTED"
  reviewNote: string | null
}

export type AdDataChecklistItem = {
  code: string
  label: string
  description: string
}

export type AdDataReviewItem = {
  id: string
  reviewId: string
  itemCode: string
  label: string
  result: SponsorshipContentReviewItemResult
  createdAt: string
}

export type AdDataReview = {
  id: string
  submissionId: string
  fileId: string
  reviewerId: string | null
  result: "APPROVED" | "CHANGES_REQUESTED"
  reviewedAt: string
  items: AdDataReviewItem[]
}

export type AdDataSubmission = AdDataSubmissionSummary & {
  files: AdDataFile[]
  reviews: AdDataReview[]
}

export type AdDataEvent = {
  id: string
  sponsorshipContentId: string
  submissionId: string | null
  fileId: string | null
  eventType: string
  actorId: string | null
  actorName: string | null
  details: Record<string, unknown> | null
  createdAt: string
}

export type SponsorshipContentReviewWorkflow = {
  checklist: AdDataChecklistItem[]
  submissions: AdDataSubmission[]
  events: AdDataEvent[]
}

export type SponsorshipContentReviewResult = {
  status: SponsorshipContentStatus
  slackDelivery: {
    status: "SENT" | "SKIPPED" | "FAILED" | "NOT_REQUIRED"
    reason?: string
  }
  workflow: SponsorshipContentReviewWorkflow
}

/**
 * SponsorshipContent (spec/model.md#SponsorshipContent) — one Sponsorship Menu
 * a company has actually contracted for, as part of a ConfirmedSponsorship.
 * unitPrice defaults from SponsorshipMenu.defaultPrice but may be overridden.
 *
 * isGoodsSponsorship marks this line as a free return for goods sponsorship
 * (物品協賛) rather than a paid item (unitPrice is conventionally 0 when
 * true). This is a per-SponsorshipContent flag, not a property of the referenced
 * SponsorshipMenu — the same menu (e.g. a Pamphlet ad) can be sold normally
 * in one confirmed sponsorship and given as a goods-sponsorship return in another.
 * The goods received (description, estimated value) are recorded in
 * ConfirmedSponsorship.remarks, not here (spec/domain.md#SponsorshipContent >
 * Goods Sponsorship).
 */
export type SponsorshipContent = {
  id: string
  confirmedSponsorshipId: string
  sponsorshipMenuId: string
  quantity: number
  unitPrice: number
  isGoodsSponsorship: boolean
  productionSource: SponsorshipContentProductionSource | null
  productionDepartment: SponsorshipContentProductionDepartment | null
  status: SponsorshipContentStatus
  driveFolderId: string | null
  files: AdDataFile[]
  fileCount: number
  isSubmitted: boolean
  allowUpload: boolean
  allowDelete: boolean
  allowReview?: boolean
  allowStatusChange?: boolean
  currentSubmission?: AdDataSubmissionSummary | null
  reviewIndicator?: "NONE" | "UNREVIEWED" | "REVIEWED"
  /** Deprecated read-only compatibility fields for the first active file. */
  driveUrl: string | null
  driveFileName: string | null
  remarks: string
}

/**
 * SponsorshipContent joined with its owning Company/Sponsorship Menu for
 * cross-year views (spec/frontend.md#Sponsorship Content List, #Ad Material
 * Progress) — see `GET /years/{yearId}/sponsorship-contents` in spec/api.md.
 */
export type SponsorshipContentAcrossYear = SponsorshipContent & {
  companyName: string
  companyId: string
  assignedMemberId: string | null
  assignedMemberName: string | null
  sponsorshipMenuName: string
}
