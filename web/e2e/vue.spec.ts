import { test, expect } from '@playwright/test'

test('visits the single-page uploader', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('h1')).toHaveText('Unggah File Langsung')
})
