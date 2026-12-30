import { expect, test } from "@playwright/test"
import type { Message, Tile } from "../src/utils/model"

function tile(id: number, owner = id + 1): Tile {
  return { id, version: 1, unlock: 0, owner: { id: owner, name: `Player ${owner}`, revision: 1 } }
}

for (const width of [1366, 375]) {
  test(`rankings scroll inside five rows at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 720 })
    await page.route("**/session", (route) => route.fulfill({ status: 204 }))
    let send: (event: Message) => void = () => {
      throw Error("not connected")
    }
    const player = tile(5).owner
    await page.routeWebSocket("**/ws", (ws) => {
      send = (event) => ws.send(JSON.stringify(event))
      const tiles = Array.from({ length: 5 }, (_, id) => tile(id))
      send({ type: "snapshot", player, tiles, now: 5000 })
    })
    await page.goto("/")
    const list = page.getByRole("list", { name: "Player rankings" })
    const rows = list.getByRole("listitem")
    const panel = page.locator(".leaders")
    await expect(rows).toHaveCount(5)
    await page.evaluate(() => document.fonts.ready)
    if (width > 860) await expect(panel).toBeInViewport({ ratio: 1 })
    await panel.scrollIntoViewIfNeeded()
    const height = await panel.evaluate((el) => el.clientHeight)
    const overflow = () => list.evaluate((el) => el.scrollHeight - el.clientHeight)
    expect(await overflow()).toBe(0)
    expect(await list.evaluate((el) => el.clientHeight)).toBe(
      5 * (await rows.first().evaluate((el) => el.clientHeight)),
    )

    send({ type: "claimed", tile: tile(5) })
    await expect(rows).toHaveCount(6)
    await expect(panel.locator("p")).toHaveText("Your rank · #6")
    expect(await overflow()).toBeGreaterThan(0)
    expect(await panel.evaluate((el) => el.clientHeight)).toBe(height)
    await expect(rows.last()).not.toBeInViewport()
    await panel.locator("summary").focus()
    await page.keyboard.press("Tab")
    await expect(list).toBeFocused()
    await page.keyboard.press("End")
    await expect(rows.last()).toBeInViewport({ ratio: 1 })
    await expect(rows.last().locator("small")).toHaveText("You")

    for (let id = 6; id < 100; id++) send({ type: "claimed", tile: tile(id) })
    await expect(rows).toHaveCount(100)
    expect(await panel.evaluate((el) => el.clientHeight)).toBe(height)
    await page.keyboard.press("End")
    await expect(rows.last()).toBeInViewport({ ratio: 1 })
    await expect(rows.last().locator("span")).toHaveText("Player 100")
    await expect(panel.getByRole("button", { name: "Invite friends" })).toBeInViewport()
    send({ type: "claimed", tile: tile(100, player.id) })
    await expect(panel.locator("p")).toHaveText("Your rank · #1")
    await expect(rows.first().locator("b")).toHaveText("2")
    await expect(rows.last()).toBeInViewport({ ratio: 1 })
    await page.keyboard.press("Home")
    await expect(rows.first()).toBeInViewport({ ratio: 1 })
    await expect(rows.first().locator("small")).toHaveText("You")
  })
}
