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
} from "@/components/confirmed-sponsorship-creation-form"
import { SponsorshipContentSection } from "@/components/sponsorship-content-section"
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
  createConfirmedSponsorshipWithContents,
  createPayment,
  getConfirmedSponsorshipByCompany,
  getPaymentByConfirmedSponsorship,
  getCompany,
  listSponsorshipContents,
  listActivityLogsByCompany,
  updateCompanyContact,
  updateCompanyPhase,
  updateCompanyProgress,
  updateCompanyStatus,
} from "@/lib/data/sponsorship"
import { addBusinessDays, businessToday } from "@/lib/business-date"
import { receiptPaymentDate } from "@/lib/payment-labels"
import { getErrorMessage } from "@/lib/errors"
import type { InvoiceData } from "@/lib/pdf/invoice-document"
import { companyContact, websiteHref } from "@/lib/company-contact"
import {
  PAYMENT_STATUS_BADGE_VARIANT,
  PAYMENT_STATUS_LABEL,
} from "@/lib/payment-labels"
import type { ActivityLog } from "@/types/activity-log"
import type { SponsorshipContent } from "@/types/sponsorship-content"
import type { Payment } from "@/types/payment"
import type { ConfirmedSponsorship } from "@/types/confirmed-sponsorship"
import { EMPTY_YEAR_DOCUMENT_ISSUER } from "@/types/year"
import type {
  CompanyStatus,
  SponsorshipPhase,
  SponsorshipProgress,
  Company,
  CompanyContact as CompanyContactType,
} from "@/types/company"

const currencyFormatter = new Intl.NumberFormat("ja-JP", {
  style: "currency",
  currency: "JPY",
})

/**
 * Company Detail — main operation screen (spec/frontend.md#Company Detail).
 * Aggregates company info, assignment, contract, contract menus, progress, invoice, payment.
 */
