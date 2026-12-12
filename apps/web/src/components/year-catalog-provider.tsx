"use client"

import { createContext, useContext, useMemo } from "react"

import { listAdvisorAssignmentsByYear } from "@/lib/data/advisor-assignments"
import {
  listSponsorshipContentsAcrossYear,
  listPaymentsByYear,
  listCompaniesByYear,
} from "@/lib/data/sponsorship"
import { listSponsorshipMenus } from "@/lib/data/sponsorship-menus"
import {
  useResourceCache,
  type ResourceCache,
} from "@/hooks/use-resource-cache"
import type { AdvisorAssignment } from "@/types/advisor-assignment"
import type { SponsorshipContentAcrossYear } from "@/types/sponsorship-content"
import type { PaymentAcrossYear } from "@/types/payment"
import type { SponsorshipMenu } from "@/types/sponsorship-menu"
import type { Company } from "@/types/company"

type YearCatalogContextValue = {
  advisorAssignments: ResourceCache<AdvisorAssignment>
  sponsorshipMenus: ResourceCache<SponsorshipMenu>
  sponsorshipContentsAcrossYear: ResourceCache<SponsorshipContentAcrossYear>
  companies: ResourceCache<Company>
  payments: ResourceCache<PaymentAcrossYear>
}

const YearCatalogContext = createContext<YearCatalogContextValue | null>(null)

/**
 * Session cache for year-scoped reference lists (Issue #82). Each resource
 * is fetched only when a screen first calls `ensure`. Mutations write
 * through via `set`; pages that change shared data call `invalidate` so the
 * next consumer re-fetches.
 */
export function YearCatalogProvider({
  children,
}: {
  children: React.ReactNode
}) {
  const advisorAssignments = useResourceCache(
    listAdvisorAssignmentsByYear,
    "アドバイザー割当の取得に失敗しました"
  )
  const sponsorshipMenus = useResourceCache(
    listSponsorshipMenus,
    "協賛メニューの取得に失敗しました"
  )
  const sponsorshipContentsAcrossYear = useResourceCache(
    listSponsorshipContentsAcrossYear,
    "契約メニュー一覧の取得に失敗しました"
  )
  const companies = useResourceCache(
    listCompaniesByYear,
    "年度企業一覧の取得に失敗しました"
  )
  const payments = useResourceCache(
    listPaymentsByYear,
    "入金一覧の取得に失敗しました"
  )

  const value = useMemo(
    () => ({
      advisorAssignments,
      sponsorshipMenus,
      sponsorshipContentsAcrossYear,
      companies,
      payments,
    }),
    [
      advisorAssignments,
      sponsorshipMenus,
      sponsorshipContentsAcrossYear,
      companies,
      payments,
    ]
  )

  return (
    <YearCatalogContext.Provider value={value}>
      {children}
    </YearCatalogContext.Provider>
  )
}

export function useYearCatalog() {
  const ctx = useContext(YearCatalogContext)
  if (!ctx) {
    throw new Error("useYearCatalog must be used within a YearCatalogProvider")
  }
  return ctx
}
