"use client"

import { useState } from "react"

import { Badge } from "@/components/ui/badge"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  SPONSORSHIP_CONTENT_STATUS_BADGE_VARIANT,
  SPONSORSHIP_CONTENT_STATUS_LABEL,
  getSponsorshipContentStatusLabel,
} from "@/lib/sponsorship-content-labels"
import type {
  SponsorshipContentProductionSource,
  SponsorshipContentStatus,
} from "@/types/sponsorship-content"

/**
 * Inline-editable SponsorshipContent.status badge (spec/frontend.md UI Principle 4;
 * Contract Menu Management > Contract Menu List). Same click-to-edit pattern
 * as EditablePaymentStatusBadge/EditableProgressBadge.
 */
export function EditableSponsorshipContentStatusBadge({
  value,
  onChange,
  disabled,
  productionSource,
  availableStatuses = (Object.keys(SPONSORSHIP_CONTENT_STATUS_LABEL) as SponsorshipContentStatus[])
    .filter((status) => status !== "SUBMITTED"),
}: {
  value: SponsorshipContentStatus
  onChange: (value: SponsorshipContentStatus) => void
  disabled?: boolean
  productionSource?: SponsorshipContentProductionSource | null
  availableStatuses?: SponsorshipContentStatus[]
}) {
  const [editing, setEditing] = useState(false)
  const submissionDerived = value === "SUBMITTED"
  const isEditable = !disabled && !submissionDerived

  if (editing) {
    return (
      <Select
        value={availableStatuses.includes(value) ? value : null}
        defaultOpen
        onValueChange={(next) => {
          if (availableStatuses.includes(next as SponsorshipContentStatus)) {
            onChange(next as SponsorshipContentStatus)
          }
          setEditing(false)
        }}
        onOpenChange={(open) => {
          if (!open) setEditing(false)
        }}
      >
        <SelectTrigger size="sm">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {availableStatuses.map((status) => (
            <SelectItem key={status} value={status}>
              {getSponsorshipContentStatusLabel(status, productionSource)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    )
  }

  return (
    <Badge
      variant={SPONSORSHIP_CONTENT_STATUS_BADGE_VARIANT[value]}
      className={isEditable ? "cursor-pointer" : undefined}
      onClick={() => {
        if (isEditable) setEditing(true)
      }}
    >
      {getSponsorshipContentStatusLabel(value, productionSource)}
    </Badge>
  )
}
