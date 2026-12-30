import { useState, useRef, type FormEvent } from "react"
import type { Game } from "./use-game"

export function usePanel(game: Game) {
  const edit = useRef<HTMLDialogElement>(null)
  const rules = useRef<HTMLDialogElement>(null)
  const [highlight, toggle] = useState(false)
  async function share() {
    try {
      await navigator.clipboard.writeText(location.origin)
      game.notify("Game link copied")
    } catch {
      window.prompt("Copy this link to invite friends", location.origin)
    }
  }
  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const name = new FormData(event.currentTarget).get("name")
    if (typeof name === "string" && name.trim()) {
      game.rename(name.trim())
      edit.current?.close()
    }
  }
  return { edit, rules, highlight, share, save, toggle: () => toggle(!highlight) }
}
export type Panel = ReturnType<typeof usePanel>
