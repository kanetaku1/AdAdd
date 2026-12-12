"use client"

import { useState } from "react"
import { ChevronsUpDown } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  SPONSORSHIP_CONTENT_PRODUCTION_DEPARTMENT_LABEL,
  SPONSORSHIP_CONTENT_PRODUCTION_SOURCE_LABEL,
} from "@/lib/sponsorship-content-labels"
import { cn } from "@/lib/utils"
import type {
  SponsorshipContentProductionDepartment,
  SponsorshipContentProductionSource,
} from "@/types/sponsorship-content"

const UNASSIGNED = "UNASSIGNED"

export function EditableProductionDepartmentCell({
  productionSource,
  value,
  disabled,
  onChange,
}: {
  productionSource: SponsorshipContentProductionSource | null
  value: SponsorshipContentProductionDepartment | null
  disabled?: boolean
  onChange: (value: SponsorshipContentProductionDepartment | null) => void
}) {
  const [editing, setEditing] = useState(false)

  if (productionSource !== "INTERNAL") {
    return (
      <span className="text-muted-foreground">
        {productionSource
          ? SPONSORSHIP_CONTENT_PRODUCTION_SOURCE_LABEL[productionSource]
          : "-"}
      </span>
    )
  }

  if (editing) {
    return (
      <Select
        value={value ?? UNASSIGNED}
        defaultOpen
        onValueChange={(next) => {
          onChange(
            next === UNASSIGNED
              ? null
              : (next as SponsorshipContentProductionDepartment)
          )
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
          <SelectItem value={UNASSIGNED}>未割当</SelectItem>
          {Object.entries(SPONSORSHIP_CONTENT_PRODUCTION_DEPARTMENT_LABEL).map(
            ([department, label]) => (
              <SelectItem key={department} value={department}>
                {label}
              </SelectItem>
            )
          )}
        </SelectContent>
      </Select>
    )
  }

  const label = value
    ? `委員（${SPONSORSHIP_CONTENT_PRODUCTION_DEPARTMENT_LABEL[value]}）`
    : SPONSORSHIP_CONTENT_PRODUCTION_SOURCE_LABEL.INTERNAL

  return (
    <Badge
      variant="outline"
      title={disabled ? undefined : "クリックして制作部門を変更"}
      aria-label={`制作者 ${label}${disabled ? "" : "（変更）"}`}
      className={cn(
        "gap-1 font-normal",
        disabled ? "opacity-50" : "cursor-pointer hover:bg-muted"
      )}
      onClick={() => {
        if (!disabled) setEditing(true)
      }}
    >
      {label}
      {!disabled && (
        <ChevronsUpDown
          className="size-3 text-muted-foreground"
          aria-hidden
        />
      )}
    </Badge>
  )
}
