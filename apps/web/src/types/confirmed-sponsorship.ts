/**
 * ConfirmedSponsorship (spec/model.md#ConfirmedSponsorship).
 * A Company has at most one confirmed sponsorship (spec/domain.md), and it is
 * only created once an agreement is actually reached — there is no draft state.
 * Overall engagement progress is tracked on Company.progress instead
 * of a separate status.
 */
export type ConfirmedSponsorship = {
  id: string
  companyId: string
  confirmedDate: string
  totalAmount: number
  remarks: string
}
