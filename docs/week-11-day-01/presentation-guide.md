# Week 11, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-11-day-01.html` (26 slides)  
**Theme:** Channels, pipelines, and the **worker pool** — the concurrency pattern to keep.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 10 + one pattern |
| Core ideas | 5–13 | Channels, close, select, pipeline, pool, WaitGroup, SMS/kata |
| Live + lab | 14–18 | Channel demo, pool demo, import stretch, pitfalls, gate |
| Close | 19–26 | Homework, vocabulary, limits, review bar, Q&A |

**One sentence for the day:** Bound concurrency with a fixed-N worker pool — workers pull from a job channel; results come back on another.

**Class flow (big steps for the day)**

1. Check week 10: goroutines can start; Create stays sync; `-race` was previewed.  
2. Teach channels: send/receive, unbuffered vs buffered.  
3. Close + `range`, then one `select` timeout.  
4. Sketch a pipeline (stage → stage).  
5. Build the forever pattern: **jobs → N workers → results**.  
6. Use WaitGroup only as the join before `close(results)`.  
7. Live: channel basics, then `worker-lab`.  
8. Lab = hash-list kata. Import API is stretch. Mutex race fix waits for week 12.

---

## Slide 1 — Title

**On screen:** Week 11, Day 1 — Channels, pipelines, and the worker pool.

**Say (simple):**  
Last week you could start goroutines and you saw races. Today goroutines **talk** through channels. The pattern to remember is the **worker pool**. The import API is stretch. Mutex deep-dive is week 12.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **worker pool**. Leave it up all day.  
3. Under it: `jobs → N workers → results`.

**Do:** Confirm `cd docs/week-11-day-01/starter/worker-lab && go test ./...` is green on the projector machine before class.

---

## Slide 2 — Since last week

**On screen:** You can start Gs. Now make them talk safely.

**Explain simply:**
- `-race` literacy exists from week 10. **Create stays sync** — one request, one handler, no naked `go`.  
- A **channel** is a typed pipe between goroutines: one side sends, the other receives.  
- Today: send/receive, close, `range`, `select`, pipeline, **worker pool**.  
- Mutex deep-dive is **week 12**. Today WaitGroup is only **glue** so the pool knows when workers are done.

**Ask:** “What is a channel?” → typed pipe; send and receive are how goroutines hand off work.  
**Ask:** “Did anyone put naked `go` inside Create?” If yes, undo that before you continue.

**Steps:**
1. Cold-call the channel question (20 seconds).  
2. Spot-check one volunteer Create path still runs without extra goroutines.  
3. Say: “Races and mutex come next week. Today we move work with channels.”

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 11 works, you can…

**Contract with the class (read aloud):**
1. Choose unbuffered vs buffered and say why.  
2. Close a channel and `range` until it is drained.  
3. Use `select` once (a timeout is enough).  
4. Sketch a pipeline (stage → stage).  
5. Implement a **worker pool** of N workers over a job channel.

**Say:** Passing today is the pool kata. The import endpoint is optional stretch, useful if the kata is already solid.

**Steps:**
1. Read the five outcomes slowly.  
2. Circle the last one: worker pool.  
3. Tell them the lab gate later is: fixed N + job channel + WaitGroup before closing results.

---

## Slide 4 — Software engineering: worker pool

**On screen:** Bound concurrency. N workers pull jobs. Results on another channel.

**Explain simply:**
- Weak design: `go` once per student in a 10k import → thousands of goroutines, hard to reason about.  
- Strong design: start **N** workers once. They **pull** from `jobs` and send outcomes on `results`.  
- SMS stretch: `POST /api/students/import` → `{created, failed}`.  
- If the room struggles: **hash-list kata only**; sketch import on the board.

**Board line:** *Bound the workers. Share one job queue.*

**Steps:**
1. Point at the lede on the slide.  
2. Leave on the board: `jobs → N workers → results`.  
3. Say: “If import feels heavy, we still finish the kata. That is the real win today.”

---

## Slide 5 — Channels

**On screen:** `make(chan T)` vs `make(chan T, n)`; send / receive.

**Explain simply:**
- **Unbuffered** (`make(chan int)`): a send waits until someone receives. That is a handshake.  
- **Buffered** (`make(chan int, 8)`): a send waits only when the buffer is full.  
- Syntax: `ch <- x` sends · `v := <-ch` receives.  
- The type after `chan` is the only value that channel will carry.

