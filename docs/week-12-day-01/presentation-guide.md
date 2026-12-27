# Week 12, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-12-day-01.html` (26 slides)  
**Theme:** Mutex, WaitGroup, context, races — protect shared memory and cancel work safely.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 11 + outcomes |
| Core ideas | 5–12 | Race, Mutex, RWMutex, WaitGroup, context, Gin, SMS, shutdown |
| Live + lab | 13–18 | Race lab, `-race` FAIL→PASS, timeout, shutdown, pitfalls, gate |
| Close | 19–26 | Homework, vocabulary, limits, review bar, Q&A |

**One sentence for the day:** Channels move work; mutexes protect data; context cancels work; `-race` proves you got it right.

**Class flow (big steps for the day)**

1. Confirm the week-11 pool mental model. WaitGroup joins; it does not lock data.  
2. Show a data race and why `-race` needs gcc + cgo.  
3. Fix shared memory with `sync.Mutex` (`defer Unlock`). Name `RWMutex`.  
4. Teach `context.WithTimeout` and `defer cancel()`.  
5. Wire Gin: handlers pass `c.Request.Context()`; repo methods take `ctx` first.  
6. Sketch graceful shutdown in `main`.  
7. Live: DATA RACE on the projector, then mutex, then green.  
8. Lab = race-lab red → mutex → green. SMS context wiring second.

---

## Slide 1 — Title

**On screen:** Week 12, Day 1 — Mutex, WaitGroup, context, and races.

**Say (simple):**  
Last week you built a **worker pool** — fixed N workers pulling jobs. Today we lock **shared memory** with a mutex, **cancel** work with context, and make `go test -race` go from red to green for real.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **race red → mutex → green**. Leave it up all day.  
3. Under it: **channel = work · mutex = data · context = cancel**.

**Do:** Confirm `gcc` is installed and `cd docs/week-12-day-01/starter/race-lab && CGO_ENABLED=1 go test -race ./...` runs. The default suite is green; you will unskip the unsafe test for the live FAIL.

---

## Slide 2 — Since last week

**On screen:** You have a pool. Now protect shared state.

**Explain simply:**
- **Worker pool + WaitGroup** — keep that model. WaitGroup joins workers. Locking data is today’s job.  
- **Week 10 previewed `-race`**. Today we complete the loop: red → mutex → green.  
- **Create stays sync.** Import may use a pool. The **students map must stay locked**.

**Ask:** “If Import has 4 workers calling Create, what protects the map?” → Mutex (already in the starter repo; today we name it and prove it).

**Steps:**
1. Cold-call: “What did WaitGroup do in the pool?” → join workers before closing results.  
2. Ask the map question above.  
3. If a pool PR still writes the map with no lock, mark it for the mutex pass today.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 12 works, you can…

**Contract with the class (read aloud):**
1. Protect a shared counter/map with **`sync.Mutex`**, and **name** **`RWMutex`**.  
2. Use **WaitGroup as a join**.  
3. Pass **`c.Request.Context()`** into repository signatures.  
4. Demo a **timeout** with `context.WithTimeout`.  
5. Sketch **graceful shutdown** with `signal.NotifyContext`.  
6. Get **`go test -race` green** on the lab.

**Say:** The lab gate is the red → mutex → green loop. Context signatures are the SMS diff.

**Steps:**
1. Read the six outcomes.  
2. Point at the board line: race red → mutex → green.  
3. Tell them `-race` needs a C compiler (`build-essential` on Ubuntu).

---

## Slide 4 — Software engineering frame

**On screen:** Shared memory needs a rule.  
*Channels coordinate work. Mutexes protect data. Context cancels work.*

**Explain simply:**

| Tool | Job |
| --- | --- |
| Channel | Hand work between goroutines |
| Mutex | One goroutine at a time touches this memory |
| Context | “Stop / deadline / canceled” flowing down the stack |

**SMS this week:** lock the in-memory map; add `context.Context` to repo method signatures (body may ignore `ctx` until Postgres in week 14).  
**Homework:** README shows `go test -race ./...`.

**Steps:**
1. Teach the three-row table.  
2. Kitchen line you can reuse all day: channel = tickets to cooks; mutex = one person in the spice cabinet; context = “service ends in 2 minutes.”  
3. Preview: race-lab first, SMS wiring second.

---

## Slide 5 — Data race

**On screen:** Two goroutines, `n++`, no sync.

