export type Player = { id: number; name: string; revision: number }
export type Tile = { id: number; version: number; owner: Player; unlock: number }
export type Command = { type: "claim"; id: number; version: number } | { type: "rename"; name: string }
export type Message =
  | { type: "snapshot"; tiles: Tile[]; player: Player; now: number }
  | { type: "claimed"; tile: Tile }
  | { type: "rejected"; request: number; tile?: Tile; reason: string }
  | { type: "presence"; online: number }
  | { type: "renamed"; player: Player }
  | { type: "resync" }

export type Action =
  | Exclude<Message, { type: "resync" }>
  | { type: "pending"; request: number; id: number }
  | { type: "offline" }
  | { type: "notice"; text: string }
export interface State {
  tiles: (Tile | undefined)[]
  players: Record<number, Player>
  pending: Record<number, number>
  me: number
  online: number
  live: boolean
  notice: string
}

export const initial: State = {
  tiles: Array.from({ length: 1024 }),
  players: {},
  me: 0,
  pending: {},
  online: 0,
  live: false,
  notice: "",
}

function remember(players: State["players"], player: Player) {
  if ((players[player.id]?.revision ?? 0) < player.revision) players[player.id] = player
}

function merge(state: State, tile: Tile): State {
  if ((state.tiles[tile.id]?.version ?? 0) >= tile.version) return state
  const tiles = state.tiles.slice()
  tiles[tile.id] = tile
  const players = { ...state.players }
  remember(players, tile.owner)
  const pending = { ...state.pending }
  delete pending[tile.id]
  return { ...state, tiles, players, pending }
}

export function reduce(state: State, action: Action): State {
  switch (action.type) {
    case "snapshot": {
      const tiles = initial.tiles.slice()
      const players: State["players"] = {}
      remember(players, action.player)
      for (const tile of action.tiles) {
        tiles[tile.id] = tile
        remember(players, tile.owner)
      }
      return {
        ...initial,
        tiles,
        players,
        me: action.player.id,
        live: true,
      }
    }
    case "claimed":
      return merge(state, action.tile)
    case "renamed": {
      const players = { ...state.players }
      remember(players, action.player)
      return { ...state, players }
    }
    case "rejected": {
      const next = action.tile ? merge(state, action.tile) : state
      const pending = Object.fromEntries(
        Object.entries(next.pending).filter(([, request]) => request !== action.request),
      )
      return { ...next, pending, notice: action.reason }
    }
    case "presence":
      return { ...state, online: action.online }
    case "pending":
      return { ...state, pending: { ...state.pending, [action.id]: action.request }, notice: "" }
    case "notice":
      return { ...state, notice: action.text }
    case "offline":
      return { ...state, online: 0, live: false, pending: {} }
  }
}

export function rankings(tiles: State["tiles"]) {
  const counts = new Map<number, number>()
  for (const tile of tiles) {
    if (tile) counts.set(tile.owner.id, (counts.get(tile.owner.id) ?? 0) + 1)
  }
  return [...counts].sort(([a, x], [b, y]) => y - x || a - b)
}

const goldenAngle = 180 * (3 - Math.sqrt(5))

export function color(id: number): string {
  if (id === 0) return "#887d9c"
  const hue = (295 + (id - 1) * goldenAngle) % 360
  return `oklch(68% 0.16 ${hue})`
}