**Live cue:** Promise a 60-second send/receive on slide 14.

**Steps:**
1. Write both `make` lines on the board.  
2. Act out unbuffered: “sender waits until the other person takes the note.”  
3. Act out buffered: “you can drop 8 notes in the tray; the 9th waits.”  
4. Show `ch <- 1` and `v := <-ch` once so the arrows stick.

---

## Slide 6 — Directional channels

**On screen:** `chan<-` send-only · `<-chan` receive-only.

**Explain simply:**
- Function signatures can say “this side only sends” or “this side only receives.”  
- The compiler then blocks the reverse use.  
- This is optional depth: show it once so the syntax is familiar. The lab still works with plain `chan T`.

**Ask:** “If `produce` takes `chan<- int`, can it receive from that channel?” → No. The arrow says send-only.

**Steps:**
1. Read `produce` and `consume` aloud.  
2. Point: arrow beside `chan` is the allowed direction.  
3. Move on in under two minutes. Do not quiz directional types in the lab gate.

---

## Slide 7 — Close + range

**On screen:** Sender closes; receivers drain with `range`.

**Explain simply:**
1. **Only the sender** should close.  
2. Sending on a closed channel **panics**.  
3. `for v := range ch` runs until the channel is closed **and** empty.  
4. `v, ok := <-ch` gives `ok == false` when the channel is closed and drained.

**Common bug:** several workers all call `close` → panic (`close of closed channel`).

**Steps:**
1. Write the four rules on the board.  
2. Draw one producer arrow into `ch`, then `close(ch)`.  
3. Draw workers ranging until empty.  
4. Say the bug out loud: “Workers receive. The producer closes `jobs`.”

---

## Slide 8 — select

**On screen:** Wait on several channel ops; timeout with `time.After`.

**Explain simply:**
- `select` waits on more than one channel operation.  
- One ready case runs. If several are ready, Go picks one at random.  
- `time.After(time.Second)` is the easy timeout case for today.  
- `default` makes `select` non-blocking. Use it sparingly — it is easy to busy-loop.

**Say:** One live timeout example is enough. Week 12 will reuse `select` with `ctx.Done()`.

**Steps:**
1. Read the three cases: receive `a`, send `b`, timeout.  
2. Ask: “If nothing is ready, what happens?” → the `select` waits.  
3. Optional 30-second sketch: a timeout case so a demo does not hang the class.

---

## Slide 9 — Pipeline

**On screen:** `gen` → `square` → `range`.

**Explain simply:**
- `gen` and `square` are **example stages you write**. They are Go functions in a teaching sketch, not language builtins.  
- Each stage = goroutine(s) + channel(s). Data flows stage → stage.  
- Unbuffered or small buffers give **backpressure**: a slow later stage slows the earlier one.  
- A worker pool is a special pipeline: many workers share one job queue.

**Steps:**
1. Draw three boxes on the board: gen / square / print, with arrows.  
2. Say: “Each box can run as a goroutine. Channels are the arrows.”  
3. Bridge: “A pool is the same idea with N workers on one shared queue.”

---

## Slide 10 — Worker pool (core)

**On screen:** `jobs`, `results`, loop `N` workers.

**Explain simply — the forever pattern:**
1. Make `jobs` and `results` channels.  
2. Start **N** workers that `range` over `jobs` and send to `results`.  
3. Enqueue work. **`close(jobs)`** when sending is done.  
4. Collect from `results` after workers finish (WaitGroup on the next slide).

**Say:** Fixed N. Workers pull. One job channel. That is a pool.

**Steps:**
1. Type or point at the four-line starter on the slide.  
2. Ask: “How many goroutines for 10,000 jobs if N is 4?” → about 4 workers, plus a producer/closer, not 10,000.  
3. Tell them the lab builds this exact shape with SHA-256 of strings.

---

## Slide 11 — WaitGroup preview

**On screen:** `Add` / `Done` / `Wait` then `close(results)`.

**Explain simply:**
- WaitGroup answers: **“Are the workers done?”**  
- `Add(N)` before the loop. Each worker `defer wg.Done()`. `wg.Wait()` blocks until all Done.  
- Close `results` **after** `Wait`, so collectors do not hang and workers do not send on a closed results channel.  
- WaitGroup is the **join**. Mutex and the race fix are week 12.

**Common bug:** close `results` too early → panic or missing results.

