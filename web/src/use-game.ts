import { useEffect, useMemo, useReducer, useRef } from "react"
import { initial, reduce, rankings, type Command, type Message } from "./model"

export function useGame() {
  const [state, dispatch] = useReducer(reduce, initial)
  const socket = useRef<WebSocket | null>(null)
  const sequence = useRef(0)
  const scores = useMemo(() => rankings(state.tiles), [state.tiles])

  useEffect(() => {
    let stopped = false
    let retry = 0
    let timer: number
    let watchdog: number
    const controller = new AbortController()
    function reconnect() {
      if (stopped) return
      window.clearTimeout(watchdog)
      dispatch({ type: "offline" })
      timer = window.setTimeout(connect, Math.min(12000, 400 * 2 ** retry++) + Math.random() * 250)
    }
    async function connect() {
      try {
        const result = await fetch("/session", {
          method: "POST",
          headers: { "X-Tilewars": "play" },
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(12000)]),
        })
        if (stopped) return
        if (!result.ok) {
          reconnect()
          return
        }
        const ws = new WebSocket(
          `${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/ws`,
        )
        socket.current = ws
        watchdog = window.setTimeout(() => ws.close(), 12000)
        ws.onclose = reconnect
        ws.onmessage = (event: MessageEvent<string>) => {
          if (stopped || socket.current !== ws) return
          const message: Message = JSON.parse(event.data)
          if (message.type === "resync") {
            ws.close()
            return
          }
          if (message.type === "snapshot") {
            retry = 0
            window.clearTimeout(watchdog)
          }
          dispatch(message)
        }
      } catch {
        reconnect()
      }
    }
    const disconnect = () => socket.current?.close()
    window.addEventListener("offline", disconnect)
    void connect()
    return () => {
      window.removeEventListener("offline", disconnect)
      stopped = true
      controller.abort()
      window.clearTimeout(timer)
      window.clearTimeout(watchdog)
      socket.current?.close()
    }
  }, [])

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
    if (tile && tile.unlock > Date.now() + state.offset) {
      notify("Still protected")
      return
    }
    send({ type: "claim", id, version: tile?.version ?? 0 })
  }
  const player = state.players[state.me]
  const mine = scores.find(([id]) => id === state.me)?.[1] ?? 0
  return {
    state,
    player,
    mine,
    scores,
    claim,
    notify,
    rename: (name: string) => send({ type: "rename", name }),
  }
}

export type Game = ReturnType<typeof useGame>
