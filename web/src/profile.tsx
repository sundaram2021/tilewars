import { memo } from "react"
import { Pencil, Eye, EyeOff, Trophy, Link2 } from "lucide-react"
import type { Game } from "./hooks/use-game"
import type { Panel } from "./hooks/use-panel"
import { color } from "./utils/model"

function Sprite({ id }: { id: number }) {
  return (
    <svg aria-hidden="true" viewBox="0 0 20 20" className="sprite" shapeRendering="crispEdges">
      <path fill="#28253f" d="M4 1h3v2h6V1h3v4h2v2h2v9h-2v2h-1v2h-5v-2H8v2H3v-2H2v-2H0V7h2V5h2z" />
      <path fill={color(id)} d="M5 2h1v3h8V2h1v4h2v2h1v7h-2v2H4v-2H2V8h1V6h2z" />
      <path fill="#fff" opacity=".45" d="M4 6h10v1H4zM3 7h2v2H3z" />
      <path fill="#29253e" d="M6 9h2v4H6zm6 0h2v4h-2zm-4 4h4v1H8z" />
      <path fill="#ffdbb5" d="M3 12h2v1H3zm12 0h2v1h-2z" />
    </svg>
  )
}

type ScoreProps = { id: number; name?: string; count: number; isMe: boolean }

const Score = memo(function Score({ id, name, count, isMe }: ScoreProps) {
  return (
    <li>
      <Sprite id={id} />
      <span>{name}</span>
      {isMe && <small>You</small>}
      <b>{count}</b>
    </li>
  )
})

export function Profile({ game, panel }: { game: Game; panel: Panel }) {
  const { state, player, mine, rank, scores } = game
  return (
    <aside>
      <section className="panel profile">
        <div className="land">
          <Sprite id={state.me} />
        </div>
        <div className="identity">
          <i style={{ backgroundColor: color(state.me) }} />
          <strong>{player?.name ?? "Joining…"}</strong>
          <small>You</small>
          <button
            disabled={!state.live}
            aria-label="Edit name"
            onClick={() => panel.edit.current?.showModal()}
          >
            <Pencil size={16} />
          </button>
        </div>
        <div className="stats">
          <div>
            <b>{mine}</b>Tiles held
          </div>
          <div>
            <b>{(mine / 10.24).toFixed(1)}%</b>Board share
          </div>
        </div>
        <button className="wide" aria-pressed={panel.highlight} onClick={panel.toggle}>
          {panel.highlight ? <EyeOff /> : <Eye />}
          {panel.highlight ? "Show all tiles" : "Highlight my tiles"}
        </button>
      </section>
      <details className="panel leaders" open>
        <summary>
          <Trophy size={21} fill="#ffce55" /> Leaderboard
        </summary>
        <ol aria-label="Player rankings" tabIndex={scores.length > 5 ? 0 : undefined}>
          {scores.map(([id, count]) => (
            <Score
              key={id}
              id={id}
              name={state.players[id]?.name}
              count={count}
              isMe={id === state.me}
            />
          ))}
        </ol>
        {!scores.length && <p>Claim a tile to take the lead.</p>}
        {scores.length >= 5 && <p>Your rank · {rank ? `#${rank}` : "Unranked"}</p>}
        <button className="wide primary" onClick={panel.share}>
          <Link2 /> Invite friends
        </button>
      </details>
    </aside>
  )
}