**Explain simply:**
- A **data race** = two goroutines access the same variable at the same time, at least one writes, with **no** synchronization.  
- It may look fine on a laptop and fail later. That is undefined behavior.  
- **`go test -race`** instruments the binary and reports races. It needs **cgo + gcc**.  
- Analogy: two people edit the same spreadsheet cell with no lock.

**Live cue:** Promise a real DATA RACE report on the projector (slides 13–14).

**Steps:**
1. Read the two `go func() { n++ }()` lines.  
2. Ask: “Will `n` always be 2?” → You cannot count on it.  
3. Say: “We will make `-race` print the bug, then we lock `n++`.”  
4. If a student already sees `cgo: C compiler "gcc" not found`, fix with `sudo apt-get install -y build-essential`.

---

## Slide 6 — Mutex

**On screen:** `Lock` / `Unlock` around `n++`.

**Explain simply:**
- **`mu.Lock()`** — this goroutine owns the data now. Others wait.  
- **`mu.Unlock()`** — done. Prefer **`defer mu.Unlock()`** right after Lock so early return still unlocks.  
- Hold locks **short**. Keep HTTP and disk work outside the lock.  
- One mutex **owns** one piece of data (the students map). Say that ownership out loud.

**Common mix-up:** “I used WaitGroup, so the increment is safe.” WaitGroup waits for finish. The mutex serializes the increment.

**Live cue:** Later you change `UnsafeAdd` → `SafeAdd` by wrapping `n++`.

**Steps:**
1. Write Lock / `n++` / Unlock on the board.  
2. Rewrite it with `defer mu.Unlock()`.  
3. Point at `counter.SafeAdd` in the race-lab starter.  
4. Ask: “Which mutex protects `students`?” → `r.mu` on the repository.

---

## Slide 7 — RWMutex

**On screen:** `RLock` for readers, `Lock` for writers.

**Explain simply (light depth):**
- **RWMutex** allows **many readers at once**, or **one writer**.  
- It helps when reads dominate and each critical section is tiny (many GetByID, rare Create).  
- **SMS starter uses plain `Mutex`.** That is enough this week. Students should be able to **say** what RWMutex is for.  
- If the API only ever wrote, RWMutex adds little: writers still go one at a time.

**Ask:** “If we only Create, does RWMutex help?” → Writers still exclusive; plain Mutex is the honest default.

**Steps:**
1. Show `RLock` / `RUnlock` vs `Lock` / `Unlock`.  
2. Say: “Name it. Do not rewrite SMS to RWMutex today.”  
3. Move on in under three minutes.

---

## Slide 8 — WaitGroup (join, not lock)

**On screen:** `Add` / `Done` / `Wait`.

**Explain simply:**
- **WaitGroup** answers: “Have all N workers finished?”  
- Week 11 used it before `close(results)`.  
- `n++` still needs a mutex (or a single owner goroutine). WaitGroup only joins.

**Quiz (say aloud):**
1. Mutex vs WaitGroup? → Mutex protects data. WaitGroup joins goroutines.  
2. Can you need both? → Yes. Pool workers join with WaitGroup; shared counter or map still needs a lock.

**Steps:**
1. Read `Add` / `Done` / `Wait`.  
2. Run the two quiz questions.  
3. If someone says WaitGroup “fixes the race,” walk them to `UnsafeAdd`: it already WaitGroups, and `-race` still fails.

---

## Slide 9 — context

**On screen:** `WithTimeout`, `select` on `ctx.Done()`.

**Explain simply:**
- **Context** carries deadlines and cancellation down the call stack.  
- **`WithTimeout(parent, 2s)`** — work should finish or stop within 2 seconds.  
- Always **`defer cancel()`** when **you** create a derived context (releases the timer).  
- Convention: **`ctx` is the first parameter**.  
- After Done, **`ctx.Err()`** is usually `context.DeadlineExceeded` or `context.Canceled`.

**Analogy:** A meeting timer. When it rings, people stop.

**Say:** One timeout demo later is enough. Today is WithTimeout + Done, not every Context API.

**Steps:**
1. Read the five-line sketch on the slide.  
2. Circle `defer cancel()`.  
3. Circle `<-ctx.Done()`.  
4. Say: “The timeout demo endpoint uses this same select.”

---

## Slide 10 — Gin: `c.Request.Context()`

**On screen:** Handler passes request context into `repo.GetByID(ctx, id)`.

