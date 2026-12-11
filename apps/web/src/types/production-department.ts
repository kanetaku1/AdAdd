/**
 * ProductionDepartment (spec/model.md#ProductionDepartment) — year-scoped
 * choice list for committee departments that produce ad data.
 */
export type ProductionDepartment = {
  id: string
  yearId: string
  name: string
  isActive: boolean
}
