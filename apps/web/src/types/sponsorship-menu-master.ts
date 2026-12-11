/**
 * SponsorshipMenuMaster (spec/model.md#SponsorshipMenuMaster) — cross-year
 * menu template. Year-scoped SponsorshipMenu references this via masterMenuId.
 */
export type SponsorshipMenuMaster = {
  id: string
  name: string
  defaultPrice: number
  requiresSubmission: boolean
  maxQuantity: number | null
}