**Explain simply:**
- Every HTTP request has a context. Gin exposes it as **`c.Request.Context()`**.  
- Client disconnect or server shutdown cancels that context.  
- Handlers pass it down so lower layers can stop early — especially once DB calls arrive in week 14.  
- **This week:** the repository may still `_ = ctx`. Changing the **signature now** is the spiral move.  
- Use the request’s own context for request work.

**Say:** “Signature first. Real cancel-on-query comes with Postgres.”

**Steps:**
1. Open `internal/handlers/student.go` on the projector.  
2. Point at `h.repo.GetByID(c.Request.Context(), id)` (and Create/List the same way).  
3. Say: “Do not start a fresh Background context in the handler for this request.”

---

## Slide 11 — SMS milestone

**On screen:** `Create(ctx context.Context, …)` + mutex + `_ = ctx`.

**Explain simply — the week-12 SMS diff:**
1. **Map stays locked** with `mu.Lock()` / `Unlock`.  
2. **Every repo method takes `ctx` first.**  
3. **Handlers pass `c.Request.Context()`.**  
4. **Timeout demo** shows slow work respecting a deadline (`GET /api/demo/slow`).

**Honest note:** Ignoring `ctx` until Postgres is OK when the signature and handler wiring are correct. An in-memory map assignment does not cancel mid-write.

**Steps:**
1. Open `internal/repository/student_repository.go`.  
2. Point at `r.mu.Lock()`, `defer r.mu.Unlock()`, and `_ = ctx`.  
3. Say: “The mutex was quiet infrastructure earlier. Today we teach it, and `ctx` is the new signature.”  
4. Preview `GET /api/demo/slow` for the live block.

---

## Slide 12 — Graceful shutdown sketch

**On screen:** `signal.NotifyContext` → `ListenAndServe` in a goroutine → `Shutdown`.

**Explain simply:**
1. Server runs in a **goroutine**.  
2. Main waits for **Ctrl+C / SIGTERM** (`<-ctx.Done()`).  
3. **`Shutdown`** stops accepting new connections and waits (with a timeout) for in-flight requests.  
4. Logs in the starter: `shutting down` then `bye`.

**Say:** This is a sketch. Enough to read `cmd/server/main.go`. Production orchestration is later.

**Steps:**
1. Open `starter/backend/cmd/server/main.go`.  
2. Trace: `go ListenAndServe` → wait on signal context → `Shutdown` with 5s timeout.  
3. If time is short, walk the file and skip live Ctrl+C (slide 16).

---

## Slide 13 — Lab overview

**On screen:** `race-lab` commands — FAIL then PASS.

**Explain simply:**  
The lab loop is: run `-race` on the counter, see the report, lock with Mutex, run again until green. Start in `race-lab/`. SMS backend comes after.

**Environment:** Without gcc, students see `cgo: C compiler "gcc" not found`. Fix: `sudo apt-get install -y build-essential`. Also keep `CGO_ENABLED=1`.

**Default starter:** `TestUnsafeAddDocumentsRace` is **skipped**, so `go test -race ./...` stays green until you enable the fail-first demo.

**Steps:**
1. Write the commands on the board:

```bash
cd docs/week-12-day-01/starter/race-lab
CGO_ENABLED=1 go test -race ./counter/
# enable the unsafe test or call UnsafeAdd to show FAIL
# Mutex is already in SafeAdd — students read and explain it
CGO_ENABLED=1 go test -race ./...
```

2. Point at folders: `counter/` then `store/` then `../backend`.  
3. Tell them the first personal action is: see FAIL once, then PASS with Mutex.

---

## Slide 14 — Live demo: `-race`

**On screen:** Show the FAIL, then the fix.

**Explain simply:**  
The projector must show a real **DATA RACE** once. Then SafeAdd (mutex around `n++`) makes the same package pass. Same bug class as concurrent map writes.

**Steps (do this live — keep it on the projector):**
1. `cd docs/week-12-day-01/starter/race-lab`  
2. Show FAIL. Easiest path: in `counter/counter_test.go`, comment out `t.Skip(...)` in `TestUnsafeAddDocumentsRace`, then:

```bash
CGO_ENABLED=1 go test -race -run TestUnsafeAddDocumentsRace ./counter/
```

3. Point at **DATA RACE** in the output. Say: “`-race` found it before production did.”  
4. Restore `t.Skip` (or leave students to do that). Run the safe path:

```bash
CGO_ENABLED=1 go test -race ./counter/
```