**Steps:**
1. Point at `wg.Add(N)` and `defer wg.Done()`.  
2. Circle `wg.Wait()` then `close(results)`.  
3. Say: “WaitGroup joins. It does not lock shared data. We name that next week.”

---

## Slide 12 — SMS stretch: import

**On screen:** JSON array in → pool → `{created, failed}`.

**Explain simply:**
- Body is a **JSON array** of students.  
- A pool of N workers validates each row and inserts into the **in-memory** store. Postgres is still later.  
- Bad rows bump `failed`. Good rows bump `created`. Optional `errors` list.  
- If the room is struggling, sketch this API on the board and keep lab time on the kata.

**Say:** Homework is import **or** a documented kata. Both are fine.

**Steps:**
1. Show the response shape `{created, failed}`.  
2. Remind: Gin `ShouldBindJSON` on a struct expects an object; import must decode `[]CreateStudentRequest`.  
3. If you demo later, use one good row and one empty row so `failed` is visible.

---

## Slide 13 — Kata options

**On screen:** Hash list / resizer sketch.

**Explain simply:**
- **Hash list:** jobs are strings; workers compute SHA-256; collect digests. Starter ships this under `worker-lab/`.  
- **Resizer sketch:** jobs are image paths (mocked); workers “process”; count OK/fail.  
- Same pool shape as import. Swap the job type.

**Say:** Kata first. SMS second. The hash-list starter is the path for today.

**Steps:**
1. Open `docs/week-11-day-01/starter/worker-lab/` on the projector for 20 seconds.  
2. Tell pairs: “You will hash the starter list with 4 workers.”  
3. Resizer is a story only — do not start image libraries today.

---

## Slide 14 — Live demo: channel basics

**On screen:** Send, receive, close, `range`.

**Explain simply:**  
A buffered channel of size 2 can take `"a"` and `"b"` without a waiting receiver. `close` lets `range` finish. Keep this under two minutes, then go to the pool.

**Steps (do this live):**
1. Open a scratch `main.go` or the board.  
2. Type or paste:

```go
ch := make(chan string, 2)
ch <- "a"
ch <- "b"
close(ch)
for s := range ch {
    fmt.Println(s)
}
```

3. Run it. Show `a` then `b`.  
4. Optional: comment out `close(ch)` and show that `range` would hang — then put `close` back.  
5. Say: “Now the pool uses the same close + range idea with N workers.”

---

## Slide 15 — Live demo: worker pool

**On screen:** N workers · job channel · results.

**Explain simply:**  
The starter hashes a list with a fixed pool. Tests live in `pool/`. `main` is in `worker-lab/`, so you run commands from `worker-lab/`, because `pool` is `package pool`.

**Steps (do this live):**
1. `cd docs/week-11-day-01/starter/worker-lab`  
2. Run:

```bash
go test ./pool/
go run . -n 4
```

3. Open `pool/pool.go`. Point in order: make channels → start N workers → producer closes `jobs` → WaitGroup closer closes `results` → collect.  
4. Change `-n 4` to `-n 1` once so they see the same digests with a different worker count.  
5. Walk or type the starter. Keep the API as shipped.

**Note:** Lab sheet also says `go test ./...` and `go run .` (default `-n` is already 4).

---

## Slide 16 — Live demo: import stretch (optional)

**On screen:** Wire the pool behind Gin.

**Explain simply:**  
`POST /api/students/import` binds a JSON array, runs a 4-worker pool, and returns counts. Cut this demo if the kata still needs the hour.

**Steps (only if time):**
1. From `docs/week-11-day-01/starter/backend`, run `go run ./cmd/server`.  
2. In a second terminal:

```bash
curl -s -X POST localhost:8080/api/students/import \
  -H 'Content-Type: application/json' \
  -d '[{"first_name":"Ada","email":"ada@example.com","course":"SE"},{"first_name":"","email":"x","course":""}]'
```

3. Expect `created` at least 1 and `failed` at least 1.  
4. If the kata is behind, sketch the route on the board and stop.

---

## Slide 17 — Pitfalls

**On screen:** Channel bugs that panic or hang.

**Explain simply:** These four bugs panic or hang. Quiz them, then give the fix.

**Explain each with a fix:**

| Bug | What you see | Fix |
| --- | --- | --- |
| Send on closed channel | panic | Close only after the last send, and only from the producer |
| Forget to close | `range` hangs forever | Producer closes `jobs` after enqueue |
| Close from many goroutines | panic | One closer. Workers receive; they do not close |
| `go` per job | unbounded concurrency | Start N workers once; they pull from `jobs` |

