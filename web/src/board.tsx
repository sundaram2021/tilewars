import { memo, type MouseEvent } from "react"
import { Grid2x2, Maximize, Minus, Plus, ShieldCheck } from "lucide-react"
import { useLock, useCountdown } from "./use-timers"
import { color } from "./model"
import type { Game } from "./use-game"
import { useBoard } from "./use-board"

type CellProps = {
  id: number
  owner: number
  name: string
  until: number
  focused: boolean
  pending: boolean
  mine: boolean
}
const Cell = memo(function Cell({ id, owner, name, until, focused, pending, mine }: CellProps) {
  const locked = useLock(until)
  return (
    <button
      type="button"
      tabIndex={focused ? 0 : -1}
      data-id={id}
      aria-label={`Tile ${id + 1}, ${name}${locked ? ", protected" : ""}`}
      className={`cell ${mine ? "mine" : ""} ${pending ? "pending" : ""} ${locked ? "locked" : ""}`}
      style={owner ? { backgroundColor: color(owner) } : undefined}
    />
  )
})

const Cells = memo(function Cells({ state, focus }: { state: Game["state"]; focus: number }) {
  return state.tiles.map((item, id) => {
    const owner = item?.owner.id ?? 0
    return (
      <Cell
        key={id}
        id={id}
        owner={owner}
        mine={owner === state.me && owner !== 0}
        name={state.players[owner]?.name ?? "Unclaimed"}
        pending={!!state.pending[id]}
        focused={focus === id}
        until={item ? item.unlock - state.offset : 0}
      />
    )
  })
})

export function Board({ game, highlight }: { game: Game; highlight: boolean }) {
  const b = useBoard()
  const { state } = game
  const { x, y, scale } = b.view
  const tile = b.hover === undefined ? undefined : state.tiles[b.hover]
  const seconds = useCountdown(tile ? tile.unlock - state.offset : 0)
  function click(event: MouseEvent<HTMLDivElement>) {
    if (event.detail && b.moved.current) return
    if (event.target instanceof HTMLButtonElement) game.claim(Number(event.target.dataset.id))
  }
  return (
    <section className="board panel">
      <div className="bar">
        <h2>
          <Grid2x2 size={20} /> Live board
        </h2>
        <div className="controls">
          <button aria-label="Zoom out" disabled={scale === 1} onClick={() => b.zoom(1 / 1.5)}>
            <Minus />
          </button>
          <output>{Math.round(scale * 100)}%</output>
          <button aria-label="Zoom in" disabled={scale === 5} onClick={() => b.zoom(1.5)}>
            <Plus />
          </button>
          <button aria-label="Fit board" onClick={b.reset}>
            <Maximize />
          </button>
        </div>
      </div>
      <div
        className="frame"
        ref={b.frame}
        {...b.events}
        onClick={click}
        onPointerOver={(e) => {
          if (e.target instanceof HTMLButtonElement) b.setHover(Number(e.target.dataset.id))
        }}
        onFocus={(e) => {
          if (e.target instanceof HTMLButtonElement) {
            const id = Number(e.target.dataset.id)
            b.setFocus(id)
            b.setHover(id)
          }
        }}
      >
        <div
          aria-label="Tile board"
          role="group"
          className={`grid ${highlight ? "highlight" : ""}`}
          style={{ transform: `translate(${x}px, ${y}px) scale(${scale})` }}
        >
          <Cells state={state} focus={b.focus} />
        </div>
      </div>
      <div className="caption">
        <span>
          {b.hover === undefined
            ? "Pick a tile to claim it"
            : `#${b.hover + 1} · ${tile ? state.players[tile.owner.id]?.name : "Unclaimed"}`}
        </span>
        <span>
          <ShieldCheck size={16} />
          {seconds ? `${seconds}s left` : "3s protection"}
        </span>
      </div>
    </section>
  )
}
