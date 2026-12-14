import { expect, test } from "@playwright/test"

import { actAs, seedUsers } from "./support"

test("過去年度は財務情報も含めて閲覧専用", async ({ page }) => {
  await actAs(page, seedUsers.finance)
  await page.goto("/years")

  await page.getByRole("link", { name: "第44回（2025）", exact: true }).click()
  await expect(page).toHaveURL(/\/companies\?yearId=/)
  await expect(page.getByRole("status")).toHaveText(
    "過去の年度（第44回）を表示しています。変更できません。"
  )

  const companyRow = page
    .getByRole("row")
    .filter({ has: page.getByRole("link", { name: "株式会社長岡テクノ", exact: true }) })
  await expect(companyRow).toHaveCount(1)
  await expect(companyRow.getByText("新規", { exact: true })).toBeVisible()
  await expect(companyRow.locator("button")).toHaveCount(0)

  const yearlyCompaniesTab = page.getByRole("link", {
    name: "協賛企業(年度別)",
    exact: true,
  })
  await expect(yearlyCompaniesTab).toHaveClass(/border-sky-600/)

  await page.getByRole("link", { name: "ダッシュボード", exact: true }).click()
  await expect(page).toHaveURL(/\?yearId=/)
  await expect(page.getByText("第44回 協賛活動サマリ")).toBeVisible()
  await expect(
    page.getByRole("status").filter({ hasText: "過去の年度（第44回）" })
  ).toBeVisible()

  await page.getByRole("link", { name: "企業一覧", exact: true }).click()
  await expect(page).toHaveURL("/company-masters")
  await expect(
    page.getByRole("status").filter({ hasText: "過去の年度（第44回）" })
  ).toHaveCount(0)
  await expect(
    page.getByRole("link", { name: "企業一覧", exact: true })
  ).not.toHaveClass(/border-sky-600/)
  await expect(page.getByText("運用中年度:")).toBeVisible()

  await page.getByRole("link", { name: "年度", exact: true }).click()
  await expect(page.getByText("表示対象", { exact: true })).toHaveCount(0)
  await page.getByRole("link", { name: "第44回（2025）", exact: true }).click()
  await expect(page).toHaveURL(/\/companies\?yearId=/)
  await expect(
    page.getByRole("status").filter({ hasText: "過去の年度（第44回）" })
  ).toBeVisible()

  await page.getByRole("link", { name: "財務", exact: true }).click()
  await expect(page).toHaveURL(/\/finance\?yearId=/)
  await expect(
    page.getByRole("status").filter({ hasText: "過去の年度（第44回）" })
  ).toBeVisible()

  for (const column of ["実入金額", "差額", "備考"]) {
    await expect(page.getByRole("columnheader", { name: column })).toHaveCount(0)
  }
  const confirmedPayment = page.getByText("入金確認済み", { exact: true }).first()
  await expect(confirmedPayment).toBeVisible()
  await expect(page.getByRole("button", { name: "金額・備考" })).toHaveCount(0)
  await confirmedPayment.click()
  await expect(page.getByRole("option", { name: "入金待ち" })).toHaveCount(0)
})
