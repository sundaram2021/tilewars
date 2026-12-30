import { test, expect, type Page } from "@playwright/test"

async function open(page: Page) {
  await page.goto("/")
  await expect(page.locator(".online")).toBeVisible()
  await expect(page.locator(".cell")).toHaveCount(1024)
}

test("two guests capture, steal and recover missed updates", async ({ page, browser }) => {
  const errors: Error[] = []
  page.on("pageerror", (e) => errors.push(e))
  const rival = await browser.newPage()
  await open(page)
  await page.getByRole("button", { name: "Edit name" }).click()
  await page.getByLabel("Display name").fill("Luna")
  await page.getByText("Save name").click()
  await expect(page.locator(".identity strong")).toHaveText("Luna")
  await open(rival)
  await expect(page.locator(".status")).toHaveText("2 online")
  const tile = '[data-id="330"]'
  await page.locator(tile).click()
  await expect(rival.locator(tile)).toHaveAccessibleName(/Luna, protected/)
  await rival.locator(tile).click()
  await expect(rival.getByText("Still protected")).toBeVisible()
  await expect(rival.locator(tile)).toHaveAccessibleName("Tile 331, Luna")
  await rival.locator(tile).click()
  await expect(page.locator(".stats b").first()).toHaveText("0")
  await expect(rival.locator(".stats b").first()).toHaveText("1")
  await page.reload()
  await expect(page.locator(".identity strong")).toHaveText("Luna")
  await page.context().setOffline(true)
  await page.evaluate(() => window.dispatchEvent(new Event("offline")))
  await expect(page.getByText("Reconnecting…")).toBeVisible()
  await rival.locator('[data-id="500"]').click()
  await page.context().setOffline(false)
  await expect(page.locator("li b").first()).toHaveText("2", { timeout: 12000 })
  await rival.close()
  await expect(page.locator(".status")).toHaveText("1 online")
  expect(errors).toEqual([])
})

test("keyboard, focus mode and help", async ({ page }) => {
  await open(page)
  await page.locator('[data-id="0"]').focus()
  await page.keyboard.press("ArrowRight")
  await page.keyboard.press("Enter")
  await expect(page.locator('[data-id="1"]')).toHaveClass(/mine/)
  await page.getByText("Highlight my tiles").click()
  await expect(page.locator(".grid")).toHaveClass(/highlight/)
  await page.getByRole("button", { name: "How to play" }).click()
  await page.getByText("Got it").click()
  await expect(page.locator("dialog[open]")).toHaveCount(0)
})

test("mobile tap, zoom and drag", async ({ browser }) => {
  const page = await browser.newPage({
    viewport: { width: 375, height: 812 },
    isMobile: true,
    hasTouch: true,
  })
  await open(page)
  expect(await page.evaluate(() => document.body.scrollWidth)).toBeLessThanOrEqual(375)
  await page.getByLabel("Zoom in").tap()
  await expect(page.locator("output")).toHaveText("150%")
  await page.locator('[data-id="490"]').tap()
  await expect(page.locator(".mine")).toHaveCount(1)
  const box = await page.locator(".frame").boundingBox()
  if (!box) throw Error("No board")
  await page.mouse.move(box.x + 130, box.y + 110)
  await page.mouse.down()
  await page.mouse.move(box.x + 175, box.y + 125, { steps: 5 })
  await page.mouse.up()
  await page.getByLabel("Fit board").tap()
  await expect(page.locator("output")).toHaveText("100%")
  await expect(page.locator(".mine")).toHaveCount(1)
  await page.close()
})
