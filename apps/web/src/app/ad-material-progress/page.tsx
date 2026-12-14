"use client"

import { Suspense, useEffect, useState } from "react"
import Link from "next/link"

import { useCurrentUser } from "@/components/current-user-provider"
import { PastYearNotice } from "@/components/past-year-notice"
import { useYearCatalog } from "@/components/year-catalog-provider"
import { Badge } from "@/components/ui/badge"
import { Switch } from "@/components/ui/switch"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { EmptyBlock, EmptyRow, ErrorBanner, LoadingBlock } from "@/components/query-state"
import { useMyAssignmentScope } from "@/hooks/use-my-assignment-scope"
import { useSelectedYear } from "@/hooks/use-selected-year"
import { getErrorMessage } from "@/lib/errors"
import {
  SPONSORSHIP_CONTENT_STATUS_LABEL,
  getSponsorshipContentStatusLabel,
} from "@/lib/sponsorship-content-labels"
import type {
  SponsorshipContentProductionSource,
  SponsorshipContentStatus,
} from "@/types/sponsorship-content"
import type { SponsorshipMenu } from "@/types/sponsorship-menu"

/**
 * Left(not started) -> right(done) so a plan's row scans as a temperature
 * gradient (spec/frontend.md#Ad Material Progress).
 */
const STATUS_ORDER: SponsorshipContentStatus[] = [
  "WAITING",
  "PROVISIONAL_SUBMITTED",
  "MATERIAL_COMPLETED",
  "REQUESTED",
  "COMPANY_REVIEWING",
  "COMPLETED",
  "SUBMITTED",
]

const STATUS_DOT_CLASS: Partial<Record<SponsorshipContentStatus, string>> = {
  WAITING: "bg-muted-foreground/50",
  PROVISIONAL_SUBMITTED: "bg-red-500",
  MATERIAL_COMPLETED: "bg-emerald-500",
  REQUESTED: "bg-amber-500",
  COMPANY_REVIEWING: "bg-violet-500",
  COMPLETED: "bg-teal-500",
  SUBMITTED: "bg-emerald-500",
}

const STATUS_TEXT_CLASS: Partial<Record<SponsorshipContentStatus, string>> = {
  WAITING: "text-muted-foreground",
  PROVISIONAL_SUBMITTED: "text-red-600 dark:text-red-400",
  MATERIAL_COMPLETED: "text-emerald-600 dark:text-emerald-400",
  REQUESTED: "text-amber-600 dark:text-amber-400",
  COMPANY_REVIEWING: "text-violet-600 dark:text-violet-400",
  COMPLETED: "text-teal-600 dark:text-teal-400",
  SUBMITTED: "text-emerald-600 dark:text-emerald-400",
}

function StatTile({
  label,
  value,
  dotClassName,
}: {
  label: string
  value: string
  dotClassName?: string
}) {
  return (
    <div className="rounded-md border p-4">
      <div className="flex items-center gap-1.5 text-sm text-muted-foreground">
        {dotClassName && (
          <span className={`size-1.5 shrink-0 rounded-full ${dotClassName}`} />
        )}
        {label}
      </div>
      <div className="mt-1.5 text-2xl font-semibold">{value}</div>
    </div>
  )
}

function FillMeter({
  contracted,
  cap,
}: {
  contracted: number
  cap: number | null
}) {
  if (cap === null) {
    return <span className="text-sm text-muted-foreground">—</span>
  }
  const over = contracted > cap
  const ratio = cap > 0 ? contracted / cap : 0
  return (
    <div className="flex min-w-36 flex-col gap-1">
      <div className="h-1.5 rounded bg-muted">
        <div
          className={`h-1.5 rounded ${over ? "bg-amber-500" : "bg-primary"}`}
          style={{ width: `${Math.min(ratio, 1) * 100}%` }}
        />
      </div>
      <span
        className={`text-xs tabular-nums ${over ? "text-amber-600 dark:text-amber-400" : "text-muted-foreground"}`}
      >
        {contracted} / {cap}
      </span>
    </div>
  )
}

type MenuBreakdown = {
  menu: SponsorshipMenu
  counts: Record<SponsorshipContentStatus, number>
  total: number
  contractedQuantity: number
  submittedRatio: number | null
}

