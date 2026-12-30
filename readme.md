<div align="center">
  <img src="web/public/mark.svg" width="42" alt="" />
  <h1>TileWars</h1>
  <p>One shared board. 1,024 tiles. Hold the most to take the lead.</p>
  <p><a href="https://tilewars-7tvy.onrender.com"><b>Play live</b></a> · <a href="https://tilewars-7tvy.onrender.com/demo.mp4"><b>Watch ten players compete</b></a> · <a href="#benchmarks">Benchmarks</a></p>
  <a href="https://tilewars-7tvy.onrender.com/demo.mp4"><img width="480" src="docs/board.png" alt="Watch ten Playwright guests fight for the lead on one live board" /></a>
  <p><small>One player’s view of ten Playwright guests competing on the live board.</small></p>
</div>

## Play

Tap a tile to claim it. A white dot protects it for three seconds. Then anyone can steal it. Open a private window to play against yourself.

Pinch to zoom and drag to pan. On a keyboard, use the arrow keys and Enter.

## How it works

I chose React so unchanged tiles can skip rendering. TypeScript checks event types as I code. Vite gives me fast local builds and static files that Go can serve.

Go handles HTTP and WebSockets on one port. Each socket has its own write loop so a slow browser can’t hold up the others. I chose PostgreSQL to settle competing claims in one update and keep the board across restarts.

- **Identity.** A random cookie brings you back as the same guest. The server picks the owner from the session.
- **Claims.** Each click sends the tile ID and version. One SQL update checks the version and lock, changes the owner and bumps the version. Only one player can win that version.
- **Live updates.** After commit, Go sends the changed tile to everyone. Each browser builds the leaderboard from the board.
- **Reconnects.** I queue updates before reading the board, send the snapshot first, then drain the queue. Clients ignore old versions. If setup stalls, the client drops that attempt and retries with a delay. A fresh snapshot repairs any gaps.

I kept presence and broadcasts in one process. Running multiple instances would need a shared event stream and presence tracking. Guest identities are tied to a browser, so clearing cookies loses access.

## Benchmarks

I sent 300 claims per round at about 20 per second. I timed each claim from send to receipt by the other WebSocket clients, excluding setup and rendering. 95% of updates arrived within the p95 time.

| Where | Clients | Peer updates | Median | p95 |
| --- | ---: | ---: | ---: | ---: |
| Local | 50 | 14,700 | 3.05 ms | 18.54 ms |
| Local | 100 | 29,700 | 2.29 ms | 9.93 ms |
| Render, first test | 50 | 14,700 | 81.9 ms | 111.5 ms |
| Render, first test | 100 | 29,700 | 91.8 ms | 130.2 ms |
| Render, new client | 50 | 14,700 | 247.7 ms | 678.8 ms |
| Render, new client | 100 | 29,700 | 266.8 ms | 574.6 ms |
| Render, 50-client repeat | 50 | 14,700 | 130.3 ms | 287.6 ms |

I ran the local tests on Linux with Go 1.27.5 and PostgreSQL 19. I ran both live tests from one cloud machine against Render in Singapore. The first used a WebSocket script. The retest ran the new connection code locally against the same live backend. It was slower. The first 50-client retest overlapped with browser tests, so I repeated it separately.

Across the three retest rounds, all 59,100 expected updates arrived once. When 100 clients raced for the same tile version, one won and 99 got a conflict.

Six session requests and two WebSocket upgrades needed a retry. All recovered. These runs don’t establish a capacity limit.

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