**Ask:** “How many goroutines for 10k jobs?” → about N workers.

**Steps:**
1. Quiz the four rows aloud, one at a time.  
2. For each miss, have the room say the fix.  
3. Point back at the board pattern: `jobs → N workers → results`.

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

**Explain simply:** Lab is done when the kata runs, close ownership is clear, and the pool uses fixed N plus a job channel. Import stays optional.

**Gate checklist (also on the lab sheet):**
- [ ] Can explain unbuffered vs buffered  
- [ ] Worker pool kata runs (hash list or equivalent)  
- [ ] WaitGroup used to join workers before closing results  
- [ ] Solution uses a job channel and fixed N workers  
- [ ] Optional: import endpoint sketched or started  

**Steps for students:**
1. `cd docs/week-11-day-01/starter/worker-lab`  
2. `go test ./...` then `go run . -n 4`  
3. Be ready to point at who closes `jobs` and who closes `results`.  
4. Only then start import stretch.

**Instructor walk:** Ask “How many goroutines per 10k jobs?” The answer should be about N workers.

---

## Slide 19 — Homework

**On screen:** Import **or** documented kata.

**Explain simply — pick one path:**
- **A:** `POST /api/students/import` with a pool → `{created, failed}`.  
- **B:** Documented worker pool under `internal/workers/` (or keep `worker-lab`). Delete before production if unused.  
- PR must explain **N** and **who closes which channel**.

**Steps for students:**
1. Choose A or B in the PR description.  
2. Keep Create/list sync.  
3. Write two sentences: N workers; producer closes `jobs`; WaitGroup then close `results`.  
4. Run `gofmt` before you push.

---

## Slide 20 — Next session

**On screen:** Week 12 — mutex, WaitGroup, context, races.

**Explain simply:**
- Next week we **fix** the week-10 race for real with a mutex and `go test -race`.  
- Handlers will pass request-scoped `context`.  
- Bring a working pool mental model. WaitGroup stays the join; mutex protects shared data.

**Say:** Teaser only. Do not open mutex code today unless a pool is already writing a shared map with no lock — then park it for week 12 and keep the kata moving.

**Steps:**
1. Name the three week-12 words: mutex, context, `-race`.  
2. Remind: pool pattern stays; next week we protect the map.  
3. Move to vocabulary.

---

## Slide 21 — Words to keep

**On screen:** Channel · select · Pipeline · Worker pool.

**Explain simply:** These four words should be easy to say next week. Keep the quiz light and oral.

**Oral quiz (keep it light):**
- **Channel** — “Typed pipe between goroutines. Send/receive is the sync.”  
- **select** — “Wait on multiple channel cases.”  
- **Pipeline** — “Stages connected by channels.”  
- **Worker pool** — “Fixed N workers pulling from a job queue.”

**Steps:**
1. Cold-call four students, one word each.  
2. If someone says “a pool is go per item,” send them back to slide 10.  
3. Repeat the four words once as a class.

---

## Slide 22 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-11-day-01/starter/
  worker-lab/                 # hash-list worker pool kata  ← start here
  backend/
    internal/workers/         # homework option B
    internal/handlers/        # Import stretch
