"use client"

import { useState } from "react"
import { Plus, Trash2, Upload } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  IconActionButton,
  IconActionDialogTrigger,
} from "@/components/icon-action-button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  SponsorshipContentItemFields,
  type SponsorshipContentItemValue,
} from "@/components/sponsorship-content-item-fields"
import { EditableProductionTypeCell } from "@/components/editable-production-type-cell"
import { EditableQuantityCell } from "@/components/editable-quantity-cell"
import { useCurrentUser } from "@/components/current-user-provider"
import { ErrorBanner } from "@/components/query-state"
import {
  addSponsorshipContentToConfirmedSponsorship,
  deleteSponsorshipContent,
  deleteSponsorshipContentDriveFile,
  updateSponsorshipContent,
} from "@/lib/data/sponsorship"
import { getErrorMessage } from "@/lib/errors"
import { canAccess } from "@/lib/auth/roles"
import { SPONSORSHIP_CONTENT_PRODUCTION_SOURCE_LABEL } from "@/lib/sponsorship-content-labels"
import { DriveUploadDialog } from "@/components/drive-upload-dialog"
import { SponsorshipContentFilesSummary } from "@/components/sponsorship-content-files-summary"
import type {
  SponsorshipContent,
  SponsorshipContentProductionSource,
} from "@/types/sponsorship-content"
import type { SponsorshipMenu } from "@/types/sponsorship-menu"

const ALLOWED_ROLES = ["SPONSORSHIP_MEMBER", "ADMINISTRATOR"]
/** Deletion is Administrator-only system-wide (spec/api.md#Authorization Matrix). */
const DELETE_ROLES = ["ADMINISTRATOR"]

const currencyFormatter = new Intl.NumberFormat("ja-JP", {
  style: "currency",
  currency: "JPY",
})

function emptyItem(menus: SponsorshipMenu[]): SponsorshipContentItemValue {
  const firstMenu = menus[0]
  return {
    sponsorshipMenuId: firstMenu?.id ?? "",
    quantity: 1,
    unitPrice: firstMenu?.defaultPrice ?? 0,
    isGoodsSponsorship: false,
    productionSource: firstMenu?.requiresSubmission ? "COMPANY" : null,
  }
}

/**
 * Contract Menu table + total amount + "メニューを追加"
 * (spec/usecase.md UC-07 / spec/frontend.md#Company Detail).
 * Lines are editable in place (quantity, production type). Deleting a line is
 * Administrator-only and hidden for every other Role, matching the backend's
 * `RequireRoles("ADMINISTRATOR")` on `DELETE /sponsorship-contents/{id}`.
 * `isGoodsSponsorship` is chosen only when adding a menu
 * (`SponsorshipContentItemFields`) and shown as a badge when true.
 * The total is the server's `totalAmount`, passed in by the parent; this
 * component never calculates it (spec/frontend.md#Company Detail).
 */
