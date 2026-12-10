"use client"

import { useCallback, useEffect, useMemo, useState } from "react"
import Link from "next/link"
import { useParams } from "next/navigation"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { ActivityLogSection } from "@/components/activity-log-section"
import { AssignmentSection } from "@/components/assignment-section"
import { CompanyInfoSection } from "@/components/company-info-section"
import { EditableTextField } from "@/components/editable-text-field"
import {
  ContractCreationForm,
  type ContractCreationInput,
} from "@/components/contract-creation-form"
import { ContractMenuSection } from "@/components/contract-menu-section"
import { PastYearNotice } from "@/components/past-year-notice"
import { useActiveYear } from "@/components/active-year-provider"
import { useCurrentUser } from "@/components/current-user-provider"
import { useUsers } from "@/components/users-provider"
import { useYearCatalog } from "@/components/year-catalog-provider"
import { InvoiceGeneratorModal } from "@/components/invoice-generator-modal"
import { ReceiptGeneratorModal } from "@/components/receipt-generator-modal"
import { ErrorBanner, LoadingBlock } from "@/components/query-state"
import { isApiEnabled } from "@/lib/api/client"
import { canAccess } from "@/lib/auth/roles"
import {
  assignMember,
  createContractWithMenus,
  createPayment,
  getContractByYearlyCompany,
  getPaymentByContract,
  getYearlyCompany,
  listContractMenus,
  listActivityLogsByYearlyCompany,
  updateYearlyCompanyContact,
  updateYearlyCompanyPhase,
  updateYearlyCompanyProgress,
  updateYearlyCompanyStatus,
} from "@/lib/data/sponsorship"
import { addBusinessDays, businessToday } from "@/lib/business-date"
import { receiptPaymentDate } from "@/lib/payment-labels"
import { getErrorMessage } from "@/lib/errors"
import type { InvoiceData } from "@/lib/pdf/invoice-document"
import { yearlyCompanyContact, websiteHref } from "@/lib/yearly-company-contact"
import {
  PAYMENT_STATUS_BADGE_VARIANT,
  PAYMENT_STATUS_LABEL,
} from "@/lib/payment-labels"
import type { ActivityLog } from "@/types/activity-log"
import type { ContractMenu } from "@/types/contract-menu"
import type { Payment } from "@/types/payment"
import type { SponsorshipContract } from "@/types/sponsorship-contract"
import { EMPTY_YEAR_DOCUMENT_ISSUER } from "@/types/year"
import type {
  CompanyStatus,
  SponsorshipPhase,
  SponsorshipProgress,
  YearlyCompany,
  YearlyCompanyContact,
} from "@/types/yearly-company"

const currencyFormatter = new Intl.NumberFormat("ja-JP", {
  style: "currency",
  currency: "JPY",
})

/**
 * Yearly Company Detail — main operation screen (spec/frontend.md#Yearly Company Detail).
 * Aggregates company info, assignment, contract, contract menus, progress, invoice, payment.
 */
