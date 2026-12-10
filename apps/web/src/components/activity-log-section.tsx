"use client"

import { useState } from "react"
import { ChevronDown, Pencil, Trash2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { Input } from "@/components/ui/input"
import {
  createManualNote,
  updateManualNote,
  deleteManualNote,
} from "@/lib/data/sponsorship"
import { cn } from "@/lib/utils"
import {
  activityEventLabel,
  CONTACT_METHOD_LABEL,
  formatActivityLogDateTime,
  normalizeActivityMessage,
  type ActivityLog,
  type ContactMethod,
} from "@/types/activity-log"

type Props = {
  logs: ActivityLog[]
  yearlyCompanyId: string
  currentUserId: string | null
  isPastYear: boolean
  onRefresh: () => void
}

const CONTACT_METHODS: ContactMethod[] = ["EMAIL", "PHONE", "VISIT", "OTHER"]

/**
 * 活動記録 block on Yearly Company Detail
 * (spec/frontend.md#Yearly Company Detail → 活動記録).
 * Collapsed by default — it is a supplementary view, not a primary one.
 */
export function ActivityLogSection({
  logs,
  yearlyCompanyId,
  currentUserId,
  isPastYear,
  onRefresh,
}: Props) {
  const [open, setOpen] = useState(false)

  return (
    <Collapsible
      open={open}
      onOpenChange={setOpen}
      render={<section className="flex flex-col gap-3" />}
    >
      <h2 className="font-medium">
        <CollapsibleTrigger className="flex w-full items-center gap-2 rounded-md text-left hover:text-foreground/80">
          <ChevronDown
            className={cn(
              "size-4 text-muted-foreground transition-transform",
              open && "rotate-180"
            )}
          />
          活動記録
          <span className="font-normal text-muted-foreground">
            ({logs.length})
          </span>
        </CollapsibleTrigger>
      </h2>

      <CollapsibleContent>
        <div className="flex flex-col gap-3">
          {!isPastYear && (
            <QuickRecordForm
              yearlyCompanyId={yearlyCompanyId}
              onCreated={onRefresh}
            />
          )}

          <div className="rounded-md border">
            {logs.length === 0 ? (
              <p className="px-3 py-4 text-sm text-muted-foreground">
                活動記録はまだありません。
              </p>
            ) : (
              <ul className="divide-y">
                {logs.map((log) => (
                  <ActivityLogItem
                    key={log.id}
                    log={log}
                    isAuthor={log.createdById === currentUserId}
                    isPastYear={isPastYear}
                    onUpdated={onRefresh}
                  />
                ))}
              </ul>
            )}
          </div>
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

function QuickRecordForm({
  yearlyCompanyId,
  onCreated,
}: {
  yearlyCompanyId: string
  onCreated: () => void
}) {
  const [contactMethod, setContactMethod] = useState<ContactMethod>("EMAIL")
  const [message, setMessage] = useState("")
  const [nextContactDate, setNextContactDate] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!message.trim()) return
    setSubmitting(true)
    setError(null)
    try {
      await createManualNote(yearlyCompanyId, {
        contactMethod,
        message: message.trim(),
        nextContactDate: nextContactDate || null,
      })
      setMessage("")
      setNextContactDate("")
      onCreated()
    } catch (err) {
      setError(err instanceof Error ? err.message : "記録に失敗しました")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-2 rounded-md border p-3">
      <div className="flex flex-wrap gap-1.5">
        {CONTACT_METHODS.map((method) => (
          <button
            key={method}
            type="button"
            className={cn(
              "rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors",
              contactMethod === method
                ? "border-primary bg-primary text-primary-foreground"
                : "border-border bg-background text-muted-foreground hover:bg-muted"
            )}
            onClick={() => setContactMethod(method)}
          >
            {CONTACT_METHOD_LABEL[method]}
          </button>
        ))}
      </div>

      <div className="flex gap-2">
        <Input
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          placeholder="やったことを1行で（例: 請求書をメールで送付した）"
          className="flex-1 text-sm"
          maxLength={500}
          disabled={submitting}
        />
        <Input
          type="date"
          value={nextContactDate}
          onChange={(e) => setNextContactDate(e.target.value)}
          className="w-36 text-sm"
          title="次回連絡予定日（任意）"
          disabled={submitting}
        />
        <Button
          type="submit"
          size="sm"
          disabled={submitting || !message.trim()}
        >
          記録する
        </Button>
      </div>

      {error && <p className="text-xs text-destructive">{error}</p>}
    </form>
  )
}

function ActivityLogItem({
  log,
  isAuthor,
  isPastYear,
  onUpdated,
}: {
  log: ActivityLog
  isAuthor: boolean
  isPastYear: boolean
  onUpdated: () => void
}) {
  const isManual = log.eventType === "MANUAL_NOTE"
  const [editing, setEditing] = useState(false)
  const [editMessage, setEditMessage] = useState(log.message)
  const [editMethod, setEditMethod] = useState<ContactMethod>(
    log.contactMethod ?? "OTHER"
  )
  const [editNextDate, setEditNextDate] = useState(log.nextContactDate ?? "")
  const [busy, setBusy] = useState(false)

  async function handleUpdate() {
    setBusy(true)
    try {
      await updateManualNote(log.id, {
        contactMethod: editMethod,
        message: editMessage.trim(),
        nextContactDate: editNextDate || null,
      })
      setEditing(false)
      onUpdated()
    } catch {
      // keep editing state on error
    } finally {
      setBusy(false)
    }
  }

  async function handleDelete() {
    if (!confirm("この記録を削除しますか？")) return
    setBusy(true)
    try {
      await deleteManualNote(log.id)
      onUpdated()
    } catch {
      // silent
    } finally {
      setBusy(false)
    }
  }

  if (editing) {
    return (
      <li className="flex flex-col gap-2 px-3 py-3 text-sm bg-muted/30">
        <div className="flex flex-wrap gap-1.5">
          {CONTACT_METHODS.map((method) => (
            <button
              key={method}
              type="button"
              className={cn(
                "rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors",
                editMethod === method
                  ? "border-primary bg-primary text-primary-foreground"
                  : "border-border bg-background text-muted-foreground hover:bg-muted"
              )}
              onClick={() => setEditMethod(method)}
            >
              {CONTACT_METHOD_LABEL[method]}
            </button>
          ))}
        </div>
        <div className="flex gap-2">
          <Input
            value={editMessage}
            onChange={(e) => setEditMessage(e.target.value)}
            className="flex-1 text-sm"
            maxLength={500}
            disabled={busy}
          />
          <Input
            type="date"
            value={editNextDate}
            onChange={(e) => setEditNextDate(e.target.value)}
            className="w-36 text-sm"
            disabled={busy}
          />
        </div>
        <div className="flex gap-2">
          <Button size="xs" disabled={busy || !editMessage.trim()} onClick={handleUpdate}>
            保存
          </Button>
          <Button size="xs" variant="ghost" onClick={() => setEditing(false)}>
            キャンセル
          </Button>
        </div>
      </li>
    )
  }

  return (
    <li
      className={cn(
        "flex flex-col gap-1 px-3 py-3 text-sm",
        isManual && "bg-muted/20"
      )}
    >
      <div className="flex flex-wrap items-center gap-2">
        {isManual && log.contactMethod ? (
          <Badge variant="default" className="text-xs">
            {CONTACT_METHOD_LABEL[log.contactMethod]}
          </Badge>
        ) : (
          <Badge variant="outline">
            {activityEventLabel(log.eventType)}
          </Badge>
        )}
        <span className="text-muted-foreground">
          {formatActivityLogDateTime(log.createdAt)}
        </span>
        {isManual ? (
          <span className="font-medium">
            {log.createdByName ?? "(不明なユーザー)"}
          </span>
        ) : (
          <span className="text-muted-foreground">
            {log.createdByName ?? "(不明なユーザー)"}
          </span>
        )}
        {isManual && log.updatedAt && (
          <span className="text-xs text-muted-foreground">（編集済み）</span>
        )}
        {isManual && isAuthor && !isPastYear && (
          <span className="ml-auto flex gap-1">
            <Button
              size="icon-xs"
              variant="ghost"
              onClick={() => setEditing(true)}
              disabled={busy}
              title="編集"
            >
              <Pencil />
            </Button>
            <Button
              size="icon-xs"
              variant="ghost"
              onClick={handleDelete}
              disabled={busy}
              title="削除"
            >
              <Trash2 />
            </Button>
          </span>
        )}
      </div>
      <p>{isManual ? log.message : normalizeActivityMessage(log.message)}</p>
      {isManual && log.nextContactDate && (
        <p className="text-xs text-muted-foreground">
          次回連絡予定: {log.nextContactDate}
        </p>
      )}
    </li>
  )
}
