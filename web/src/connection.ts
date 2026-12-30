import type { Action, Message, Tile } from "./model"

export function deadline(unlock: number, offset: number, received: number) {
  return Math.min(received + 3000, unlock - offset)
}

export function connectBoard(socket: { current: WebSocket | null }, dispatch: (action: Action) => void) {
  let attempt: AbortController | undefined
  let retries = 0
  let timer: number

  function retire() {
    window.clearTimeout(timer)
    attempt?.abort()
    attempt = undefined
    const ws = socket.current
    socket.current = null
    if (ws) {
      ws.onerror = ws.onclose = ws.onopen = ws.onmessage = null
      ws.close()
    }
  }

  function retry() {
    retire()
    dispatch({ type: "offline" })
    if (!navigator.onLine) return
    const delay = Math.min(12000, 400 * 2 ** retries++)
    timer = window.setTimeout(start, delay * (0.75 + Math.random() * 0.5))
  }

  async function start() {
    retire()
    if (!navigator.onLine) return
    const controller = new AbortController()
    attempt = controller
    const { signal } = controller
    const fail = () => {
      if (!signal.aborted) retry()
    }
    function watch() {
      window.clearTimeout(timer)
      timer = window.setTimeout(fail, 12000)
    }
    try {
      watch()
      const result = await fetch("/session", {
        method: "POST",
        headers: { "X-Tilewars": "play" },
        signal,
      })
      if (signal.aborted) return
      if (!result.ok) return fail()
      const url = new URL("/ws", location.href)
      url.protocol = location.protocol === "https:" ? "wss:" : "ws:"
      const ws = new WebSocket(url)
      socket.current = ws
      let offset: number | undefined
      watch()
      ws.onopen = watch
      ws.onclose = ws.onerror = fail
      ws.onmessage = (event: MessageEvent<string>) => {
        if (signal.aborted) return
        const received = performance.now()
        let message: Message
        try {
          message = JSON.parse(event.data)
        } catch {
          return fail()
        }
        if (message.type === "resync") return fail()
        if (message.type === "snapshot") {
          retries = 0
          window.clearTimeout(timer)
          offset = message.now - received
        }
        if (offset === undefined) return fail()
        const skew = offset
        // Normalize the server's epoch timestamps to this browser's monotonic clock once.
        const local = (tile: Tile): Tile => ({ ...tile, unlock: deadline(tile.unlock, skew, received) })
        if (message.type === "snapshot") message.tiles = message.tiles.map(local)
        if (message.type === "claimed" || (message.type === "rejected" && message.tile))
          message.tile = local(message.tile!)
        dispatch(message)
      }
    } catch {
      fail()
    }
  }
  const online = () => {
    if (!attempt) void start()
  }
  window.addEventListener("offline", retry)
  window.addEventListener("online", online)
  void start()
  return () => {
    window.removeEventListener("offline", retry)
    window.removeEventListener("online", online)
    retire()
  }
}