export default function CompanyDetailPage() {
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
    sponsorshipContentsAcrossYear: sponsorshipContentsCache,
    companies: companiesCache,
    payments: paymentsCache,
  } = useYearCatalog()

  const [loading, setLoading] = useState(true)
  const [company, setCompany] = useState<Company | null>(null)
  const [contract, setContract] = useState<ConfirmedSponsorship | null>(null)
  const [sponsorshipContents, setSponsorshipContents] = useState<SponsorshipContent[]>([])
  const [payment, setPayment] = useState<Payment | null>(null)
  const [activityLogs, setActivityLogs] = useState<ActivityLog[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const yearId = company?.yearId ?? null
  const scopedYear = years.find((year) => year.id === yearId) ?? null
  const isPastYear = Boolean(
    company && (yearsLoading || scopedYear?.isActive === false)
  )
  const menus = sponsorshipMenusCache.data(yearId)
  const advisorAssignments = advisorAssignmentsCache.data(yearId)

  const yearSponsorshipContents = sponsorshipContentsCache.data(yearId)
  useEffect(() => {
    if (!yearId) return
    sponsorshipContentsCache.ensure(yearId).catch(() => {})
  }, [yearId, yearSponsorshipContents, sponsorshipContentsCache])
  const contractedQuantityByMenu = useMemo(() => {
    const quantities: Record<string, number> = {}
    for (const sponsorshipContent of yearSponsorshipContents) {
      quantities[sponsorshipContent.sponsorshipMenuId] =
        (quantities[sponsorshipContent.sponsorshipMenuId] ?? 0) + sponsorshipContent.quantity
    }
    return quantities
  }, [yearSponsorshipContents])

  const applyCompanyScope = useCallback(async (c: Company) => {
    setCompany(c)
    const ct = await getConfirmedSponsorshipByCompany(c.id)
    setContract(ct)
    if (ct) {
      const [cms, pay] = await Promise.all([
        listSponsorshipContents(ct.id),
        getPaymentByConfirmedSponsorship(ct.id),
      ])
      setSponsorshipContents(cms)
      setPayment(pay)
    } else {
      setSponsorshipContents([])
      setPayment(null)
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      setError(null)
      try {
        const c = await getCompany(id)
        if (cancelled) return
        if (!c) {
          setCompany(null)
          return
        }
        await Promise.all([
          applyCompanyScope(c),
          ensureUsers(),
          sponsorshipMenusCache.ensure(c.yearId),
          advisorAssignmentsCache.ensure(c.yearId),
        ])
      } catch (e) {
        if (!cancelled) {
          setCompany(null)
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
      const c = await getCompany(id)
      if (!c) {
        setCompany(null)
        setContract(null)
        setSponsorshipContents([])
        setPayment(null)
        setActivityLogs([])
        return
      }
      await applyCompanyScope(c)
    } catch (e) {
      setCompany(null)
      setError(getErrorMessage(e, { fallback: "読み込みに失敗しました" }))
    } finally {
      setLoading(false)
    }
  }, [id, applyCompanyScope])

  const refreshContractScope = useCallback(async () => {
    try {
      const c = await getCompany(id)
      if (c) await applyCompanyScope(c)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "契約情報の再読み込みに失敗しました" }))
    }
  }, [id, applyCompanyScope])

  useEffect(() => {
    if (!company || !canViewActivityLogs) return
    let cancelled = false
    listActivityLogsByCompany(company.id)
      .then((logs) => {
        if (!cancelled) setActivityLogs(logs)
      })
      .catch(() => {
        if (!cancelled) setActivityLogs([])
      })
    return () => {
      cancelled = true
    }
  }, [company, canViewActivityLogs])

  const memberAdvisorNames = useMemo(() => {
    const memberId = company?.assignedMemberId
    if (!memberId) return []
    return advisorAssignments
      .filter((a) => a.memberId === memberId)
      .map((a) => users.find((u) => u.id === a.advisorId)?.name ?? "(不明なユーザー)")
  }, [advisorAssignments, users, company])

  const invoiceData: InvoiceData | null = useMemo(() => {
    if (!company || !contract) return null
    const today = businessToday()
    return {
      companyName: company.companyName,
      contactPersonName: company.contactPersonName,
      subject: "技大祭企業協賛",
      issuedDate: today,
      deadline: addBusinessDays(today, 14),
      staffName: company.assignedMemberName ?? "",
      remark: contract.remarks,
      items: sponsorshipContents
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
  }, [company, contract, sponsorshipContents, menus, scopedYear])

  if (loading) {
    return <LoadingBlock />
  }

  if (error && !company) {
    return (
      <div className="flex flex-col gap-3">
        <h1 className="text-2xl font-semibold">読み込みエラー</h1>
        <ErrorBanner message={error} />
        <Link
          href="/companies"
          className="text-sm hover:underline"
        >
          協賛企業(年度別)に戻る
        </Link>
      </div>
    )
  }

  if (!company) {
    return (
      <div className="flex flex-col gap-2">
        <h1 className="text-2xl font-semibold">見つかりません</h1>
        <Link href="/companies" className="text-sm hover:underline">
          協賛企業(年度別)に戻る
        </Link>
      </div>
    )
  }

  const yc = company
  const siteHref = websiteHref(company.website)

  async function handleAssign(userId: string | null) {
    setError(null)
    setBusy(true)
    try {
      await assignMember(yc.id, userId)
      const name = users.find((u) => u.id === userId)?.name ?? null
      setCompany((prev) =>
        prev
          ? {
              ...prev,
              assignedMemberId: userId,
              assignedMemberName: name,
            }
          : prev
      )
      companiesCache.invalidate(yc.yearId)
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
      await updateCompanyProgress(yc.id, progress)
      setCompany((prev) => (prev ? { ...prev, progress } : prev))
      companiesCache.invalidate(yc.yearId)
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
      await updateCompanyStatus(yc.id, companyStatus)
      setCompany((prev) => (prev ? { ...prev, companyStatus } : prev))
      companiesCache.invalidate(yc.yearId)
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
      await updateCompanyPhase(yc.id, phase)
      setCompany((prev) => (prev ? { ...prev, phase } : prev))
      companiesCache.invalidate(yc.yearId)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "フェーズの更新に失敗しました" }))
    } finally {
      setBusy(false)
    }
  }

  async function handleContactChange(patch: Partial<CompanyContactType>) {
    setError(null)
    setBusy(true)
    try {
      const next = { ...companyContact(yc), ...patch }
      const updated = await updateCompanyContact(yc.id, next)
      setCompany(updated)
      companiesCache.invalidate(yc.yearId)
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
      await createConfirmedSponsorshipWithContents(yc.id, input)
      sponsorshipContentsCache.invalidate(yc.yearId)
      companiesCache.invalidate(yc.yearId)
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
              href={`/companies?yearId=${encodeURIComponent(company.yearId)}`}
              className="hover:underline"
            >
              協賛企業(年度別)
            </Link>
          </p>
          <h1 className="text-2xl font-semibold">{company.companyName}</h1>
          <p className="text-muted-foreground">
            {company.companyNameKana || "カナ未登録"}
          </p>
          <div className="mt-1 flex min-w-0 items-center gap-2 text-sm">
            <div className="min-w-0 flex-1">
              <EditableTextField
                aria-label="Webサイト"
                value={company.website}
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
        contact={companyContact(company)}
        onChange={(patch) => void handleContactChange(patch)}
        disabled={busy || isPastYear || !canEditStatusPhaseProgress}
      />

      <AssignmentSection
        assignedMemberId={company.assignedMemberId}
        assignedMemberName={company.assignedMemberName}
        advisorNames={memberAdvisorNames}
        users={users}
        onAssign={(userId) => void handleAssign(userId)}
        assignDisabled={busy || !canEditAssignee}
        companyStatus={company.companyStatus}
        onCompanyStatusChange={(value) => void handleCompanyStatus(value)}
        phase={company.phase}
        onPhaseChange={(value) => void handlePhase(value)}
        progress={company.progress}
        onProgressChange={(value) => void handleProgress(value)}
        statusPhaseProgressDisabled={busy || isPastYear || !canEditStatusPhaseProgress}
        readOnly={isPastYear}
      />

      <Separator />

      <section className="flex flex-col gap-4">
        {contract ? (
          <SponsorshipContentSection
            key={contract.id}
            contractId={contract.id}
            initialSponsorshipContents={sponsorshipContents}
            totalAmount={contract.totalAmount}
            menus={menus}
            contractedQuantityByMenu={contractedQuantityByMenu}
            readOnly={isPastYear}
            onChanged={(nextMenus) => {
              setSponsorshipContents(nextMenus)
              sponsorshipContentsCache.invalidate(yc.yearId)
              companiesCache.invalidate(yc.yearId)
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
                    companyName: company.companyName,
                    amount:
                      payment.status === "CONFIRMED"
                        ? payment.receivedAmount ?? payment.amount
                        : payment.amount,
                    issuedDate: businessToday(),
                    paymentDate: receiptPaymentDate(payment),
                    issuer: scopedYear ?? EMPTY_YEAR_DOCUMENT_ISSUER,
                  }}
                  fileName={`領収書_${company.companyName}.pdf`}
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
                契約日 {contract.confirmedDate}
              </div>
            </div>
          </div>
        ) : (
          <p className="rounded-md border border-dashed p-4 text-sm text-muted-foreground">
            契約はまだありません。上の協賛メニューから作成します。
          </p>
        )}
      </section>

      {canViewActivityLogs && company && (
        <ActivityLogSection
          logs={activityLogs}
          companyId={company.id}
          currentUserId={currentUser?.id ?? null}
          isPastYear={isPastYear}
          onRefresh={() => {
            listActivityLogsByCompany(company.id)
              .then(setActivityLogs)
              .catch(() => setActivityLogs([]))
          }}
        />
      )}
    </div>
  )
}