type FollowUpCompany = {
  companyId: string
  companyName: string
  pending: Array<{
    menuName: string
    status: SponsorshipContentStatus
    productionSource: SponsorshipContentProductionSource | null
  }>
}

const UNASSIGNED_KEY = "UNASSIGNED"

/**
 * Ad Material Progress (spec/frontend.md#Ad Material Progress, UC-07/UC-08).
 * Cross-menu view of Contract Menu production/submission status for the
 * Sponsorship Menu Management Department, split out from the main Dashboard
 * (spec/frontend.md#Dashboard) since the two serve different departments.
 */
export default function AdMaterialProgressPage() {
  return (
    <Suspense fallback={<LoadingBlock />}>
      <AdMaterialProgressPageContent />
    </Suspense>
  )
}

function AdMaterialProgressPageContent() {
  const {
    selectedYear,
    selectedYearId: activeYearId,
    invalidYearSelection,
    yearLoading,
    yearError,
  } = useSelectedYear()

  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const {
    sponsorshipMenus: sponsorshipMenusCache,
    sponsorshipContentsAcrossYear: sponsorshipContentsCache,
    advisorAssignments: advisorAssignmentsCache,
    companies: companiesCache,
  } = useYearCatalog()
  const companies = companiesCache.data(activeYearId)
  const menus = sponsorshipMenusCache.data(activeYearId)
  const sponsorshipContents = sponsorshipContentsCache.data(activeYearId)
  const advisorAssignments = advisorAssignmentsCache.data(activeYearId)
  const catalogLoading =
    Boolean(activeYearId && sponsorshipMenusCache.isLoading(activeYearId)) ||
    Boolean(activeYearId && sponsorshipContentsCache.isLoading(activeYearId)) ||
    Boolean(activeYearId && advisorAssignmentsCache.isLoading(activeYearId)) ||
    Boolean(activeYearId && companiesCache.isLoading(activeYearId))

  const { currentUser } = useCurrentUser()
  const currentUserId = currentUser?.id ?? null

  useEffect(() => {
    let cancelled = false
    async function load(yearId: string | null) {
      if (!yearId) {
        setLoading(false)
        setError(null)
        return
      }
      setLoading(true)
      setError(null)
      try {
        await Promise.all([
          companiesCache.ensure(yearId),
          sponsorshipMenusCache.ensure(yearId),
          sponsorshipContentsCache.ensure(yearId),
          advisorAssignmentsCache.ensure(yearId),
        ])
        if (cancelled) return
      } catch (e) {
        if (!cancelled) {
          setError(getErrorMessage(e, { fallback: "読み込みに失敗しました" }))
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void load(activeYearId)
    return () => {
      cancelled = true
    }
  }, [activeYearId, companiesCache, sponsorshipMenusCache, sponsorshipContentsCache, advisorAssignmentsCache])

  const statusSummary = STATUS_ORDER.map((status) => ({
    status,
    count: sponsorshipContents.filter((cm) => cm.status === status).length,
  }))

  const menuBreakdown: MenuBreakdown[] = menus
    .map((menu) => {
      const rows = sponsorshipContents.filter(
        (cm) => cm.sponsorshipMenuId === menu.id
      )
      const counts = STATUS_ORDER.reduce(
        (acc, status) => {
          acc[status] = rows.filter((r) => r.status === status).length
          return acc
        },
        {} as Record<SponsorshipContentStatus, number>
      )
      const total = rows.length
      const contractedQuantity = rows.reduce(
        (sum, row) => sum + row.quantity,
        0
      )
      const submitted = counts.COMPLETED + counts.SUBMITTED
      return {
        menu,
        counts,
        total,
        contractedQuantity,
        submittedRatio: total > 0 ? submitted / total : null,
      }
    })
    .sort((a, b) => {
      // Menus with no contracts yet carry nothing to act on — push last.
      if (a.submittedRatio === null) return 1
      if (b.submittedRatio === null) return -1
      return a.submittedRatio - b.submittedRatio
    })

  const companyById = new Map(companies.map((yc) => [yc.id, yc]))
  const followUpByMember = new Map<string, Map<string, FollowUpCompany>>()
  const memberNameByKey = new Map<string, string>()
  for (const cm of sponsorshipContents) {
    if (cm.status === "COMPLETED" || cm.status === "SUBMITTED") continue
    const yc = companyById.get(cm.companyId)
    const key = yc?.assignedMemberId ?? UNASSIGNED_KEY
    memberNameByKey.set(key, yc?.assignedMemberName ?? "未割当")
    if (!followUpByMember.has(key)) {
      followUpByMember.set(key, new Map())
    }
    const companies = followUpByMember.get(key)!
    if (!companies.has(cm.companyId)) {
      companies.set(cm.companyId, {
        companyId: cm.companyId,
        companyName: cm.companyName,
        pending: [],
      })
    }
    companies
      .get(cm.companyId)!
      .pending.push({
        menuName: cm.sponsorshipMenuName,
        status: cm.status,
        productionSource: cm.productionSource,
      })
  }

  // "未割当" last so an unassigned company is never the easiest one to miss.
  const followUpGroups = Array.from(followUpByMember.entries())
    .map(([key, companies]) => ({
      memberId: key === UNASSIGNED_KEY ? null : key,
      member: memberNameByKey.get(key)!,
      companies: Array.from(companies.values()),
    }))
    .sort((a, b) => {
      if (a.memberId === null) return 1
      if (b.memberId === null) return -1
      return b.companies.length - a.companies.length
    })

  // Scoped to this User's own assignment, plus — as a Sponsorship Advisor —
  // every Member they supervise (spec/domain.md Rule 9). Defaults to the
  // scoped view only when the User has a stake here, otherwise defaulting to
  // "mine" would just show an empty list.
  const {
    scopeToMine,
    setScopeOverride,
    visibleItems: visibleFollowUpGroups,
    supervisedMemberIds,
  } = useMyAssignmentScope(
    followUpGroups,
    (g) => g.memberId,
    advisorAssignments,
    currentUserId
  )

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold">広告進捗</h1>
        <p className="text-muted-foreground">
          {selectedYear ? `第${selectedYear.editionNumber}回` : ""}・全{menus.length}協賛メニューの広告データ提出状況
        </p>
      </div>
      <PastYearNotice year={selectedYear} />

      <ErrorBanner
        message={
          (invalidYearSelection ? "指定された年度が見つかりません。" : null) ||
          yearError ||
          error ||
          (activeYearId
            ? sponsorshipMenusCache.error(activeYearId) ||
              sponsorshipContentsCache.error(activeYearId) ||
              advisorAssignmentsCache.error(activeYearId)
            : null)
        }
      />

      {yearLoading || loading || catalogLoading ? (
        <LoadingBlock />
      ) : invalidYearSelection ? (
        <EmptyBlock message="指定された年度が見つかりません。" />
      ) : !activeYearId ? (
        <EmptyBlock message="年度が未作成です。年度画面から作成してください。" />
      ) : (
        <>
          <div className="rounded-md border p-4">
            <h2 className="mb-3 font-medium">ステータス別サマリ</h2>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-5">
              {statusSummary.map(({ status, count }) => (
                <StatTile
                  key={status}
                  label={SPONSORSHIP_CONTENT_STATUS_LABEL[status]}
                  value={`${count}件`}
                  dotClassName={STATUS_DOT_CLASS[status]}
                />
              ))}
            </div>
          </div>

          <div className="rounded-md border p-4">
            <h2 className="mb-1 font-medium">協賛メニュー別ステータス内訳</h2>
            <p className="mb-3 text-sm text-muted-foreground">
              提出率が低いメニューほど上に表示しています。上限があるメニューは契約数量の埋まりも表示します。
            </p>
            <Table className="min-w-[720px]">
              <TableHeader>
                <TableRow>
                  <TableHead>協賛メニュー</TableHead>
                  {STATUS_ORDER.map((status) => (
                    <TableHead key={status} className="text-center">
                      {SPONSORSHIP_CONTENT_STATUS_LABEL[status]}
                    </TableHead>
                  ))}
                  <TableHead>提出率</TableHead>
                  <TableHead>埋まり</TableHead>
                  <TableHead className="text-right">契約数</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {menuBreakdown.length === 0 ? (
                  <EmptyRow
                    colSpan={STATUS_ORDER.length + 4}
                    message="協賛メニューがまだありません。"
                  />
                ) : (
                  menuBreakdown.map(
                    ({ menu, counts, total, contractedQuantity, submittedRatio }) => (
                    <TableRow key={menu.id}>
                      <TableCell className="font-medium whitespace-nowrap">
                        {menu.name}
                      </TableCell>
                      {STATUS_ORDER.map((status) => (
                        <TableCell key={status} className="text-center">
                          {counts[status] > 0 ? (
                            <Link
                              href={`/sponsorship-contents?menuId=${menu.id}&status=${status}&yearId=${encodeURIComponent(activeYearId)}`}
                              className={`font-semibold tabular-nums hover:underline ${STATUS_TEXT_CLASS[status]}`}
                            >
                              {counts[status]}
                            </Link>
                          ) : (
                            <span className="text-muted-foreground">0</span>
                          )}
                        </TableCell>
                      ))}
                      <TableCell className="min-w-36">
                        {submittedRatio === null ? (
                          <span className="text-sm text-muted-foreground">
                            契約なし
                          </span>
                        ) : (
                          <div className="flex flex-col gap-1">
                            <div className="h-1.5 rounded bg-muted">
                              <div
                                className="h-1.5 rounded bg-emerald-500"
                                style={{ width: `${submittedRatio * 100}%` }}
                              />
                            </div>
                            <span className="text-xs text-muted-foreground tabular-nums">
                              {counts.COMPLETED + counts.SUBMITTED} / {total} 件
                            </span>
                          </div>
                        )}
                      </TableCell>
                      <TableCell>
                        <FillMeter
                          contracted={contractedQuantity}
                          cap={menu.maxQuantity}
                        />
                      </TableCell>
                      <TableCell className="text-right tabular-nums">
                        {total}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          <div className="rounded-md border p-4">
            <div className="mb-1 flex items-center justify-between">
              <h2 className="font-medium">要フォロー — 担当メンバー別</h2>
              <label className="flex items-center gap-2 text-sm text-muted-foreground">
                自分の担当のみ
                <Switch
                  checked={scopeToMine}
                  onCheckedChange={(checked) => setScopeOverride(checked)}
                />
              </label>
            </div>
            <p className="mb-3 text-sm text-muted-foreground">
              提出済み以外の契約メニューを1件以上持つ企業を、担当実働メンバーごとに表示しています。
              {scopeToMine &&
                "自分が担当、またはアドバイザーとして担当しているメンバーの分のみ表示中です。"}
            </p>
            {visibleFollowUpGroups.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                {scopeToMine
                  ? "自分の担当分に、現在フォローが必要な広告データはありません。"
                  : "現在、未提出の広告データはありません。"}
              </p>
            ) : (
              <div className="flex flex-col gap-5">
                {visibleFollowUpGroups.map(({ memberId, member, companies }) => (
                  <div key={memberId ?? UNASSIGNED_KEY}>
                    <div className="mb-2 flex items-baseline justify-between">
                      <div className="font-medium">
                        {member}
                        {memberId !== null && (
                          <span className="ml-1.5 text-xs text-muted-foreground">
                            {memberId === currentUserId
                              ? "あなたの担当"
                              : supervisedMemberIds.has(memberId)
                                ? "担当している実働メンバー"
                                : "実働メンバー"}
                          </span>
                        )}
                      </div>
                      <Badge variant="destructive">
                        {companies.length}社が未提出
                      </Badge>
                    </div>
                    <Table>
                      <TableBody>
                        {companies.map((c) => (
                          <TableRow key={c.companyId}>
                            <TableCell className="w-56 font-medium">
                              <Link
                                href={`/sponsorship-contents?companyName=${encodeURIComponent(c.companyName)}&yearId=${encodeURIComponent(activeYearId)}`}
                                className="hover:underline"
                              >
                                {c.companyName}
                              </Link>
                            </TableCell>
                            <TableCell>
                              <div className="flex flex-col gap-1">
                                {c.pending.map((p, i) => (
                                  <div
                                    key={i}
                                    className="flex items-center gap-2 text-sm"
                                  >
                                    <span>{p.menuName}</span>
                                    <span
                                      className={`text-xs ${STATUS_TEXT_CLASS[p.status]}`}
                                    >
                                      {getSponsorshipContentStatusLabel(
                                        p.status,
                                        p.productionSource
                                      )}
                                    </span>
                                  </div>
                                ))}
                              </div>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                ))}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  )
}
