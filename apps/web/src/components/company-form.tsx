"use client"

import { useState } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSeparator,
  FieldSet,
} from "@/components/ui/field"
import { ErrorBanner } from "@/components/query-state"
import { useCurrentUser } from "@/components/current-user-provider"
import { createCompany, updateCompany } from "@/lib/data/companies"
import { getErrorMessage } from "@/lib/errors"
import { canAccess } from "@/lib/auth/roles"
import type { CompanyMaster } from "@/types/company-master"

const ALLOWED_ROLES = ["SPONSORSHIP_MEMBER", "ADMINISTRATOR"]

type CompanyFormValues = Omit<CompanyMaster, "id" | "createdAt" | "updatedAt">

const EMPTY_VALUES: CompanyFormValues = {
  companyName: "",
  companyNameKana: "",
  postalCode: "",
  address: "",
  phoneNumber: "",
  website: "",
  contactPersonName: "",
  contactEmailOrForm: "",
  firstSponsorshipYear: "",
  memo: "",
}

/**
 * Create/edit form for CompanyMaster (spec/model.md#CompanyMaster).
 * Shared by /companies/new and /companies/[id] so the two screens never drift apart.
 */
export function CompanyForm({
  mode,
  initialValue,
}: {
  mode: "create" | "edit"
  initialValue?: CompanyMaster
}) {
  const router = useRouter()
  const { currentUser } = useCurrentUser()
  const canSubmit = canAccess(currentUser?.roles, ALLOWED_ROLES)
  const [values, setValues] = useState<CompanyFormValues>(
    initialValue ?? EMPTY_VALUES
  )
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function set<K extends keyof CompanyFormValues>(key: K, value: string) {
    setValues((prev) => ({ ...prev, [key]: value }))
  }

  async function handleSubmit(event: React.FormEvent) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      if (mode === "create") {
        await createCompany(values)
      } else if (initialValue) {
        const diff: Partial<CompanyFormValues> = {}
        for (const key of Object.keys(values) as (keyof CompanyFormValues)[]) {
          if (values[key] !== initialValue[key]) {
            diff[key] = values[key]
          }
        }
        await updateCompany(initialValue.id, diff)
      }
      router.push("/company-masters")
      router.refresh()
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "保存に失敗しました" }))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="max-w-2xl">
      <FieldGroup>
        <FieldSet>
          <FieldLegend>基本情報</FieldLegend>
          <Field>
            <FieldLabel htmlFor="companyName">会社名</FieldLabel>
            <Input
              id="companyName"
              required
              value={values.companyName}
              onChange={(e) => set("companyName", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="companyNameKana">フリガナ</FieldLabel>
            <Input
              id="companyNameKana"
              value={values.companyNameKana}
              onChange={(e) => set("companyNameKana", e.target.value)}
            />
          </Field>
        </FieldSet>

        <FieldSeparator />

        <FieldSet>
          <FieldLegend>連絡先</FieldLegend>
          <Field>
            <FieldLabel htmlFor="contactPersonName">
              企業担当者名(様・役職なし)
            </FieldLabel>
            <Input
              id="contactPersonName"
              value={values.contactPersonName}
              onChange={(e) => set("contactPersonName", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="contactEmailOrForm">
              メールアドレス / 問い合わせフォームURL
            </FieldLabel>
            <Input
              id="contactEmailOrForm"
              value={values.contactEmailOrForm}
              onChange={(e) => set("contactEmailOrForm", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="phoneNumber">電話番号</FieldLabel>
            <Input
              id="phoneNumber"
              value={values.phoneNumber}
              onChange={(e) => set("phoneNumber", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="postalCode">郵便番号</FieldLabel>
            <Input
              id="postalCode"
              value={values.postalCode}
              onChange={(e) => set("postalCode", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="address">住所</FieldLabel>
            <Input
              id="address"
              value={values.address}
              onChange={(e) => set("address", e.target.value)}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="website">Webサイト</FieldLabel>
            <Input
              id="website"
              value={values.website}
              onChange={(e) => set("website", e.target.value)}
            />
          </Field>
        </FieldSet>

        <FieldSeparator />

        <FieldSet>
          <FieldLegend>協賛履歴</FieldLegend>
          <Field>
            <FieldLabel htmlFor="firstSponsorshipYear">
              協賛開始年度
            </FieldLabel>
            <Input
              id="firstSponsorshipYear"
              value={values.firstSponsorshipYear}
              onChange={(e) => set("firstSponsorshipYear", e.target.value)}
            />
          </Field>
        </FieldSet>

        <FieldSeparator />

        <FieldSet>
          <FieldLegend>メモ</FieldLegend>
          <Field>
            <FieldLabel htmlFor="memo">備考</FieldLabel>
            <Textarea
              id="memo"
              rows={4}
              value={values.memo}
              onChange={(e) => set("memo", e.target.value)}
            />
          </Field>
        </FieldSet>

        <ErrorBanner message={error} />
        {!canSubmit && (
          <p className="text-sm text-muted-foreground">
            企業マスタの登録・編集を行う権限がありません。
          </p>
        )}

        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="outline"
            render={<Link href="/company-masters" />}
          >
            キャンセル
          </Button>
          <Button type="submit" disabled={submitting || !canSubmit}>
            {submitting
              ? "保存中…"
              : mode === "create"
                ? "登録"
                : "保存"}
          </Button>
        </div>
      </FieldGroup>
    </form>
  )
}
