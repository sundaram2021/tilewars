import { expect, test } from "@playwright/test"
import { deadline } from "../src/connection"
import { secondsLeft } from "../src/use-timers"

test("a delayed snapshot cannot turn a three-second lock into four", () => {
  for (const drift of [-60000, 0, 60000]) {
    const snapshot = 1000000 + drift
    const offset = snapshot - 150
    const end = deadline(snapshot + 4000, offset, 1020)
    expect(end).toBe(4020)
    expect([3130, 3000, 2001, 2000, 1000, 1, 0, -100].map(secondsLeft)).toEqual([3, 3, 3, 2, 1, 1, 0, 0])
    expect(deadline(snapshot + 550, offset, 150)).toBe(700)
  }
})

test("an early close and a silent socket recover without waiting for the old close event", async ({
  page,
}) => {
  await page.clock.install()
  await page.route("**/session", (route) => route.fulfill({ status: 204 }))
  let attempts = 0
  const player = { id: 7, revision: 1, name: "Mango" }
  await page.routeWebSocket("**/ws", (socket) => {
    attempts++
    if (attempts === 1) {
      void socket.close()
      return
    }
    if (attempts === 2) return
    socket.send(JSON.stringify({ type: "snapshot", player, tiles: [], now: 5000 }))
  })
  await page.goto("/")
  await expect.poll(() => attempts).toBe(2)
  await page.clock.fastForward(13000)
  await expect.poll(() => attempts).toBe(3)
  await expect(page.locator(".identity strong")).toHaveText("Mango")
  await page.clock.fastForward(30000)
  expect(attempts).toBe(3)
})

test("rapid hover, recapture and reconnect keep one correct countdown", async ({ page }) => {
  await page.route("**/session", (route) => route.fulfill({ status: 204 }))
  let send: (event: object) => void = () => {
    throw Error("not connected")
  }
  let connections = 0
  const player = { id: 1, name: "A", revision: 1 }
  const owner = { id: 2, name: "B", revision: 1 }
  await page.routeWebSocket("**/ws", (ws) => {
    connections++
    send = (event) => ws.send(JSON.stringify(event))
    const tiles = connections === 1 ? [] : [{ id: 12, owner, version: 3, unlock: 51500 }]
    send({ type: "snapshot", player, tiles, now: 50000 })
  })
  await page.goto("/")
  await expect(page.locator(".online")).toBeVisible()
  const cell = page.locator('[data-id="12"]')
  const caption = page.locator(".caption span:last-child")
  await page.evaluate(() => {
    const e = document.querySelector(".caption span:last-child")!
    new MutationObserver(() => {
      if (/^[4-9]\d*s left|^\d\d+s left/.test(e.textContent ?? "")) e.setAttribute("data-bug", "yes")
    }).observe(e, { childList: true, characterData: true, subtree: true })
  })
  await cell.hover()
  send({ type: "claimed", tile: { id: 12, version: 1, owner, unlock: 54000 } })
  await expect(caption).toHaveText("3s left")
  await page.locator('[data-id="13"]').hover()
  await page.waitForTimeout(1150)
  await cell.hover()
  await expect(caption).toHaveText("2s left")
  send({ type: "claimed", tile: { id: 12, version: 2, owner: player, unlock: 56000 } })
  await expect(caption).toHaveText("3s left")
  await expect(cell).toHaveClass(/locked/)
  send({ type: "resync" })
  await expect.poll(() => connections).toBe(2)
  await expect(cell).toHaveAccessibleName(/B, protected/)
  await expect(cell).toHaveAccessibleName("Tile 13, B")
  await expect(caption).toHaveText("3s protection")
  await expect(caption).not.toHaveAttribute("data-bug", "yes")
})

test("a stalled session and a stalled upgrade each get a fresh attempt", async ({ page }) => {
  await page.clock.install()
  let sessions = 0
  await page.route("**/session", (route) => {
    sessions++
    if (sessions > 1) return route.continue()
  })
  await page.addInitScript(() => {
    const original = window.WebSocket
    window.WebSocket = new Proxy(original, {
      construct() {
        window.WebSocket = original
        document.body.dataset.upgrading = "yes"
        return Object.assign(new EventTarget(), { close() {} })
      },
    })
  })
  await page.goto("/")
  await expect.poll(() => sessions).toBe(1)
  await page.clock.fastForward(13000)
  await expect(page.locator("body")).toHaveAttribute("data-upgrading", "yes")
  expect(sessions).toBe(2)
  await page.clock.fastForward(13000)
  await expect(page.locator(".online")).toBeVisible()
  await page.clock.fastForward(30000)
  expect(sessions).toBe(3)
})
