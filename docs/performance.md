# TileWars performance

[Back to the README](../readme.md)

## 100-player demo

The [README match](../readme.md) is a separate local run. Playwright controlled one player in Chromium. Another 99 WebSocket clients played on the same empty board. All 100 guests claimed tiles. The lead changed nine times.

The clients received all 1,030 ownership changes, including 296 recaptures. All 100 clients agreed with PostgreSQL on the final 734 owned tiles. I verified 100 distinct fill colors in the [final frame](board-100.png).

## Production delivery

I tested [the previous build](https://github.com/sundaram2021/tilewars/commit/729662ac46d06e0356c7bf3791787afd165148ff) and [the optimized build](https://github.com/sundaram2021/tilewars/commit/56266d1217a87b4754c2db3bb1765c690cf21f46) on one Go service and managed PostgreSQL in Singapore. Both tests used the same remote runner, 100 guest sessions and 84 test tiles. I created the guests in the first run and reused their cookies in the second. I used the browser connection code with Node WebSockets. I waited for each client to receive a snapshot before measuring.

I sent 300 claims per round at about 20 per second. Each claim produced one acknowledgment and a separate delivery to every other client. I timed the sender and receiver on one monotonic clock. The runner connected through a proxy. The table excludes connection setup, browser painting and the separate race for one tile.

| Build | Players | Received | Median | p95 | p99 | Ping p95 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Previous | 50 | 14,700 | 109.0 ms | 271.5 ms | 413.1 ms | 268.4 ms |
| Previous | 100 | 29,700 | 151.0 ms | 455.6 ms | 563.1 ms | 413.3 ms |
| Optimized | 50 | 14,700 | 98.5 ms | 149.9 ms | 191.9 ms | 142.9 ms |
| Optimized | 100 | 29,700 | 98.4 ms | 195.1 ms | 265.7 ms | 183.1 ms |

Each round included 100 WebSocket pings. With five idle sockets, 25 pings gave a p95 of 113.7 ms before and 97.6 ms after. A ping skips the claim query. Its time includes the network, proxy and scheduling delays. It can’t identify one cause or predict latency from another location.

Database work plus queuing took 2.2–4.1 ms at p95 across 6 batches of 100 accepted claims. The log measures from the start of the database call through adding the update to each client queue. It excludes socket writes. Ping times varied between runs, so the change in delivery time can’t be attributed to Go alone.

The six batches below cover the optimized run. Each number is a p95 for 100 successes, in milliseconds. The contention test adds one successful claim between rounds, so a batch can span two phases.

| Batch | Database | Database through queue |
| ---: | ---: | ---: |
| 1 | 2.104 | 2.162 |
| 2 | 2.626 | 3.295 |
| 3 | 2.741 | 3.818 |
| 4 | 3.950 | 4.069 |
| 5 | 3.010 | 4.067 |
| 6 | 2.730 | 2.819 |

Both builds had one winner and 99 rejections in the 100-way race. All clients agreed on ownership and versions. A fresh snapshot matched all 84 tiles. Connection setup required 3 retries before and 2 after. All recovered.

### Earlier runs

Before adding ping probes I saw 111.5 ms and 130.2 ms p95 with 50 and 100 clients. A later run reached 678.8 ms and 574.6 ms. An isolated 50-client repeat reached 287.6 ms. Those runs used different clients or shared the test machine with other work. I kept them separate from the comparison above.

## Singapore test

I used two free Render services in Singapore with [the same game code as production](https://github.com/sundaram2021/tilewars/compare/56266d1217a87b4754c2db3bb1765c690cf21f46...ed6e61c47a0ca1cb8c34a08964124f6c2e2f3eab). One hosted the game with a temporary PostgreSQL 17 database. The other ran Node WebSocket clients through the game's connection code. Each client had its own guest session. I excluded the extra socket used for recording from the measurements.

I ran one match per group size. Every player started with zero tiles. After all clients received the empty board, they claimed 300 distinct tiles. They then made 300 more claims across 84 of those tiles. Both rounds ran at 20 claims per second in total. I used the same send-to-receipt timing as in production.

| Players | Round | Peer updates | Median | p95 | p99 | Ping p95 |
| ---: | --- | ---: | ---: | ---: | ---: | ---: |
| 50 | First claims | 14,700 | 8.82 ms | 22.79 ms | 76.74 ms | 6.36 ms |
| 50 | Recaptures | 14,700 | 8.39 ms | 10.64 ms | 13.40 ms | 6.25 ms |
| 100 | First claims | 29,700 | 9.99 ms | 44.48 ms | 80.34 ms | 9.15 ms |
| 100 | Recaptures | 29,700 | 9.61 ms | 17.50 ms | 46.62 ms | 6.32 ms |

I counted each delivery to another player once. The 100-player round produced 300 × 99 = 29,700 deliveries. All 88,800 expected deliveries arrived across the four rounds.

After timing, everyone tried to claim tile 1,024 at once. One player won in each match. The other 49 or 99 claims failed as expected. All clients received 601 changes including their own, and the final 301 owned tiles matched a fresh snapshot.

The recapture rounds are the closest match to production. The network route, service tier and database placement differed. One run per size can’t isolate any one factor or establish what production users in Singapore would see.

## CPU and memory

I ran Go 1.27.5 and PostgreSQL 19 on Linux with GOMAXPROCS set to 2. The server ran in a separate process from the test clients. I collected CPU, heap, mutex and blocking profiles during a run with 1,000 claims sent at 100 per second to 100 clients.

The original writer and the functions it called accounted for 73% of sampled CPU time. Socket writes were the largest cost. I moved JSON encoding outside the hub lock to shorten the time other publishers wait. Deadline creation and cancellation were major sources of allocations. The block profile showed writers waiting for events. Waiting did not consume CPU.

I compared two changes before timing the final build. With 100 clients and 600 claims per run, reusing the timer alone allocated about 11.6 MB per run. Registering socket cancellation once as well reduced that to 2.25 MB. A timed-out write still closes the connection. A slow heartbeat no longer holds up tile updates.

### Final comparison

I disabled profiling and ran the optimized, previous, previous and optimized builds in that order. Each run sent 600 claims at 50 per second to 100 clients after setup. CPU is user plus system time for Go. Allocated bytes include freed memory. Live heap is what remained after garbage collection with connections open. MB uses decimal units.

| Build | CPU time | Allocated | Allocations | Live heap | GC cycles | Peer p95 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Optimized | 5.87 s | 2.63 MB | 24,326 | 3.40 MB | 1 | 65.9 ms |
| Previous | 6.70 s | 50.15 MB | 684,412 | 3.33 MB | 15 | 62.9 ms |
| Previous | 7.55 s | 50.15 MB | 684,208 | 3.34 MB | 15 | 51.3 ms |
| Optimized | 3.21 s | 2.07 MB | 22,722 | 2.82 MB | 0 | 14.6 ms |

The two-run averages showed 36% less CPU time and 95% fewer allocated bytes. CPU and latency varied, so these numbers describe this workload only. The retained heap fell by about 7%. These tests don’t establish a maximum player count.

Reusing the PostgreSQL scan targets cut allocations for a full 1,024-tile snapshot from 3,091 to 1,045. An empty board costs two extra allocations. I tested empty, 16-, 512- and 1,024-tile boards in two runs of 150 reads each.

## Run the checks locally

Use a disposable local PostgreSQL database. The Go tests create temporary schemas. The load test uses a loopback server.

```sh
export TEST_DATABASE_URL="$DATABASE_URL"
go test -race ./...
go test -run '^$' -bench BenchmarkSnapshot -benchmem -benchtime=150x -count=2 ./game/postgres
LOAD_TEST=1 go test -race -count=1 -v -run TestLiveLoad ./game/server
```

For a local profile including both client and server, run the following from the project root. The load test sends 300 claims per round at 20 per second. The race detector and profiling both add overhead, so I keep them off for timing comparisons.

```sh
LOAD_TEST=1 go test -count=1 -run TestLiveLoad -o /tmp/tilewars.test \
  -cpuprofile /tmp/cpu.pprof -memprofile /tmp/heap.pprof ./game/server
go tool pprof -top /tmp/tilewars.test /tmp/cpu.pprof
go tool pprof -top -alloc_space /tmp/tilewars.test /tmp/heap.pprof
```

Production logs contain aggregate p95 values in microseconds for each batch of 100 successful claims. The app exposes no public profiling endpoint.
