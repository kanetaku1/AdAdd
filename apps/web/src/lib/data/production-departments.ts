import { apiFetch, isApiEnabled } from "@/lib/api/client"
import type { ProductionDepartment } from "@/types/production-department"

export async function listProductionDepartments(
  yearId: string
): Promise<ProductionDepartment[]> {
  if (isApiEnabled()) {
    return apiFetch<ProductionDepartment[]>(
      `/years/${yearId}/production-departments`
    )
  }
  return []
}

export async function createProductionDepartment(
  yearId: string,
  input: Omit<ProductionDepartment, "id" | "yearId">
): Promise<ProductionDepartment> {
  if (isApiEnabled()) {
    return apiFetch<ProductionDepartment>(
      `/years/${yearId}/production-departments`,
      { method: "POST", body: JSON.stringify(input) }
    )
  }
  return { id: crypto.randomUUID(), yearId, ...input }
}

export async function updateProductionDepartment(
  id: string,
  fields: Pick<ProductionDepartment, "name" | "isActive">
): Promise<ProductionDepartment> {
  if (isApiEnabled()) {
    return apiFetch<ProductionDepartment>(`/production-departments/${id}`, {
      method: "PATCH",
      body: JSON.stringify(fields),
    })
  }
  return { id, yearId: "", ...fields }
}

export async function deleteProductionDepartment(id: string): Promise<void> {
  if (isApiEnabled()) {
    await apiFetch(`/production-departments/${id}`, { method: "DELETE" })
  }
}
