import { test, expect } from "@playwright/test"
import { color, reduce, initial, rankings } from "../src/utils/model"

test("an older event cannot steal a newer tile or undo a rename", () => {
  const owner = { id: 2, name: "Fern", revision: 1 }
  const tile = { owner, id: 5, version: 3, unlock: 0 }
  const renamed = reduce(initial, { type: "renamed", player: { ...owner, revision: 2, name: "Owl" } })
  const current = reduce(renamed, { type: "claimed", tile })
  expect(current.players[2]?.name).toBe("Owl")
  const result = reduce(current, {
    type: "claimed",
    tile: { ...tile, version: 2, owner: { ...owner, id: 3 } },
  })
  expect(rankings(result.tiles)).toEqual([[2, 1]])
  expect(result).toBe(current)
})

test("a stale rejection clears only its own request", () => {
  const state = reduce(initial, { type: "pending", id: 3, request: 10 })
  const next = reduce(state, { type: "rejected", reason: "busy", request: 9 })
  expect(next.pending[3]).toBe(10)
})

test("the first 100 guests render distinct colors in sRGB", async ({ page }) => {
  const palette = Array.from({ length: 100 }, (_, index) => color(index + 1))
  const count = await page.evaluate((colors) => {
    const canvas = document.createElement("canvas")
    canvas.width = colors.length
    canvas.height = 1
    const context = canvas.getContext("2d")!
    colors.forEach((fill, x) => {
      context.fillStyle = fill
      context.fillRect(x, 0, 1, 1)
    })
    const pixels = context.getImageData(0, 0, colors.length, 1)
    return new Set(new Uint32Array(pixels.data.buffer)).size
  }, palette)
  expect(count).toBe(100)
})
