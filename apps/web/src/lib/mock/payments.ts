import type { Payment, PaymentStatus } from "@/types/payment"

/**
 * Placeholder data matching the GET /confirmed-sponsorships/{confirmedSponsorshipId}/payment response
 * shape (spec/api.md). One Payment per ConfirmedSponsorship (spec/model.md
 * Constraints: confirmedSponsorshipId is unique on Payment). Replace with a real fetch
 * once the backend Payment endpoints exist.
 */
export const mockPayments: Payment[] = [
  {
    id: "payment_001",
    confirmedSponsorshipId: "contract_001", // 株式会社長岡テクノ
    amount: 95000,
    receivedAmount: null,
    remarks: "",
    status: "WAITING",
    confirmedAt: null,
    confirmedById: null,
    confirmedByName: null,
  },
  {
    id: "payment_002",
    confirmedSponsorshipId: "contract_002", // 越後電機株式会社
    amount: 50000,
    receivedAmount: null,
    remarks: "",
    status: "WAITING",
    confirmedAt: null,
    confirmedById: null,
    confirmedByName: null,
  },
  {
    id: "payment_003",
    confirmedSponsorshipId: "contract_003", // 北越フーズ株式会社 — yc_004.progress is already PAYMENT_RECEIVED
    amount: 130000,
    receivedAmount: 130000,
    remarks: "",
    status: "CONFIRMED",
    confirmedAt: "2026-07-01",
    confirmedById: "user_kobayashi",
    confirmedByName: "小林",
  },
]

/**
 * Mutates the shared mock array so a Payment created alongside a new
 * Confirmed Sponsorship persists for the rest of the browser session
 * (spec/domain.md#Confirmed Sponsorship — created when totalAmount > 0).
 * TODO: replace with POST /confirmed-sponsorships/{confirmedSponsorshipId}/payment once the backend
 * exists (spec/api.md).
 */
export function addPayment(payment: Payment): void {
  mockPayments.push(payment)
}

/**
 * Mirrors PATCH /payments/{id} (spec/api.md#Update Payment Status):
 * confirmedAt/confirmedById are set/cleared here exactly as the backend does
 * server-side — callers never pass them directly for a CONFIRMED->WAITING move.
 */
export function updatePayment(
  id: string,
  changes: { status?: PaymentStatus; receivedAmount?: number | null; remarks?: string },
  confirmedById: string | null,
  confirmedByName: string | null
): Payment {
  const index = mockPayments.findIndex((p) => p.id === id)
  if (index === -1) throw new Error("payment not found")
  const previous = mockPayments[index]
  const status = changes.status ?? previous.status
  const updated: Payment = {
    ...previous,
    ...changes,
    status,
    confirmedAt:
      changes.status === "CONFIRMED" && previous.status !== "CONFIRMED"
        ? new Date().toISOString().slice(0, 10)
        : changes.status === "WAITING" && previous.status !== "WAITING"
          ? null
          : previous.confirmedAt,
    confirmedById:
      changes.status === "CONFIRMED" && previous.status !== "CONFIRMED"
        ? confirmedById
        : changes.status === "WAITING" && previous.status !== "WAITING"
          ? null
          : previous.confirmedById,
    confirmedByName:
      changes.status === "CONFIRMED" && previous.status !== "CONFIRMED"
        ? confirmedByName
        : changes.status === "WAITING" && previous.status !== "WAITING"
          ? null
          : previous.confirmedByName,
  }
  mockPayments[index] = updated
  return updated
}