5. Open `counter.go`. Point: `UnsafeAdd` does `n++` with only a WaitGroup; `SafeAdd` wraps `n++` in `mu.Lock()`.  
6. Optional second FAIL: unskip `TestUnsafeSetDocumentsRace` in `store/` — concurrent map writes.

**After:** Put `t.Skip` back if you want the default suite green for the room.

---

## Slide 15 — Live demo: context timeout

**On screen:** `GET /api/demo/slow?ms=3000` with 1s server timeout.

**Explain simply:**  
The route wraps the request with `context.WithTimeout(..., 1*time.Second)`. The handler `select`s on `ctx.Done()` vs a timer. Under 1s → OK. Over 1s → 504 and a canceled/deadline message.

**Steps:**
1. `cd docs/week-12-day-01/starter/backend && go run ./cmd/server`  
2. Under timeout:

```bash
curl -s 'localhost:8080/api/demo/slow?ms=200'
```

Expect `{"ok":true,"slept_ms":200}` (field order may vary).  
3. Over timeout:

```bash
curl -s 'localhost:8080/api/demo/slow?ms=3000'
```

Expect HTTP 504 JSON: `"canceled or deadline exceeded"`.  
4. Open `internal/handlers/demo.go` and point at the `select`.  
5. Open `main.go` and point at the 1s wrap on `/api/demo/slow`.

---

## Slide 16 — Live demo: shutdown (optional)

**On screen:** Ctrl+C → shutting down → clean exit.

**Explain simply:**  
Ctrl+C cancels the signal context. Main logs `shutting down`, calls `Shutdown`, then logs `bye`. Cut this if the race lab still needs airtime. Students can read `main.go` for homework.

**Steps (only if time):**
1. Leave the server from slide 15 running, or start `go run ./cmd/server`.  
2. Press **Ctrl+C** in the server terminal.  
3. Expect logs: `shutting down` → `bye`.  
4. If shutdown hangs, shorten demo sleeps; the starter already caps `Shutdown` at 5 seconds.

---

## Slide 17 — Pitfalls

**On screen:** Common week-12 bugs.

**Explain simply:** These five bugs show up in lab. Quiz them, then give the fix. The first one is the WaitGroup trap.

**Explain each with a fix:**

| Bug | Why it hurts | Fix |
| --- | --- | --- |
| WaitGroup without mutex | Shared increment still races | Lock the data |
| Forgot Unlock | Next locker waits forever (deadlock) | `defer mu.Unlock()` right after Lock |
| Derived context with no `defer cancel()` | Timer stays around; lifetime is unclear | Always cancel what you create |
| Ignore `ctx.Done()` | Work keeps running after the client left | `select` on Done / check `ctx.Err()` |
| `-race` will not run | gcc missing or CGO off | `build-essential` + `CGO_ENABLED=1` |

**Ask:** “Does WaitGroup stop a data race?” → **No.**

**Steps:**
1. Quiz the five rows aloud.  
2. Spend extra time on row 1 — that is the week-12 trap.  
3. If a laptop cannot run `-race`, fix gcc before that student starts the lab.

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

**Explain simply:** Lab is done when `-race` is green, Mutex vs WaitGroup is clear, and SMS handlers pass request context. Shutdown stays optional.

**Gate checklist (also on the lab sheet):**
- [ ] Saw DATA RACE on the unsafe counter  
- [ ] Fixed with Mutex  
- [ ] `go test -race ./...` green on race-lab  
- [ ] Can explain Mutex vs WaitGroup vs channel  
- [ ] Can say what RWMutex is for  
- [ ] Repo methods take `context.Context`; handlers pass `c.Request.Context()`  
- [ ] Timeout demo works (or sketched)  
- [ ] Optional: graceful shutdown in `main`  

**Steps for students:**
1. `cd docs/week-12-day-01/starter/race-lab`  
2. Enable the unsafe test once; run `-race`; read the report.  
3. Restore skip / use `SafeAdd`; `CGO_ENABLED=1 go test -race ./...`  
4. Then open SMS: confirm mutex + `ctx` on repo methods + request context in handlers.

**Instructor walk:** Reject “I added WaitGroup so the race is fixed.” Ask them to show the Mutex.

---

## Slide 19 — Homework

**On screen:** PR with `-race` in the README.

**Explain simply — required:**
1. README documents `go test -race ./...`.  
2. Shared maps stay locked. Repository methods take `context.Context`. Handlers pass `c.Request.Context()`.  
3. PR text: what `-race` reported, and what made it green.  
4. Optional: screenshot of a green `-race` run.