export default function YearlyCompanyDetailPage() {
  const params = useParams<{ id: string }>()
  const id = params.id
  const { currentUser } = useCurrentUser()
  const canEditStatusPhaseProgress = canAccess(currentUser?.roles, [
    "SPONSORSHIP_MEMBER",
    "ADMINISTRATOR",
  ])
  const { years, loading: yearsLoading } = useActiveYear()
  const canEditAssignee = canAccess(currentUser?.roles, ["ADMINISTRATOR"])
  const canManageContract = canAccess(currentUser?.roles, [
    "SPONSORSHIP_MEMBER",
    "ADMINISTRATOR",
  ])
  const canCreatePayment = canAccess(currentUser?.roles, [
    "SPONSORSHIP_MEMBER",
    "ADMINISTRATOR",
    "FINANCE_DEPARTMENT",
  ])
  // 活動記録 is sales history: Finance-only and no-Role Users do not see it
  // (spec/frontend.md#活動記録, Issue #167).
  const canViewActivityLogs = canAccess(currentUser?.roles, [
    "SPONSORSHIP_MEMBER",
    "ADVISOR",
    "ADVERTISEMENT_MANAGER",
    "ADMINISTRATOR",
  ])
  const { users, ensureUsers } = useUsers()
  const {
    sponsorshipMenus: sponsorshipMenusCache,
    advisorAssignments: advisorAssignmentsCache,
    contractMenusAcrossYear: contractMenusCache,
    yearlyCompanies: yearlyCompaniesCache,
    payments: paymentsCache,
  } = useYearCatalog()

  const [loading, setLoading] = useState(true)
  const [yearlyCompany, setYearlyCompany] = useState<YearlyCompany | null>(null)
  const [contract, setContract] = useState<SponsorshipContract | null>(null)
  const [contractMenus, setContractMenus] = useState<ContractMenu[]>([])
  const [payment, setPayment] = useState<Payment | null>(null)
  const [activityLogs, setActivityLogs] = useState<ActivityLog[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const yearId = yearlyCompany?.yearId ?? null
  const scopedYear = years.find((year) => year.id === yearId) ?? null
  const isPastYear = Boolean(
    yearlyCompany && (yearsLoading || scopedYear?.isActive === false)
  )
  const menus = sponsorshipMenusCache.data(yearId)
  const advisorAssignments = advisorAssignmentsCache.data(yearId)

  /*
   * The Year's contracted quantity per Sponsorship Menu, for the capacity
   * warning on the contract creation form and "メニューを追加"
   * (spec/frontend.md#Yearly Company Detail). The list is fetched again after
   * it is invalidated by a Contract Menu change. A failure only hides the
   * warning, so it is ignored here.
   */
  const yearContractMenus = contractMenusCache.data(yearId)
  useEffect(() => {
    if (!yearId) return
    contractMenusCache.ensure(yearId).catch(() => {})
  }, [yearId, yearContractMenus, contractMenusCache])
  const contractedQuantityByMenu = useMemo(() => {
    const quantities: Record<string, number> = {}
    for (const contractMenu of yearContractMenus) {
      quantities[contractMenu.sponsorshipMenuId] =
        (quantities[contractMenu.sponsorshipMenuId] ?? 0) + contractMenu.quantity
    }
    return quantities
  }, [yearContractMenus])

  const applyCompanyScope = useCallback(async (yc: YearlyCompany) => {
    setYearlyCompany(yc)
    const ct = await getContractByYearlyCompany(yc.id)
    setContract(ct)
    if (ct) {
      const [cms, pay] = await Promise.all([
        listContractMenus(ct.id),
        getPaymentByContract(ct.id),
      ])
      setContractMenus(cms)
      setPayment(pay)
    } else {
      setContractMenus([])
      setPayment(null)
    }
  }, [])

  /* Data fetch for route param — setState after async I/O is intentional. */
  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      setError(null)
      try {
        const yc = await getYearlyCompany(id)
        if (cancelled) return
        if (!yc) {
          setYearlyCompany(null)
          return
        }
        await Promise.all([
          applyCompanyScope(yc),
          ensureUsers(),
          sponsorshipMenusCache.ensure(yc.yearId),
          advisorAssignmentsCache.ensure(yc.yearId),
        ])
      } catch (e) {
        if (!cancelled) {
          setYearlyCompany(null)
          setError(getErrorMessage(e, { fallback: "読み込みに失敗しました" }))
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void load()
    return () => {
      cancelled = true
    }
  }, [id, applyCompanyScope, ensureUsers, sponsorshipMenusCache, advisorAssignmentsCache])

  const reloadCompanyScope = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const yc = await getYearlyCompany(id)
      if (!yc) {
        setYearlyCompany(null)
        setContract(null)
        setContractMenus([])
        setPayment(null)
        setActivityLogs([])
        return
      }
      await applyCompanyScope(yc)
    } catch (e) {
      setYearlyCompany(null)
      setError(getErrorMessage(e, { fallback: "読み込みに失敗しました" }))
    } finally {
      setLoading(false)
    }
  }, [id, applyCompanyScope])

  // After a Contract Menu change, read the contract total and the Payment
  // (which the server may have resynchronized or removed) again — without the
  // full-page loading state. The Yearly Company is fetched again too, so the
  // new object also refetches 活動記録 (the effect below).
  const refreshContractScope = useCallback(async () => {
    try {
      const yc = await getYearlyCompany(id)
      if (yc) await applyCompanyScope(yc)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "契約情報の再読み込みに失敗しました" }))
    }
  }, [id, applyCompanyScope])

  /*
   * 活動記録 is fetched apart from the rest of the company, only for the Roles
   * that see it, so a Finance-only User still opens the screen. It refetches
   * whenever the Yearly Company is reloaded or updated, to show new entries.
   */
  useEffect(() => {
    if (!yearlyCompany || !canViewActivityLogs) return
    let cancelled = false
    listActivityLogsByYearlyCompany(yearlyCompany.id)
      .then((logs) => {
        if (!cancelled) setActivityLogs(logs)
      })
      .catch(() => {
        // Supplementary view (spec/frontend.md#活動記録): leave it empty.
        if (!cancelled) setActivityLogs([])
      })
    return () => {
      cancelled = true
    }
  }, [yearlyCompany, canViewActivityLogs])

  const memberAdvisorNames = useMemo(() => {
    const memberId = yearlyCompany?.assignedMemberId
    if (!memberId) return []
    return advisorAssignments
      .filter((a) => a.memberId === memberId)
      .map((a) => users.find((u) => u.id === a.advisorId)?.name ?? "(不明なユーザー)")
  }, [advisorAssignments, users, yearlyCompany])

  const invoiceData: InvoiceData | null = useMemo(() => {
    if (!yearlyCompany || !contract) return null
    const today = businessToday()
    return {
      companyName: yearlyCompany.companyName,
      contactPersonName: yearlyCompany.contactPersonName,
      subject: "技大祭企業協賛",
      issuedDate: today,
      deadline: addBusinessDays(today, 14),
      staffName: yearlyCompany.assignedMemberName ?? "",
      remark: contract.remarks,
      // Goods sponsorship lines are not printed (spec/frontend.md#Invoice and
      // Receipt Documents → Invoice line items).
      items: contractMenus
        .filter((cm) => !cm.isGoodsSponsorship)
        .map((cm) => ({
          name:
            menus.find((m) => m.id === cm.sponsorshipMenuId)?.name ??
            "(不明なメニュー)",
          quantity: cm.quantity,
          unitPrice: cm.unitPrice,
        })),
      totalAmount: contract.totalAmount,
      issuer: scopedYear ?? EMPTY_YEAR_DOCUMENT_ISSUER,
    }
  }, [yearlyCompany, contract, contractMenus, menus, scopedYear])

  if (loading) {
    return <LoadingBlock />
  }

  if (error && !yearlyCompany) {
    return (
      <div className="flex flex-col gap-3">
        <h1 className="text-2xl font-semibold">読み込みエラー</h1>
        <ErrorBanner message={error} />
        <Link
          href="/yearly-companies"
          className="text-sm hover:underline"
        >
          協賛企業(年度別)に戻る
        </Link>
      </div>
    )
  }

  if (!yearlyCompany) {
    return (
      <div className="flex flex-col gap-2">
        <h1 className="text-2xl font-semibold">見つかりません</h1>
        <Link href="/yearly-companies" className="text-sm hover:underline">
          協賛企業(年度別)に戻る
        </Link>
      </div>
    )
  }

  const yc = yearlyCompany
  const siteHref = websiteHref(yearlyCompany.website)

  async function handleAssign(userId: string | null) {
    setError(null)
    setBusy(true)
    try {
      await assignMember(yc.id, userId)
      const name = users.find((u) => u.id === userId)?.name ?? null
      setYearlyCompany((prev) =>
        prev
          ? {
              ...prev,
              assignedMemberId: userId,
              assignedMemberName: name,
            }
          : prev
      )
      yearlyCompaniesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(
        getErrorMessage(e, { fallback: "担当メンバーの更新に失敗しました" })
      )
    } finally {
      setBusy(false)
    }
  }

  async function handleProgress(progress: SponsorshipProgress) {
    setError(null)
    setBusy(true)
    try {
      await updateYearlyCompanyProgress(yc.id, progress)
      setYearlyCompany((prev) => (prev ? { ...prev, progress } : prev))
      yearlyCompaniesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "進捗の更新に失敗しました" }))
    } finally {
      setBusy(false)
    }
  }

  async function handleCompanyStatus(companyStatus: CompanyStatus) {
    setError(null)
    setBusy(true)
    try {
      await updateYearlyCompanyStatus(yc.id, companyStatus)
      setYearlyCompany((prev) => (prev ? { ...prev, companyStatus } : prev))
      yearlyCompaniesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(
        getErrorMessage(e, { fallback: "企業ステータスの更新に失敗しました" })
      )
    } finally {
      setBusy(false)
    }
  }

  async function handlePhase(phase: SponsorshipPhase) {
    setError(null)
    setBusy(true)
    try {
      await updateYearlyCompanyPhase(yc.id, phase)
      setYearlyCompany((prev) => (prev ? { ...prev, phase } : prev))
      yearlyCompaniesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "フェーズの更新に失敗しました" }))
    } finally {
      setBusy(false)
    }
  }

  async function handleContactChange(patch: Partial<YearlyCompanyContact>) {
    setError(null)
    setBusy(true)
    try {
      const next = { ...yearlyCompanyContact(yc), ...patch }
      const updated = await updateYearlyCompanyContact(yc.id, next)
      setYearlyCompany(updated)
      yearlyCompaniesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(
        getErrorMessage(e, { fallback: "企業情報の更新に失敗しました" })
      )
    } finally {
      setBusy(false)
    }
  }

  async function handleCreateContract(
    input: ContractCreationInput
  ): Promise<boolean> {
    setError(null)
    setBusy(true)
    try {
      await createContractWithMenus(yc.id, input)
      contractMenusCache.invalidate(yc.yearId)
      yearlyCompaniesCache.invalidate(yc.yearId)
      paymentsCache.invalidate(yc.yearId)
      await reloadCompanyScope()
      return true
    } catch (e) {
      setError(
        getErrorMessage(e, {
          fallback: "契約の作成に失敗しました",
          overrides: {
            CONFLICT:
              "この企業には既に契約が存在するか、無効になった協賛メニューが含まれています。画面を再読み込みしてください。",
          },
        })
      )
      return false
    } finally {
      setBusy(false)
    }
  }

  async function handleCreatePayment() {
    if (!contract) return
    setBusy(true)
    setError(null)
    try {
      const created = await createPayment(contract.id)
      setPayment(created)
      paymentsCache.invalidate(yc.yearId)
    } catch (e) {
      setError(
        getErrorMessage(e, { fallback: "入金レコードの作成に失敗しました" })
      )
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      {!isApiEnabled() && (
        <p className="rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground">
          開発モード: `NEXT_PUBLIC_API_BASE_URL`
          が未設定のためモックデータを使用しています。認証は開発用のスタブです。
        </p>
      )}
      <PastYearNotice year={scopedYear} />

      <ErrorBanner message={error} />

      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground">
            <Link
              href={`/yearly-companies?yearId=${encodeURIComponent(yearlyCompany.yearId)}`}
              className="hover:underline"
            >
              協賛企業(年度別)
            </Link>
          </p>
          <h1 className="text-2xl font-semibold">{yearlyCompany.companyName}</h1>
          <p className="text-muted-foreground">
            {yearlyCompany.companyNameKana || "カナ未登録"}
          </p>
          <div className="mt-1 flex min-w-0 items-center gap-2 text-sm">
            <div className="min-w-0 flex-1">
              <EditableTextField
                aria-label="Webサイト"
                value={yearlyCompany.website}
                placeholder="Webサイト未登録"
                disabled={busy || isPastYear || !canEditStatusPhaseProgress}
                onChange={(website) => void handleContactChange({ website })}
              />
            </div>
            {siteHref && (
              <a
                href={siteHref}
                target="_blank"
                rel="noopener noreferrer"
                className="shrink-0 text-primary hover:underline"
              >
                開く
              </a>
            )}
          </div>
        </div>
      </div>

      <CompanyInfoSection
        contact={yearlyCompanyContact(yearlyCompany)}
        onChange={(patch) => void handleContactChange(patch)}
        disabled={busy || isPastYear || !canEditStatusPhaseProgress}
      />

      <AssignmentSection
        assignedMemberId={yearlyCompany.assignedMemberId}
        assignedMemberName={yearlyCompany.assignedMemberName}
        advisorNames={memberAdvisorNames}
        users={users}
        onAssign={(userId) => void handleAssign(userId)}
        assignDisabled={busy || !canEditAssignee}
        companyStatus={yearlyCompany.companyStatus}
        onCompanyStatusChange={(value) => void handleCompanyStatus(value)}
        phase={yearlyCompany.phase}
        onPhaseChange={(value) => void handlePhase(value)}
        progress={yearlyCompany.progress}
        onProgressChange={(value) => void handleProgress(value)}
        statusPhaseProgressDisabled={busy || isPastYear || !canEditStatusPhaseProgress}
        readOnly={isPastYear}
      />

      <Separator />

      <section className="flex flex-col gap-4">
        {contract ? (
          <ContractMenuSection
            key={contract.id}
            contractId={contract.id}
            initialContractMenus={contractMenus}
            totalAmount={contract.totalAmount}
            menus={menus}
            contractedQuantityByMenu={contractedQuantityByMenu}
            readOnly={isPastYear}
            onChanged={(nextMenus) => {
              setContractMenus(nextMenus)
              contractMenusCache.invalidate(yc.yearId)
              yearlyCompaniesCache.invalidate(yc.yearId)
              void refreshContractScope()
            }}
          />
        ) : (
          <>
            <h2 className="font-medium">協賛メニュー</h2>
            {canManageContract && !isPastYear ? (
              <ContractCreationForm
                menus={menus}
                busy={busy}
                onCreate={handleCreateContract}
                contractedQuantityByMenu={contractedQuantityByMenu}
              />
            ) : (
              <p className="rounded-md border border-dashed p-4 text-sm text-muted-foreground">
                まだ契約がありません。
              </p>
            )}
          </>
        )}
      </section>

      <Separator />

      <section className="flex flex-col gap-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className="font-medium">契約</h2>
          {contract && invoiceData && (
            <div className="flex flex-wrap items-center gap-2">
              <InvoiceGeneratorModal
                initialData={invoiceData}
                fileName={`請求書_${invoiceData.companyName}.pdf`}
              />
              {contract.totalAmount > 0 && !payment && canCreatePayment && !isPastYear && (
                <Button
                  variant="outline"
                  size="sm"
                  disabled={busy}
                  onClick={() => void handleCreatePayment()}
                >
                  入金レコードを作成
                </Button>
              )}
              {payment && (
                <ReceiptGeneratorModal
                  initialData={{
                    companyName: yearlyCompany.companyName,
                    amount:
                      payment.status === "CONFIRMED"
                        ? payment.receivedAmount ?? payment.amount
                        : payment.amount,
                    issuedDate: businessToday(),
                    paymentDate: receiptPaymentDate(payment),
                    issuer: scopedYear ?? EMPTY_YEAR_DOCUMENT_ISSUER,
                  }}
                  fileName={`領収書_${yearlyCompany.companyName}.pdf`}
                />
              )}
            </div>
          )}
        </div>

        {contract ? (
          <div className="grid gap-3 rounded-md border p-4 text-sm sm:grid-cols-2">
            <div>
              <div className="text-muted-foreground">入金状況</div>
              <div>
                {payment ? (
                  <Badge variant={PAYMENT_STATUS_BADGE_VARIANT[payment.status]}>
                    {PAYMENT_STATUS_LABEL[payment.status]}
                  </Badge>
                ) : contract.totalAmount > 0 ? (
                  "未作成"
                ) : (
                  "物品協賛（入金なし）"
                )}
              </div>
            </div>
            <div>
              <div className="text-muted-foreground">合計金額</div>
              <div>
                {currencyFormatter.format(contract.totalAmount)}
              </div>
              <div className="mt-1 text-xs text-muted-foreground">
                契約日 {contract.contractDate}
              </div>
            </div>
          </div>
        ) : (
          <p className="rounded-md border border-dashed p-4 text-sm text-muted-foreground">
            契約はまだありません。上の協賛メニューから作成します。
          </p>
        )}
      </section>

      {canViewActivityLogs && yearlyCompany && (
        <ActivityLogSection
          logs={activityLogs}
          yearlyCompanyId={yearlyCompany.id}
          currentUserId={currentUser?.id ?? null}
          isPastYear={isPastYear}
          onRefresh={() => {
            listActivityLogsByYearlyCompany(yearlyCompany.id)
              .then(setActivityLogs)
              .catch(() => setActivityLogs([]))
          }}
        />
      )}
    </div>
  )
}