export function SponsorshipContentSection({
  contractId,
  initialSponsorshipContents,
  totalAmount,
  menus,
  onChanged,
  contractedQuantityByMenu,
  readOnly = false,
}: {
  contractId: string
  initialSponsorshipContents: SponsorshipContent[]
  /** The contract's server-calculated total. */
  totalAmount: number
  menus: SponsorshipMenu[]
  /**
   * Called after a line is added, edited, or deleted. The parent reads the
   * contract and Payment again: the server may have changed the total, the
   * Payment amount, or removed the Payment.
   */
  onChanged?: (sponsorshipContents: SponsorshipContent[]) => void
  /** The Year's contracted quantity per Sponsorship Menu, for the capacity warning. */
  contractedQuantityByMenu?: Record<string, number>
  readOnly?: boolean
}) {
  const { currentUser } = useCurrentUser()
  const canManage = !readOnly && canAccess(currentUser?.roles, ALLOWED_ROLES)
  const canDelete = !readOnly && canAccess(currentUser?.roles, DELETE_ROLES)
  const [sponsorshipContents, setSponsorshipContents] = useState(initialSponsorshipContents)
  const [open, setOpen] = useState(false)
  const [newItem, setNewItem] = useState<SponsorshipContentItemValue>(
    emptyItem(menus)
  )
  const [busy, setBusy] = useState(false)
  const [savingId, setSavingId] = useState<string | null>(null)
  const [uploadingMenuId, setUploadingMenuId] = useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<SponsorshipContent | null>(null)
  const [deletingFileId, setDeletingFileId] = useState<string | null>(null)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function applyMenus(nextSponsorshipContents: SponsorshipContent[]) {
    setSponsorshipContents(nextSponsorshipContents)
    onChanged?.(nextSponsorshipContents)
  }

  async function handlePatch(
    id: string,
    patch: {
      quantity?: number
      productionSource?: SponsorshipContentProductionSource | null
    }
  ) {
    setSavingId(id)
    setError(null)
    try {
      const updated = await updateSponsorshipContent(id, patch)
      applyMenus(
        sponsorshipContents.map((cm) => (cm.id === updated.id ? updated : cm))
      )
    } catch (e) {
      setError(
        getErrorMessage(e, {
          fallback: "メニューの更新に失敗しました",
          overrides: {
            CONFLICT:
              "入金確定済みのため、金額が変わる変更はできません。",
          },
        })
      )
    } finally {
      setSavingId(null)
    }
  }

  async function handleDelete(target: SponsorshipContent) {
    setDeleting(true)
    setError(null)
    try {
      await deleteSponsorshipContent(target.id)
      applyMenus(sponsorshipContents.filter((cm) => cm.id !== target.id))
      setDeleteTarget(null)
    } catch (e) {
      setError(
        getErrorMessage(e, {
          fallback: "メニューの削除に失敗しました",
          overrides: {
            CONFLICT: "入金確定済みのため、金額が変わる削除はできません。",
            FORBIDDEN: "削除は管理者のみが実行できます。",
          },
        })
      )
    } finally {
      setDeleting(false)
    }
  }

  async function handleDeleteFile(contractMenuId: string, fileId: string) {
    if (!window.confirm("この資料参照を削除しますか？")) return
    setDeletingFileId(fileId)
    setError(null)
    try {
      const updated = await deleteSponsorshipContentDriveFile(contractMenuId, fileId)
      applyMenus(
        sponsorshipContents.map((menu) =>
          menu.id === contractMenuId ? updated : menu
        )
      )
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "資料の削除に失敗しました" }))
    } finally {
      setDeletingFileId(null)
    }
  }

  async function handleAdd() {
    if (!newItem.sponsorshipMenuId) return
    setBusy(true)
    setError(null)
    try {
      const created = await addSponsorshipContentToConfirmedSponsorship(contractId, newItem)
      applyMenus([...sponsorshipContents, created])
      setNewItem(emptyItem(menus))
      setOpen(false)
    } catch (e) {
      setError(getErrorMessage(e, { fallback: "メニューの追加に失敗しました" }))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <div className="flex items-center justify-between">
        <h2 className="font-medium">協賛メニュー</h2>
        {canManage && (
          <Dialog open={open} onOpenChange={setOpen}>
            <IconActionDialogTrigger label="メニューを追加">
              <Plus />
            </IconActionDialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>メニューを追加</DialogTitle>
              </DialogHeader>
              <SponsorshipContentItemFields
                value={newItem}
                menus={menus}
                contractedQuantity={
                  contractedQuantityByMenu
                    ? (contractedQuantityByMenu[newItem.sponsorshipMenuId] ?? 0)
                    : undefined
                }
                onChange={(patch) =>
                  setNewItem((prev) => ({ ...prev, ...patch }))
                }
              />
              <ErrorBanner message={error} />
              <DialogFooter>
                <Button
                  onClick={() => void handleAdd()}
                  disabled={!newItem.sponsorshipMenuId || busy}
                >
                  追加
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        )}
      </div>

      {!open && !deleteTarget && <ErrorBanner message={error} />}

      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>メニュー</TableHead>
              <TableHead>数量</TableHead>
              <TableHead>単価</TableHead>
              <TableHead>小計</TableHead>
              <TableHead>制作者</TableHead>
              <TableHead>資料(GoogleDrive)</TableHead>
              {canDelete && <TableHead className="w-12" />}
            </TableRow>
          </TableHeader>
          <TableBody>
            {sponsorshipContents.map((cm) => {
              const menu = menus.find((m) => m.id === cm.sponsorshipMenuId)
              const rowBusy = savingId === cm.id
              return (
                <TableRow key={cm.id}>
                  <TableCell className="font-medium">
                    <div className="flex items-center gap-2">
                      {menu?.name ?? "(不明なメニュー)"}
                      {cm.isGoodsSponsorship && (
                        <Badge variant="secondary">物品協賛</Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell>
                    {readOnly ? (
                      cm.quantity
                    ) : (
                      <EditableQuantityCell
                        value={cm.quantity}
                        disabled={!canManage || rowBusy}
                        onChange={(quantity) =>
                          void handlePatch(cm.id, { quantity })
                        }
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    {currencyFormatter.format(cm.unitPrice)}
                  </TableCell>
                  <TableCell>
                    {currencyFormatter.format(cm.quantity * cm.unitPrice)}
                  </TableCell>
                  <TableCell>
                    {readOnly ? (
                      cm.productionSource
                        ? SPONSORSHIP_CONTENT_PRODUCTION_SOURCE_LABEL[cm.productionSource]
                        : "-"
                    ) : (
                      <EditableProductionTypeCell
                        value={cm.productionSource}
                        requiresSubmission={menu?.requiresSubmission ?? false}
                        disabled={!canManage || rowBusy}
                        onChange={(productionSource) =>
                          void handlePatch(cm.id, { productionSource })
                        }
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      <SponsorshipContentFilesSummary
                        menu={cm}
                        deletingFileId={deletingFileId}
                        onDelete={!readOnly && cm.allowDelete ? (fileId) => void handleDeleteFile(cm.id, fileId) : undefined}
                        onReviewComplete={(result) => {
                          applyMenus(
                            sponsorshipContents.map((menu) =>
                              menu.id === cm.id
                                ? {
                                    ...menu,
                                    status: result.status,
                                    reviewIndicator: "REVIEWED",
                                    currentSubmission: menu.currentSubmission
                                      ? {
                                          ...menu.currentSubmission,
                                          reviewStatus:
                                            result.status === "WAITING"
                                              ? "CHANGES_REQUESTED"
                                              : "APPROVED",
                                        }
                                      : null,
                                  }
                                : menu
                            )
                          )
                        }}
                      />
                      {!readOnly && cm.allowUpload && (
                        <IconActionButton
                          label={cm.fileCount > 0 ? "資料を追加" : "アップロード"}
                          variant="outline"
                          onClick={() => setUploadingMenuId(cm.id)}
                        >
                          <Upload />
                        </IconActionButton>
                      )}
                    </div>
                  </TableCell>
                  {canDelete && (
                    <TableCell>
                      <IconActionButton
                        label={`${menu?.name ?? "メニュー"}を削除`}
                        disabled={rowBusy}
                        onClick={() => {
                          setError(null)
                          setDeleteTarget(cm)
                        }}
                      >
                        <Trash2 className="text-destructive" />
                      </IconActionButton>
                    </TableCell>
                  )}
                </TableRow>
              )
            })}
          </TableBody>
        </Table>

        {deleteTarget && (
          <Dialog
            open
            onOpenChange={(next) => {
              if (!next && !deleting) setDeleteTarget(null)
            }}
          >
            <DialogContent>
              <DialogHeader>
                <DialogTitle>メニューを削除しますか？</DialogTitle>
                <DialogDescription>
                  {menus.find((m) => m.id === deleteTarget.sponsorshipMenuId)
                    ?.name ?? "(不明なメニュー)"}{" "}
                  を削除します。この操作は取り消せず、合計金額が再計算されます。
                </DialogDescription>
              </DialogHeader>
              <ErrorBanner message={error} />
              <DialogFooter>
                <Button
                  variant="outline"
                  onClick={() => setDeleteTarget(null)}
                  disabled={deleting}
                >
                  キャンセル
                </Button>
                <Button
                  variant="destructive"
                  onClick={() => void handleDelete(deleteTarget)}
                  disabled={deleting}
                >
                  {deleting ? "削除中..." : "削除"}
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        )}

        {uploadingMenuId && (
          <DriveUploadDialog
            menuId={uploadingMenuId}
            open={!!uploadingMenuId}
            onOpenChange={(open) => !open && setUploadingMenuId(null)}
            onSuccess={(updated) => {
              setUploadingMenuId(null)
              applyMenus(
                sponsorshipContents.map((cm) =>
                  cm.id === updated.id ? updated : cm
                )
              )
            }}
          />
        )}
      </div>

      <div className="flex justify-end text-lg font-semibold">
        合計金額: {currencyFormatter.format(totalAmount)}
      </div>
    </>
  )
}