**Steps for students:**
1. Paste the test command into README.  
2. Grep handlers for `c.Request.Context()`.  
3. Write the red → green story in the PR (two or three sentences).  
4. `gofmt` and run `-race` once more before push.

---

## Slide 20 — Next session

**On screen:** Week 13 — testing and code quality.

**Explain simply:**
- Next week is the deep testing week: table-driven tests, `httptest`, fakes, CI.  
- Bring the habit of green `-race`.  
- CI YAML waits until week 13.

**Say:** Teaser only. Do not open GitHub Actions today.

**Steps:**
1. Name three week-13 words: table-driven, httptest, fake.  
2. Remind: `-race` stays in the test command.  
3. Move to vocabulary.

---

## Slide 21 — Words to keep

**On screen:** Mutex · WaitGroup · context · `-race`.

**Explain simply:** These four words should be easy to say next week. Keep the quiz light and oral.

**Oral quiz (cold-call):**
1. **Mutex** — exclusive access to shared memory.  
2. **WaitGroup** — join N goroutines; it is a join.  
3. **context** — cancel / deadline flowing down the stack.  
4. **`-race`** — detector for concurrent unsynchronized access.

**Steps:**
1. Cold-call four students, one word each.  
2. If WaitGroup is described as a lock, repeat slide 8.  
3. Repeat the four words once as a class.

---

## Slide 22 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-12-day-01/starter/
  race-lab/                 # red → mutex → green  ← start here
  backend/
    internal/repository/    # Mutex + context.Context params
    cmd/server/main.go      # graceful shutdown sketch
    internal/handlers/      # c.Request.Context() + timeout demo
```

**Say:** Lab first (`race-lab`). SMS wiring second. Get `-race` green before a long Gin tour.

**Steps:**
1. Open `starter/` once on the projector.  
2. Point at `race-lab/` as the first command.  
3. Point at `student_repository.go` and `main.go` as the SMS files.

---

## Slide 23 — Honest limits

**On screen:** What this week is not.

**Say clearly, then name the later week:**
- Postgres / real query cancel → week 14.  
- Deep testing / CI → week 13.  
- Mutex is the right first tool for a shared map. A channel-owner design is a later conversation.  
- Production-hardening every edge case waits. Today is the rule + the detector.

**Steps:**
1. Read the four bullets.  
2. If someone wants to rewrite SMS as an actor model: “Mutex first. We can discuss owner-goroutines after `-race` is green.”  
3. Keep lab time on race-lab.

---

## Slide 24 — Safety

**On screen:** Cap timeouts; no secrets; gofmt; no binaries in git.

**Say (simple):** Keep demo sleeps short, keep fixtures fake, format the code, and leave binaries out of git.

**Three rules:**
1. Demo sleeps stay bounded (`?ms=` is already capped under 30s; keep class demos to a few seconds).  
2. Fixtures use example emails. No secrets in the repo.  
3. `gofmt` before the PR. Do not commit `server` binaries.

**Steps:**
1. Show the timeout demo uses 200 ms and 3000 ms, not an infinite sleep.  
2. Remind `gofmt -w .`.  
3. Check `.gitignore` still ignores the built server.

---

## Slide 25 — Review bar

**On screen:** Instructor merges when…

**Explain simply — merge when:**
1. `-race` is documented and green (or clear lab evidence).  
2. Shared maps are locked.  
3. Repo signatures take context; handlers pass request context.  
4. Create / list / import still behave.

**Say:** Look for a real Mutex on shared data. Look for `c.Request.Context()` in handlers. Background context in every handler is the wrong habit.

**Steps:**
1. Use this list when you open PRs after class.  
2. First look: README has `go test -race ./...`.  
3. Second look: map lock + context signatures + Create still works.

---

## Slide 26 — Questions

**On screen:** Questions.

**Say (simple):** Take a few questions, then sit down at race-lab. First action is FAIL on purpose, then PASS with a Mutex.

**Steps:**
1. First lab action: make `-race` fail once on purpose, then make it pass with a Mutex.  
2. `CGO_ENABLED=1 go test -race ./...` in `race-lab`.  
3. Confirm SMS handlers pass `c.Request.Context()`.  
4. Optional: timeout curl pair, then Ctrl+C shutdown.

**Do:** Put the fail-once command on the board before you dismiss to laptops.

---

## Appendix A — Demo cheat sheet (instructor)

### Race lab

```bash
cd docs/week-12-day-01/starter/race-lab

