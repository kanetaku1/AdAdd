import { apiFetch, isApiEnabled } from "@/lib/api/client"
import type { AdDataChecklist } from "@/types/ad-data-checklist"

export async function listAdDataChecklists(
  yearId: string
): Promise<AdDataChecklist[]> {
  if (isApiEnabled()) {
    return apiFetch<AdDataChecklist[]>(
      `/years/${yearId}/ad-data-checklists`
    )
  }
  return []
}

export async function createAdDataChecklist(
  yearId: string,
  input: Omit<AdDataChecklist, "id" | "yearId">
): Promise<AdDataChecklist> {
  if (isApiEnabled()) {
    return apiFetch<AdDataChecklist>(
      `/years/${yearId}/ad-data-checklists`,
      { method: "POST", body: JSON.stringify(input) }
    )
  }
  return { id: crypto.randomUUID(), yearId, ...input }
}

export async function updateAdDataChecklist(
  id: string,
  fields: Pick<AdDataChecklist, "code" | "label" | "description" | "isActive">
): Promise<AdDataChecklist> {
  if (isApiEnabled()) {
    return apiFetch<AdDataChecklist>(`/ad-data-checklists/${id}`, {
      method: "PATCH",
      body: JSON.stringify(fields),
    })
  }
  return { id, yearId: "", ...fields }
}

export async function deleteAdDataChecklist(id: string): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/ad-data-checklists/${id}`, { method: "DELETE" })
  }
}
