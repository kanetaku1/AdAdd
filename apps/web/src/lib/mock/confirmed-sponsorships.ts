import type { ConfirmedSponsorship } from "@/types/confirmed-sponsorship"

/**
 * Placeholder data matching the GET /companies/{id}/confirmed-sponsorship
 * response shape (spec/api.md). A Company has at most one confirmed
 * sponsorship — yc_003 (信濃川建設株式会社, DO_NOT_CONTACT/not contacted)
 * intentionally has none.
 *
 * totalAmount must equal the sum of quantity * unitPrice across this
 * confirmed sponsorship's SponsorshipContents (see mock/sponsorship-contents.ts
 * and spec/model.md).
 *
 * contract_004 (yc_005, 物品協賛) totals ¥0 by design — see
 * spec/domain.md#SponsorshipContent > Goods Sponsorship.
 */
export const mockConfirmedSponsorships: ConfirmedSponsorship[] = [
  {
    id: "contract_001",
    companyId: "yc_001",
    confirmedDate: "2026-06-01",
    totalAmount: 95000,
    remarks: "",
  },
  {
    id: "contract_002",
    companyId: "yc_002",
    confirmedDate: "2026-06-10",
    totalAmount: 50000,
    remarks: "企業側の最終確認待ち",
  },
  {
    id: "contract_003",
    companyId: "yc_004",
    confirmedDate: "2026-05-20",
    totalAmount: 130000,
    remarks: "",
  },
  {
    id: "contract_004",
    companyId: "yc_005",
    confirmedDate: "2026-06-20",
    totalAmount: 0,
    remarks:
      "物品協賛: お菓子・飲料の詰め合わせを提供いただいた(想定価値 約95,000円相当、2026年6月20日受領済み)。返礼としてパンフレット広告1P・ホームページ広告を無償提供(協賛コンテンツ参照)。金銭のやり取りはなく入金確認は不要。",
  },
]

/**
 * Mutates the shared mock array so newly created confirmed sponsorships persist
 * for the rest of the browser session and show up on any page that reads
 * mockConfirmedSponsorships (spec/usecase.md UC-06).
 * TODO: replace with POST /companies/{id}/confirmed-sponsorship once the backend
 * exists (spec/api.md).
 */
export function addConfirmedSponsorship(cs: ConfirmedSponsorship): void {
  mockConfirmedSponsorships.push(cs)
}

/**
 * Keeps ConfirmedSponsorship.totalAmount in sync with the sum of its
 * SponsorshipContents (spec/model.md invariant) whenever contents are
 * added/changed.
 */
export function updateConfirmedSponsorshipTotalAmount(
  confirmedSponsorshipId: string,
  totalAmount: number
): void {
  const cs = mockConfirmedSponsorships.find((c) => c.id === confirmedSponsorshipId)
  if (cs) {
    cs.totalAmount = totalAmount
  }
}
