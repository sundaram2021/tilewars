<div align="center">
  <img src="web/public/mark.svg" width="42" alt="" />
  <h1>TileWars</h1>
  <p>One shared board. 1,024 tiles. Hold the most to take the lead.</p>
  <p><a href="https://tilewars-7tvy.onrender.com"><b>Play live</b></a> · <a href="#how-real-time-updates-work">Real-time updates</a> · <a href="#trade-offs">Trade-offs</a> · <a href="#benchmarks">Benchmarks</a></p>
  <a href="https://tilewars-7tvy.onrender.com/demo-100.mp4"><img src="docs/demo-100.webp" width="600" alt="A match starts with an empty board. 100 simulated players claim tiles in 100 colors and trade the lead nine times." /></a>
  <p>100 simulated players · 100 colors · 9 lead changes · <a href="https://tilewars-7tvy.onrender.com/demo-100.mp4">Play with controls (41s)</a></p>
</div>

## Play

Tap a tile to claim it. A white dot protects it for three seconds. Then anyone can steal it. Open a private window to play against yourself.

Your tiles have a dark outline. Use **Highlight my tiles** to dim the rest.

Pinch to zoom and drag to pan. On a keyboard, use the arrow keys and Enter.

## How it works

I chose React to skip rendering unchanged tiles, TypeScript to check event types and Vite to build the site. Go serves the site and WebSockets on one port. PostgreSQL stores tile ownership across restarts.

## How real-time updates work

1. **Join.** Each browser opens a WebSocket. Go queues updates while it reads the board, sends the snapshot first, then sends any queued changes.
2. **Claim.** A click sends the tile ID and version. Go identifies the player from their session cookie. One PostgreSQL update checks the lock and version, changes the owner and increments the version. If two players claim the same version, only one can win.
3. **Broadcast.** Once PostgreSQL commits, Go sends only the changed tile to every connected browser. Each browser updates the board and leaderboard without a refresh and ignores older or duplicate tile versions.
4. **Reconnect.** Each socket has its own writer and a bounded queue. If the queue fills, Go closes that connection so other players can keep playing. After a disconnect, the browser reconnects automatically and gets a fresh snapshot.

## Trade-offs

- **One Go instance** keeps broadcasts and online counts simple. More instances would need to share both.
- **PostgreSQL** adds a round trip to each claim. Waiting for the commit keeps ownership consistent across restarts.
- **Player colors** use the golden angle to spread hues across guest IDs. Similar shades can still occur, so your tiles also have an outline.
- **Guest cookies** let anyone play right away. Clearing the cookie loses access to that identity.

## Benchmarks

Each simulated player had a WebSocket. I sent 300 claims per round at 20 per second in total. I timed each claim from send to receipt by other players, excluding setup and rendering. **p95** is the time within which 95% of updates arrived.

| Test | 50 players · p95 | 100 players · p95 |
| --- | ---: | ---: |
| Production · recaptures before tuning | 271.5 ms | 455.6 ms |
| Production · recaptures after tuning | 149.9 ms | 195.1 ms |
| Singapore test · first claims | 22.79 ms | 44.48 ms |
| Singapore test · recaptures | 10.64 ms | 17.50 ms |

- In **production**, a remote runner connected through a proxy to Render in Singapore. Players competed over 84 tiles backed by managed PostgreSQL.
- In the **Singapore test**, one Render service ran the same game code with local PostgreSQL. A second service in Singapore simulated the players. They claimed 300 empty tiles, then competed over 84 of them.

Every update arrived, including 44,400 per production build and 88,800 across both test matches. Each race for one tile had a single winner.

Only the separate test met my 80 ms p95 target. The network path and database setup differed, so that result doesn’t predict production latency.

### Go profiling

I reused one timer per socket, moved heartbeats to the background and kept only the latest online count. I averaged two local runs per build, each with 100 clients and 600 claims.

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
LOAD_TEST=1 go test -count=1 -v -run TestLiveLoad ./game/server
cd web
npx playwright install chromium --only-shell
npm test
```

[Render config](render.yaml) · [Test workflow](.github/workflows/test.yml)