```

**Say:** Kata first. Their SMS fork stays theirs. These folders are the teaching starter.

**Steps:**
1. Open the `starter/` folder once on the projector.  
2. Point at `worker-lab/` as the first lab action.  
3. Point at `backend/internal/handlers/import.go` only if stretch is on the table.

---

## Slide 23 — Honest limits

**On screen:** What this week is not.

**Say clearly, then name the later week:**
- Mutex / race fix → week 12.  
- Postgres bulk insert → later, with the database.  
- A real pool has a **fixed N** and a job channel. Unbounded fan-out is a different design.  
- Normal Create/list/GetByID stay request-scoped handlers. Channels belong on batch work.

**Steps:**
1. Read the four bullets.  
2. If an advanced student wants mutex now: “Write the question down; we prove it with `-race` next week.”  
3. Keep lab time on the pool.

---

## Slide 24 — Safety

**On screen:** Still true.

**Say (simple):** Cap the demo size, keep fixtures fake, format the code, and leave binaries out of git.

**Three rules:**
1. Cap **N** and job list size in demos (4 workers and a handful of rows is enough).  
2. Import fixtures use `example.com` emails. No real secrets.  
3. `gofmt` before the PR. Do not commit compiled binaries (`worker-lab` binary, `server`).

**Steps:**
1. Show `-n 4` as the demo default.  
2. Show the curl JSON uses `ada@example.com`.  
3. Remind: `gofmt -w .` before homework push.

---

## Slide 25 — Review bar

**On screen:** Instructor merges when…

**Explain simply — merge when:**
1. Pool uses **fixed N + job channel**.  
2. Channels are closed by the **right owner** (producer closes `jobs`; results close after workers finish).  
3. PR explains created/failed or kata results.  
4. Create/list still sync and green.

**Say:** A submission that starts `go` once per row is not a pool. Ask them to start N workers and share one `jobs` channel.

**Steps:**
1. Use this list when you open PRs after class.  
2. First look: count of `go` sites vs a worker loop of size N.  
3. Second look: close ownership in the PR text.

---

## Slide 26 — Questions

**On screen:** Questions.

**Say (simple):** Take a few questions, then sit down at the kata. First action is tests, then a 4-worker run.

**Steps:**
1. First lab action: from `worker-lab/`, `go test ./pool/` then `go run . -n 4`.  
2. Read `pool/pool.go` and circle close ownership.  
3. Finish the lab-sheet checkboxes.  
4. Stretch only after the kata runs: sketch or start import.

**Do:** Put the first-lab commands on the board before you dismiss to laptops.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
cd docs/week-11-day-01/starter/worker-lab
go test ./...
go run . -n 4

# Live channel (slide 14) — tiny main or board
# make(chan string, 2); send a, b; close; range

# Live pool (slide 15) — stay in worker-lab/, not inside pool/
go test ./pool/
go run . -n 4

# Import stretch (slide 16) — only if kata time remains
cd ../backend && go run ./cmd/server
curl -s -X POST localhost:8080/api/students/import \
  -H 'Content-Type: application/json' \
  -d '[{"first_name":"Ada","email":"ada@example.com","course":"SE"},{"first_name":"","email":"x","course":""}]'
```

**Files to open (max three):**
1. `worker-lab/pool/pool.go` — jobs, N workers, close ownership  
2. `worker-lab/main.go` — `-n` flag and sample strings  
3. Optional: `backend/internal/handlers/import.go` — same pool behind Gin

---

## Appendix B — Student day checklist (print / share)

1. [ ] I can explain unbuffered vs buffered  
2. [ ] I know only the sender closes; never send on a closed channel  
3. [ ] `go test ./...` in `worker-lab` passes  
4. [ ] `go run . -n 4` prints hashes  
5. [ ] I can point at who closes `jobs` and who closes `results`  
6. [ ] WaitGroup joins workers before `results` is closed  
7. [ ] My solution uses a job channel and fixed N workers  
8. [ ] Optional: import sketched or started  
9. [ ] Homework path chosen: import **or** documented kata  

---

## Appendix C — Q&A

**Q: Is worker-lab part of SMS?**  
A: It is a separate demo module. Same *pattern* as import; different job type (strings vs students).

**Q: Why start N workers instead of `go` per job?**  
A: N is a cap you choose. Load, errors, and shutdown stay easier to reason about.

**Q: Who closes `jobs` vs `results`?**  
A: The producer closes `jobs` after the last send. The closer of `results` waits until workers finish (`WaitGroup`), then closes.

**Q: Why did `range` hang?**  
A: The channel was never closed. `range` waits for more values until close.

**Q: Why did the program panic on send or close?**  
A: Send after close, or close twice. One producer closes once, after sending is done.

**Q: Must we ship the import API today?**  
A: No. Kata in lab; homework is import **or** documented kata.

**Q: Our pool writes the students map and tests look flaky.**  
A: Concurrent map writes are a week-12 mutex topic. Keep Create’s map access serialized; do not invent a second store today.

**Q: Do Create and List need channels?**  
A: Keep those handlers sync. Use the pool for batch import or the hash kata.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Unbuffered vs buffered (slide 5) | Directional channels deep dive |
| Close + range rules (slide 7) | Long `select` tour |
| Worker pool + WaitGroup (slides 10–11) | Pipeline drawing beyond 2 minutes |
| Live pool in `worker-lab` | Import live demo |
| Lab kata + gate | Resizer kata |

Never skip: **fixed-N pool live** + **close ownership**. Import can stay a board sketch.

---

*Teaching aid for Week 11 Day 1 presentation — use beside the slides, not instead of them.*