# Default suite (unsafe tests skipped) — should already be green
CGO_ENABLED=1 go test -race ./...

# Projector FAIL: comment out t.Skip in TestUnsafeAddDocumentsRace, then:
CGO_ENABLED=1 go test -race -run TestUnsafeAddDocumentsRace ./counter/

# After SafeAdd / skip restored:
CGO_ENABLED=1 go test -race ./counter/

# Optional map race:
# unskip TestUnsafeSetDocumentsRace in store/store_test.go
```

Needs `gcc` (`sudo apt-get install -y build-essential` on Ubuntu).

### Timeout demo

```bash
cd docs/week-12-day-01/starter/backend
go run ./cmd/server
curl -s 'localhost:8080/api/demo/slow?ms=200'     # 200 OK
curl -s 'localhost:8080/api/demo/slow?ms=3000'    # 504 canceled / deadline
```

### Shutdown

Ctrl+C in the server terminal → logs `shutting down` then `bye`.

### Files to open (max three)

1. `race-lab/counter/counter.go` — UnsafeAdd vs SafeAdd  
2. `backend/internal/repository/student_repository.go` — Mutex + `_ = ctx`  
3. `backend/internal/handlers/demo.go` or `cmd/server/main.go` — timeout / shutdown

### One analogy to reuse all day

**Kitchen:** channel = pass tickets to cooks (work). Mutex = only one person in the spice cabinet (shared data). Context = “service ends in 2 minutes — stop cooking.” `-race` = inspector who catches two cooks grabbing the same jar.

---

## Appendix B — Student day checklist (print / share)

1. [ ] `gcc` works; `CGO_ENABLED=1 go test -race` runs  
2. [ ] I saw DATA RACE on the unsafe counter  
3. [ ] I can point at the Mutex in `SafeAdd`  
4. [ ] `CGO_ENABLED=1 go test -race ./...` is green on race-lab  
5. [ ] I can explain Mutex vs WaitGroup vs channel  
6. [ ] I can say what RWMutex is for  
7. [ ] Repo methods take `context.Context`  
8. [ ] Handlers pass `c.Request.Context()`  
9. [ ] Timeout demo: `ms=200` OK, `ms=3000` canceled (or sketched)  
10. [ ] Optional: Ctrl+C prints shutting down / bye  
11. [ ] Homework: README documents `-race`; PR explains red → green  

---

## Appendix C — Q&A

**Q: We already had a mutex in week 8/9 — why week 12?**  
A: Earlier it was quiet infrastructure. Today we **teach** it, prove it with `-race`, and add **context** + shutdown.

**Q: Why ignore `ctx` in the repository?**  
A: An in-memory map cannot meaningfully cancel mid-assignment. The signature prepares for the DB. Handlers learn the habit now.

**Q: Can we use a channel instead of a mutex for the map?**  
A: A single owner goroutine can work. Mutex is the right first tool for a shared map. Keep SMS on Mutex today.

**Q: `-race` is slow — should we always use it in this course?**  
A: Yes for local test and CI in this course. It is a correctness tool. Production deploy binaries stay uninstrumented unless you choose otherwise.

**Q: `-race` says it needs cgo / gcc.**  
A: Install a C compiler (`build-essential` on Ubuntu) and run with `CGO_ENABLED=1`.

**Q: We added WaitGroup and `-race` is still red.**  
A: WaitGroup joins. Put `Lock` / `defer Unlock` around the shared write.

**Q: The timeout curl never cancels.**  
A: The handler must `select` on `ctx.Done()`. Confirm you hit `/api/demo/slow` and that `main` wraps a 1s timeout.

**Q: Why did the server hang on Ctrl+C?**  
A: An in-flight handler ignored cancel. Keep demo sleeps short; `Shutdown` already has a 5s timeout.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Data race + Mutex (slides 5–6) | RWMutex beyond naming |
| WaitGroup is a join (slide 8) | Long Context API tour |
| Live DATA RACE → green (slide 14) | Graceful shutdown live |
| Request context on handlers (slide 10) | Deep `main.go` rewrite in class |
| Lab red → mutex → green | Second map-race demo |

Never skip: **DATA RACE on the projector** + **mutex makes `-race` green**. Shutdown can stay a read of `main.go`.

---

*Teaching aid for Week 12 Day 1 presentation — use beside the slides, not instead of them.*
