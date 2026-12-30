<div align="center">
  <img src="web/public/mark.svg" width="42" alt="" />
  <h1>TileWars</h1>
  <p>One shared board. 1,024 tiles. Hold the most to take the lead.</p>
  <p><a href="https://tilewars-7tvy.onrender.com"><b>Play live</b></a> · <a href="https://tilewars-7tvy.onrender.com/demo.mp4"><b>Watch the 14-second demo</b></a> · <a href="#benchmarks">Benchmarks</a></p>
  <a href="https://tilewars-7tvy.onrender.com/demo.mp4"><img width="480" src="docs/board.png" alt="Watch two players capture tiles on the same board" /></a>
</div>

## Play

Tap a tile to claim it. A white dot protects it for three seconds. Then anyone can steal it. Open a private window to play against yourself.

Pinch to zoom and drag to pan. On a keyboard, use the arrow keys and Enter.

## How it works

I used React, TypeScript and Vite for the board. One Go service serves the app and handles WebSockets. PostgreSQL stores players and tiles.

- **Identity.** A random cookie brings you back as the same guest. The server picks the owner from the session.
- **Claims.** Each click sends the tile ID and version. One SQL update checks the version and lock, changes the owner and bumps the version. Only one player can win that version.
- **Live updates.** After commit, Go sends the changed tile to everyone. Each browser counts its tiles to build the leaderboard.
- **Reconnects.** I queue updates before reading the board, send the snapshot first, then drain the queue. Clients ignore old versions. A slow client gets a fresh snapshot on reconnect.

I kept presence and broadcasts in one process. Running multiple instances would need a shared event stream and presence tracking. Guest identities are tied to a browser, so clearing cookies loses access.

## Benchmarks

I ran 300 claims per round at 20 per second on Linux with Go 1.27.5 and PostgreSQL 19. Times run from a WebSocket send to another local client reading the update. They exclude browser painting and internet latency.

| Clients | Peer deliveries | Median | p95 | Sender p95 |
| ---: | ---: | ---: | ---: | ---: |
| 50 | 14,700 | 3.05 ms | 18.54 ms | 20.26 ms |
| 100 | 29,700 | 2.29 ms | 9.93 ms | 10.60 ms |

Both runs delivered every update exactly once and matched the database. These are individual runs, so timings vary. In a separate race, **100 claims for the same version produced one winner**.

## Run locally

Use Go 1.27.5, Node 24 and an empty local PostgreSQL database. Set `DATABASE_URL` to its connection string.

```sh
npm ci --prefix web
npm run build --prefix web
go run .
```

Open [localhost:8080](http://localhost:8080). The server creates the tables on startup.

## Test

Keep the local app running. Use a fresh board for the browser tests. The Go tests use temporary schemas.

```sh
export TEST_DATABASE_URL="$DATABASE_URL"
go test -race ./...
LOAD_TEST=1 go test -count=1 -v -run TestLiveLoad ./game
cd web
npx playwright install chromium --only-shell
npm test
```

[Render config](render.yaml) · [Test workflow](.github/workflows/test.yml) · [Demo file](web/public/demo.mp4)
