import type { SponsorshipContent } from "@/types/sponsorship-content"

/**
 * Placeholder data matching the GET /confirmed-sponsorships/{id}/sponsorship-contents
 * response shape (spec/api.md). Replace with a real fetch once the backend
 * SponsorshipContent endpoints exist.
 *
 * unitPrice values mirror mock/sponsorship-menus.ts defaultPrice at the time
 * these confirmed sponsorships were created; a real one may negotiate a
 * different price.
 */
export const mockSponsorshipContents: SponsorshipContent[] = [
  // contract_001 — 株式会社長岡テクノ (menu_001: 80000 + menu_003: 15000 = 95000)
  {
    id: "cm_001",
    confirmedSponsorshipId: "contract_001",
    sponsorshipMenuId: "menu_001",
    quantity: 1,
    unitPrice: 80000,
    isGoodsSponsorship: false,
    productionSource: "COMPANY",
    productionDepartment: null,
    status: "SUBMITTED",
    driveFolderId: "mock_folder_001",
    files: [{ id: "file_001", sponsorshipContentId: "cm_001", driveFileId: null, driveUrl: "https://drive.google.com/mock/cm_001", driveFileName: "45_長岡テクノ_モック_企業_素材.pdf" }],
    fileCount: 1,
    isSubmitted: true,
    allowUpload: true,
    allowDelete: true,
    driveUrl: "https://drive.google.com/mock/cm_001",
    driveFileName: "45_長岡テクノ_モック_企業_素材.pdf",
    remarks: "",
  },
  {
    id: "cm_002",
    confirmedSponsorshipId: "contract_001",
    sponsorshipMenuId: "menu_003",
    quantity: 1,
    unitPrice: 15000,
    isGoodsSponsorship: false,
    productionSource: "INTERNAL",
    productionDepartment: "PRODUCTION_BUREAU",
    status: "REQUESTED",
    driveFolderId: null,
    files: [],
    fileCount: 0,
    isSubmitted: false,
    allowUpload: true,
    allowDelete: true,
    driveUrl: null,
    driveFileName: null,
    remarks: "ロゴ画像を素材として受領済み",
  },
  // contract_002 — 越後電機株式会社 (menu_002: 50000)
  {
    id: "cm_003",
    confirmedSponsorshipId: "contract_002",
    sponsorshipMenuId: "menu_002",
    quantity: 1,
    unitPrice: 50000,
    isGoodsSponsorship: false,
    productionSource: null,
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
  },
  // contract_003 — 北越フーズ株式会社 (menu_001: 80000 + menu_002: 50000 = 130000)
  {
    id: "cm_004",
    confirmedSponsorshipId: "contract_003",
    sponsorshipMenuId: "menu_001",
    quantity: 1,
    unitPrice: 80000,
    isGoodsSponsorship: false,
    productionSource: "COMPANY",
    productionDepartment: null,
    status: "SUBMITTED",
    driveFolderId: "mock_folder_004",
    files: [{ id: "file_004", sponsorshipContentId: "cm_004", driveFileId: null, driveUrl: "https://drive.google.com/mock/cm_004", driveFileName: "45_北越フーズ_モック_企業_完成.pdf" }],
    fileCount: 1,
    isSubmitted: true,
    allowUpload: true,
    allowDelete: true,
    driveUrl: "https://drive.google.com/mock/cm_004",
    driveFileName: "45_北越フーズ_モック_企業_完成.pdf",
    remarks: "",
  },
  {
    id: "cm_005",
    confirmedSponsorshipId: "contract_003",
    sponsorshipMenuId: "menu_002",
    quantity: 1,
    unitPrice: 50000,
    isGoodsSponsorship: false,
    productionSource: null,
    productionDepartment: null,
    status: "COMPLETED",
    driveFolderId: null,
    files: [],
    fileCount: 0,
    isSubmitted: false,
    allowUpload: true,
    allowDelete: true,
    driveUrl: null,
    driveFileName: null,
    remarks: "",
  },
  // contract_004 — 魚沼食品株式会社(物品協賛の返礼として無償提供。unitPrice
  // は共に0で合計0円 — spec/domain.md#SponsorshipContent > Goods Sponsorship。
  // 受領した物品の内容・想定価値は ConfirmedSponsorship.remarks を参照)
  {
    id: "cm_007",
    confirmedSponsorshipId: "contract_004",
    sponsorshipMenuId: "menu_001",
    quantity: 1,
    unitPrice: 0,
    isGoodsSponsorship: true,
    productionSource: "COMPANY",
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
  },
  {
    id: "cm_008",
    confirmedSponsorshipId: "contract_004",
    sponsorshipMenuId: "menu_003",
    quantity: 1,
    unitPrice: 0,
    isGoodsSponsorship: true,
    productionSource: "INTERNAL",
    productionDepartment: "SOCIAL_MEDIA_DEPARTMENT",
    status: "REQUESTED",
    driveFolderId: null,
    files: [],
    fileCount: 0,
    isSubmitted: false,
    allowUpload: true,
    allowDelete: true,
    driveUrl: null,
    driveFileName: null,
    remarks: "",
  },
]

/**
 * Mutates the shared mock array so newly added SponsorshipContents persist for
 * the rest of the browser session (spec/usecase.md UC-07).
 */
export function addSponsorshipContent(sc: SponsorshipContent): void {
  mockSponsorshipContents.push(sc)
}

/**
 * Mirrors PATCH /sponsorship-contents/{id}, .../status, and .../production
 * (spec/api.md) so mock mode persists edits the same way the API does.
 */
export function updateSponsorshipContent(
  id: string,
  patch: Partial<SponsorshipContent>
): SponsorshipContent {
  const index = mockSponsorshipContents.findIndex((sc) => sc.id === id)
  if (index === -1) throw new Error("sponsorship content not found")
  const updated = { ...mockSponsorshipContents[index], ...patch }
  mockSponsorshipContents[index] = updated
  return updated
}

/** Mirrors DELETE /sponsorship-contents/{id} (spec/api.md). */
export function removeSponsorshipContent(id: string): SponsorshipContent | null {
  const index = mockSponsorshipContents.findIndex((sc) => sc.id === id)
  if (index === -1) return null
  const [removed] = mockSponsorshipContents.splice(index, 1)
  return removed
}
