import { createRoot } from "react-dom/client"
import { CircleHelp, X, Users } from "lucide-react"
import "@fontsource-variable/dm-sans"
import "@fontsource-variable/space-grotesk"
import "./base.css"
import "./dialog.css"
import "./board.css"
import "./profile.css"
import "./responsive.css"
import { Board } from "./board"
import { Profile } from "./profile"
import { useGame } from "./hooks/use-game"
import { usePanel } from "./hooks/use-panel"
import { color } from "./utils/model"

function Game() {
  const game = useGame()
  const panel = usePanel(game)
  const { state, player } = game
  return (
    <>
      <header>
        <h1>
          <img width="38" src="/mark.svg" alt="" />
          TileWars
        </h1>
        <div className="status">
          <i className={state.live ? "online" : ""} />
          <Users size={16} />
          {state.live ? `${state.online} online` : state.me ? "Reconnecting…" : "Connecting…"}
        </div>
        <button
          className="help"
          onClick={() => panel.rules.current?.showModal()}
          aria-label="How to play"
        >
          <CircleHelp size={19} />
          <span>How to play</span>
        </button>
      </header>
      <main style={{ "--player": color(state.me) } as React.CSSProperties}>
        <Board game={game} highlight={panel.highlight} />
        <Profile game={game} panel={panel} />
      </main>
      <div role="status" className="toast">
        {state.notice}
      </div>
      <dialog ref={panel.edit}>
        <form onSubmit={panel.save}>
          <h2>Edit name</h2>
          <label>
            Display name
            <input
              name="name"
              key={player?.revision}
              defaultValue={player?.name}
              required
              maxLength={18}
              pattern="[\p{L}\p{M}\p{N} \-]+"
            />
          </label>
          <p>Use letters, numbers, spaces or hyphens.</p>
          <button className="primary wide" disabled={!state.live}>
            Save name
          </button>
        </form>
        <button className="close" aria-label="Cancel" onClick={() => panel.edit.current?.close()}>
          <X />
        </button>
      </dialog>
      <dialog ref={panel.rules}>
        <h2>How to play</h2>
        <p>
          <b>1. Claim.</b> Tap any open tile to paint it your color. Everyone plays on the same board.
        </p>
        <p>
          <b>2. Steal.</b> A dot protects a new tile for three seconds. Once it fades, anyone can take
          it.
        </p>
        <p>
          <b>3. Lead.</b> Hold the most tiles to top the leaderboard. Your tiles stay when you leave.
        </p>
        <p>Pinch or use + to zoom, then drag to pan. Keyboard players can use the arrows and Enter.</p>
        <button className="wide primary" onClick={() => panel.rules.current?.close()}>
          Got it
        </button>
      </dialog>
    </>
  )
}
createRoot(document.getElementById("root")!).render(<Game />)
