import type {
  Company,
  CompanyContact,
} from "@/types/company"

export function companyContact(
  company: Company
): CompanyContact {
  return {
    postalCode: company.postalCode,
    address: company.address,
    phoneNumber: company.phoneNumber,
    website: company.website,
    contactPersonName: company.contactPersonName,
    contactEmailOrForm: company.contactEmailOrForm,
    memo: company.memo,
  }
}

/** Turns a stored website value into an href, or null when empty. */
export function websiteHref(website: string): string | null {
  const trimmed = website.trim()
  if (!trimmed) return null
  if (/^https?:\/\//i.test(trimmed)) return trimmed
  return `https://${trimmed}`
}
