/**
 * AdDataChecklist (spec/model.md#AdDataChecklist) — year-scoped review
 * checklist items for ad data review.
 */
export type AdDataChecklist = {
  id: string
  yearId: string
  code: string
  label: string
  description: string | null
  isActive: boolean
}
