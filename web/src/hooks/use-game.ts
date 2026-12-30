import { useEffect, useMemo, useReducer, useRef } from "react"
import { connectBoard } from "../utils/connection"
import { initial, reduce, rankings, type Command } from "../utils/model"

export function useGame() {
  const [state, dispatch] = useReducer(reduce, initial)
  const socket = useRef<WebSocket | null>(null)
  const sequence = useRef(0)
  const scores = useMemo(() => rankings(state.tiles), [state.tiles])

  useEffect(() => connectBoard(socket, dispatch), [])

  const notify = (text: string) => dispatch({ type: "notice", text })
  useEffect(() => {
    if (!state.notice) return
    const timer = window.setTimeout(() => dispatch({ type: "notice", text: "" }), 2600)
    return () => clearTimeout(timer)
  }, [state.notice])

  function send(command: Command) {
    if (!state.live || socket.current?.readyState !== WebSocket.OPEN) return
    const request = ++sequence.current
    socket.current.send(JSON.stringify({ ...command, request }))
    if (command.type === "claim") dispatch({ type: "pending", id: command.id, request })
  }
  function claim(id: number) {
    if (state.pending[id]) return
    const tile = state.tiles[id]
    if (tile?.owner.id === state.me) {
      notify("Already yours")
      return
    }
    if (tile && tile.unlock > performance.now()) {
      notify("Still protected")
      return
    }
    send({ type: "claim", id, version: tile?.version ?? 0 })
  }
  const player = state.players[state.me]
  const rank = scores.findIndex(([id]) => id === state.me) + 1
  const mine = scores[rank - 1]?.[1] ?? 0
  return {
    state,
    player,
    mine,
    rank,
    scores,
    claim,
    notify,
    rename: (name: string) => send({ type: "rename", name }),
  }
}

export type Game = ReturnType<typeof useGame>
