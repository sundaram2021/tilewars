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

I chose React so unchanged tiles can skip rendering. TypeScript checks the event types, and Vite builds the frontend into static files.

Go serves the app and WebSockets on one port. Each socket has its own writer so a slow browser can’t hold up the others. PostgreSQL settles competing claims in one update and keeps the board across restarts.

- **Identity.** A random cookie brings you back as the same guest. The server picks the owner from the session.
- **Claims.** Each click sends the tile ID and version. One SQL update checks the version and lock, changes the owner and bumps the version. Only one player can win that version.
- **Live updates.** Once PostgreSQL commits, Go pushes only the changed tile over WebSockets. Each browser counts the tiles to update its leaderboard.
- **Reconnects.** I queue updates before reading the board, send the snapshot first, then drain the queue. Clients ignore old versions. If setup stalls, the client drops that attempt and retries with a delay. A fresh snapshot repairs any gaps.

I kept presence and broadcasts in one process. Running multiple instances would need a shared event stream and presence tracking. Guest identities are tied to a browser, so clearing cookies loses access.

## Benchmarks

I sent 300 claims per round at about 20 per second from one cloud runner to Render in Singapore. I timed delivery to other WebSocket clients, excluding setup and rendering. The p95 is the time by which 95% of updates arrived.

| Players | Updates per run | Before p95 | New p95 | New ping p95 |
| ---: | ---: | ---: | ---: | ---: |
| 50 | 14,700 | 271.5 ms | 149.9 ms | 142.9 ms |
| 100 | 29,700 | 455.6 ms | 195.1 ms | 183.1 ms |

All 44,400 expected updates arrived once after the change. When 100 players tried the same tile version, one won and 99 got a conflict.

Both live rounds missed my 80 ms p95 target. Database work through queuing took 2.2–4.1 ms at p95. Idle pings took 97.6 ms at p95 on this route. Ping times also improved between runs, so I can’t credit the server changes for the full drop.

### Go profiling

Go’s CPU and allocation profiles pointed to the socket writer. I now reuse one write timer per connection, send heartbeats in the background and keep only the latest online count. Each client has a separate queue for tile changes. If it fills, I disconnect the client so it can reload the board.

I ran each build twice locally with 100 clients and 600 claims per run. These are averages.

| Go server | Before | After |
| --- | ---: | ---: |
| CPU time | 7.13 s | 4.54 s |
| Bytes allocated per run | 50.15 MB | 2.35 MB |
| Heap after garbage collection | 3.34 MB | 3.11 MB |

[Full results, test setup and limits](docs/performance.md)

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
