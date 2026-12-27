# Week 10, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-10-day-01.html` (26 slides)  
**Theme:** Goroutines, scheduler sketch, leaks, `-race` preview. Create stays sync.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–2 | Week 9 check |
| Outcomes + frame | 3–4 | No naked `go` in handlers |
| Core ideas | 5–9 | Concurrency, `go f()`, GMP, leaks, HTTP |
| Race preview | 10–11 | Broken counter + `go test -race` |
| Kata + milestone | 12–13 | Fan-out validation; SMS stays sync |
| Live | 14–16 | 10k goroutines, `-race` red, fan-out |
| Lab + close | 17–26 | Anti-pattern, gate, homework, Q&A |

**One sentence for the day:** `go f()` starts concurrent work — SMS Create still waits for the result, and you must **see** a data race before you “optimize.”

**Class flow (big steps for the day)**

1. Confirm week-9 `ErrNotFound` → 404 and slog still work.  
2. Write on the board: **no naked `go` in handlers**.  
3. Name concurrency vs parallelism; run a tiny `go say` demo.  
4. Sketch GMP at poster level (many Gs, few Ms).  
5. Show a leaking goroutine; plant cancel as a later idea.  
6. Preview a data race. Run `go test -race` and **leave it red**.  
7. Fan-out three validations as a kata — do not force it into SMS.  
8. Lab: students run `-race` themselves. Create stays sync.  
9. Homework quiz. Channels wait until week 11. Mutex fix waits until week 12.

---

## Slide 1 — Title

**On screen:** Week 10, Day 1 — Goroutines and the scheduler — concurrency is not a free lunch in HTTP handlers.

**Say (simple):**  
Week 9 mapped errors. Today we start concurrent work with `go f()`. We also see why a handler must **not** fire-and-forget Create. Channels are next week.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **`go f()` · race red · Create stays sync**.  
3. Tell them the lab is a kata in `goroutine-lab/`, separate from the product path.

**Do:** Before class, confirm the race lab is red and fan-out tests are green:

```bash
cd docs/week-10-day-01/starter/goroutine-lab
go test -race ./counter/    # expect DATA RACE
go test ./validate/         # expect PASS
```

Confirm SMS starter still does sync Create.

---

## Slide 2 — Since last week

**On screen:** Errors mapped. Logs structured. Still one request, one stack.

**Explain simply:**
- Missing student → 404 via `ErrNotFound`. No panics in handlers.  
- Today we start concurrent work — and we **see a race** before we “optimize” SMS.  
- Channels / worker pools wait until **week 11**. Mutex deep-dive is **week 12**.

**Ask:** “What is a goroutine?” Guesses are OK. We name it today.

**Steps:**
1. Spot-check one volunteer: missing id → 404 + health green.  
2. Ask: “Did anyone put `go` inside Create already?” If yes, undo before continuing.  
3. Do **not** teach WaitGroup deeply today.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 10 works, you can…

**Contract with the class (read aloud):**
1. Say concurrency vs parallelism in one sentence each.  
2. Start work with `go f()` and explain it is not a thread API.  
3. Sketch GMP (Goroutine / Machine / Processor) at poster level.  
4. Spot a leaking goroutine and why handlers must not fire-and-forget.  
5. Run `go test -race` on a broken counter and see **red**.

**Say:** Safer lab is fan-out of three validations. The race **fix** is week 12. Today they must **see** the race.

**Steps:**
1. Read the five outcomes.  
2. Point at outcome 5: seeing red is a pass. Fixing with a mutex is not today’s grade.

---

## Slide 4 — Software engineering frame

**On screen:** Concurrency is a product decision.

**Explain:**
- SMS Create does **not** need a goroutine.  
- Reach for concurrency when latency or fan-out earns it — **after** you can prove safety.  
- Async log-after-create is tempting — and races the map (week 12).  
- Prefer a clear sync path today; add concurrent validation as a **kata**.  
- Never `go` work in a handler with no cancel, no wait, and no error path.

**Board line:** *No naked `go` in handlers.*

**Steps:**
1. Write that line large and leave it up all day.  
2. Say: Create returns 201 only after the student exists. The client needs that outcome on **this** request.

---

## Slide 5 — Concurrency vs parallelism

**On screen:** Two words. Do not mix them.

| Word | Plain English |
| --- | --- |
| **Concurrency** | Many tasks in progress — structure. One CPU can still interleave them. |
| **Parallelism** | Many tasks at the same instant — needs multiple cores / Ps. |

**Explain simply:**
- Go gives you **concurrency** tools (`go`, later channels).  
- Parallelism is what the **scheduler** may do when cores are free.  
- Keep it short. Rob Pike energy: one sentence each.

**Steps:**
1. Read both cards.  
2. Ask the room to repeat one sentence each.  
3. Correct: “running in parallel” when they mean “started with `go`.”

---

## Slide 6 — Goroutines

**On screen:** `go f()` — cheap concurrent function call.

```go
go say("world")
say("hello") // may print in either order

func say(s string) {
    for i := 0; i < 3; i++ {
        fmt.Println(s, i)
    }
}
```

**Explain:**
- `go` starts a cheap concurrent call. It is **not** “new OS thread per `go`.”  
- The runtime multiplexes many goroutines onto a few threads.  
- `go f()` **returns immediately**. You do not wait unless you arrange it.  
- Print order is **nondeterministic**. Say so before you run it.

**Steps:**
1. Live a tiny `go say` example (or narrate the slide and promise the 10k demo later).  
2. Run twice. Point at shuffled order.  
3. Ask: “Did `go say("world")` wait?” → no.

---

## Slide 7 — Scheduler · GMP poster

**On screen:** Enough picture for interviews and fear.

- **G** — goroutine (your `go f()`).  
- **M** — OS thread (machine).  
- **P** — logical processor (scheduling context; ~`GOMAXPROCS`).  
- Runnable Gs wait on queues; Ms run Gs using Ps.  
- Do not memorize source — remember: **many Gs, few Ms**.

**Explain simply:** You do not need the runtime source. You need the poster: lots of goroutines, few OS threads, processors as the seats those threads sit in.

**Steps:**
1. Draw three letters on the board: G, M, P.  
2. One poster diagram. No work-stealing deep dive.  
3. If time is short, keep only: many Gs, few Ms.

---

## Slide 8 — Leaks

**On screen:** A goroutine that never ends still costs.

```go
go func() {
    for {
        // blocked forever on a channel / sleep loop
    }
}()
// request finished — G still alive → leak
```

**Explain:**
- A finished HTTP request does **not** automatically kill a goroutine you started.  
- Leaks grow memory and scheduler work under load.  
- Week 11/12: channels + context cancel as **exit ramps**.  
- Plant cancel. **Do not implement `select` today.**

**Steps:**
1. Read the snippet. Ask: “After the handler returns, is this G gone?” → no.  
2. Say: “Later we will give background work a way to stop.”  
3. Move on. No context API live code.

---

## Slide 9 — HTTP handlers

**On screen:** Do not `go` without a plan.

```go
func (h *StudentHandler) Create(c *gin.Context) {
    // BAD: go h.repo.Create(req)  // race, no error to client, may leak
    s := h.repo.Create(req)       // GOOD for SMS today
    c.JSON(201, s)
}
```

**Explain:**
- The client needs the outcome **on this request**.  
- Background work needs: ownership, cancellation, and error reporting.  
- Show the anti-pattern, then **delete** it. Leave the sync path.

**Steps:**
1. Open the week-10 starter `internal/handlers/student.go` Create method.  
2. Confirm it is still `s := h.repo.Create(req)` then 201.  
3. Say: this is the course rule for SMS this week.

---

## Slide 10 — Data race · preview

**On screen:** Two goroutines, one counter, no lock.

```go
var n int
var wg sync.WaitGroup
for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() { defer wg.Done(); n++ }()
}
wg.Wait()
fmt.Println(n) // often < 1000
```

**Explain simply:**
- `n++` is read, add, write. Two goroutines can interleave and **lose** increments.  
- `go test -race` will scream. Fix with mutex is **week 12**.  
- WaitGroup is **glue** only today — deep teaching is week 12.  
- Today: feel the bug. Do **not** ship “async create” into SMS yet.

**Steps:**
1. Read the loop. Ask: “Should `n` always be 1000?” → only with sync.  
2. Point at the starter: `counter.UnsafeAdd` does this on purpose.  
3. Promise: we will run the detector next.

---

## Slide 11 — go test -race

**On screen:** The detector is your friend.

```bash
go test -race ./...
# WARNING: DATA RACE
# Write at ... Read at ...
```

**Explain:**
- The lab **starts red on purpose**.  
- Homework optional: race on an unlocked global map — document it; fix next (week 12).  
- Students must run `-race` themselves in lab.

**Steps:**
1. Tell them you will run this live after the 10k demo.  
2. If Go is too old, `go version` — need a modern toolchain (course uses 1.22+).  
3. Do not “quickly add a mutex” on the projector to make the test green.

---

## Slide 12 — Safer lab

**On screen:** Fan-out three validations.

```go
// email / course / phone checks in parallel
// collect errors, then respond
// discuss: is this overkill for SMS create?
```

**Explain:**
- Independent checks can fan out (starter: name, email, course).  
- SMS fields are tiny — **sync validation is usually enough**.  
- Learn the pattern. Do not force it into every handler.

**Steps:**
1. Open `starter/goroutine-lab/validate/validate.go`.  
2. Show `ValidateStudentSync` vs `ValidateStudentConcurrent`.  
3. Ask: “Would you put this inside SMS Create today?” → usually no; the kata is for learning.

---

## Slide 13 — SMS milestone

**On screen:** Practical, not theatre.

**Explain:**
- Keep create/list **sync and correct**.  
- Optional later: timeout-friendly slow path / dashboard aggregation.  
- Or: async log **only after** you have seen the race you will fix in week 12.  
- No channels API design this week.

**Say:** Do **not** merge fire-and-forget creates.

**Steps:**
1. Repeat the board line: Create stays sync.  
2. If a student wants “faster,” ask them to show `-race` first — then wait for week 12.

---

## Slide 14 — Live demo: 10k goroutines

**On screen:** Printing is fine · shared counter is not.

```go
for i := 0; i < 10_000; i++ {
    go func(i int) { fmt.Println(i) }(i)
}
// vs incrementing one int from many Gs → race
```

**Explain simply:**  
Many goroutines can print at once. That is noisy, but each print is independent. Incrementing **one shared counter** from many goroutines is a data race. Pass `i` into the function so each goroutine sees the right loop value.

**Steps:**
1. Run a small program (or a throwaway `main`) that prints from many goroutines.  
2. **Capture `i` correctly:** `go func(i int){ ... }(i)`. Mention the loop-variable bug.  
3. Cap the demo — **10k is enough**. Do not lock the projector with a bigger loop.  
4. Then say: printing is noisy but independent. Incrementing **one** shared `int` is the race. Switch to the race test.

Keep this under 5 minutes. Order out of order is expected.

---

## Slide 15 — Live demo: `-race`

**On screen:** Red is a lesson.

```bash
cd goroutine-lab
go test -race ./...
# DATA RACE on counter_test.go
```

**Explain simply:**  
`go test -race` watches overlapping reads and writes. Red is the lesson. We observe the bug today. Mutex is week 12.

**Do this live. Do not skip. Leave it red in class.**

**Steps:**
1. Projector:

```bash
cd docs/week-10-day-01/starter/goroutine-lab
go test -race ./counter/
```

2. Find **WARNING: DATA RACE** — Write at / Read at.  
3. Read `t.Logf` — the count is often **less than 1000**.  
4. Say aloud: **mutex fix is week 12**.  
5. Tell students: you will run this yourselves in lab.

If `-race` is unavailable: fix the toolchain; do not skip the lesson.

---

## Slide 16 — Live demo: Fan-out

**On screen:** Three checks, one result.

```go
errs := ValidateStudentConcurrent(req)
// non-nil errs → 400 with joined messages
// compare timing vs ValidateStudentSync (optional)
```

**Explain simply:**  
Three independent checks can run at the same time. Collect every error, then answer. For SMS-sized fields, sync is usually enough — this kata teaches the pattern.

**Steps:**
1. Walk `ValidateStudentConcurrent` in the starter (do not rewrite it from scratch).  
2. Run:

```bash
cd docs/week-10-day-01/starter/goroutine-lab
go test ./validate/ -v
```

3. Show `TestValidateStudentConcurrentCollects` — bad input collects multiple errors.  
4. Compare: sync would also work for SMS-sized fields. The pattern is the lesson.  
5. If a fan-out test hangs: they forgot to signal done or closed the wrong channel — follow the starter.

**Note for you:** the starter uses a buffered error channel + WaitGroup. You may mention the channel as “a pipe to collect errors” **without** a channels lecture. Full channels are week 11.

---

## Slide 17 — Anti-pattern

**On screen:** Naked `go` in Create.

**Explain simply:**  
If Create starts `go` and returns 201, the client may hear success before the student exists — or never hear the failure. List/Get can race the map. The process can exit mid-work.

- Client gets 201 before work finishes — or never learns failure.  
- Map writes race with List/Get.  
- Process exit can kill work mid-flight.  
- Course rule this week: **no naked `go` in handlers**.

**Steps:**
1. Quiz them aloud: “May Create use `go` today?” Answer must be **no**.  
2. Ask a second student to give one reason (lost error / race / leak).  
3. If a PR already has it, require a revert before merge.

---

## Slide 18 — Lab · rest of class

**On screen:** Done when all of this is true.

**Explain simply:**  
Lab is green when you have seen goroutines run, seen `-race` red on the counter, run the fan-out tests, and left SMS Create synchronous.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] Ran 10k-goroutine print demo (or instructor live / equivalent)  
- [ ] `go test -race` shows **DATA RACE** on the counter lab  
- [ ] Fan-out validation runs; can explain sync vs concurrent tradeoff  
- [ ] SMS create path still sync; health green  
- [ ] Quiz answers started for homework  

**Steps for students:**

```bash
cd docs/week-10-day-01/starter/goroutine-lab
go test -race ./counter/
go test ./validate/
```

1. Tick the lab sheet as they go.  
2. **Do not** “fix” the counter with a mutex unless they already know it.  
3. Instructor walk: “May Create use go today?” → no. Health 200. Create still sync.

---

## Slide 19 — Homework

**On screen:** Quiz + optional race note.

**Explain simply:**  
Homework is a short quiz. Optional: paste `-race` output if a global map can race. Do not require a mutex fix this week.

**Required quiz (`homework.md`) — short answers:**
1. Concurrency vs parallelism — one sentence each.  
2. What does `go f()` do? Does it wait for `f` to finish?  
3. Why must HTTP handlers not use a naked `go` for Create?  
4. Name G, M, and P in the Go scheduler poster.  
5. What command detects data races in tests?

**Optional:** If their in-memory store used a global map without a mutex under concurrent tests, capture `-race` output in the PR. **Do not require a mutex fix** unless they already know it — week 12.

**Steps:**
1. Open the homework sheet. Due date if you use the blank.  
2. PR description or `quiz.md` is fine.  
3. Marking: clear quiz; no naked `go` sneaked into Create.

---

## Slide 20 — Next session

**On screen:** Week 11 — channels, pipelines, worker pool.

**Explain:**
- Unbuffered vs buffered; `select`; range/close.  
- Worker pool as the pattern to remember.  
- Bring race literacy and respect for naked `go`.  
- **No channel deep dive today.**

**Steps:**
1. One minute preview.  
2. Tell them: week 11 assumes they saw `-race` red this week.

---

## Slide 21 — Words to keep

**On screen:** Goroutine · GMP · Data race · Leak.

**Explain simply:**  
These four words should be sayable next week without looking at the slides.

**Oral quiz (keep it light):**
- **Goroutine** — “What starts one?” → `go f()`; it does not wait  
- **GMP** — “G, M, P?” → goroutine, OS thread, processor  
- **Data race** — “How do we detect it in tests?” → `go test -race`  
- **Leak** — “When is a G a leak?” → it never exits after the request is done

**Steps:**
1. Four questions, two students each.  
2. Correct “goroutine = OS thread.”

---

## Slide 22 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-10-day-01/starter/
  goroutine-lab/          # race counter + fan-out validate
  backend/                # SMS still sync create/list
    cmd/server/main.go
    internal/...
```

**Say:** The kata is **separate** from the product path. Do not copy `go` from the lab into Create.

**Steps:**
1. Open both folders once on the projector.  
2. Point: race evidence lives in `goroutine-lab`; SMS `Create` stays as week 9.

---

## Slide 23 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not channels / worker pools (week 11).  
- Not mutex mastery (week 12) — we only **observe** races.  
- Not “make SMS faster with `go`” theatre.  
- Not a GOMAXPROCS tuning class.

**Steps:**
1. Keep the spiral honest.  
2. If someone wants mutex now: “week 12 — today red is the lesson.”

---

## Slide 24 — Safety

**On screen:** Still true under concurrency demos.

**Say (simple):**  
Concurrency demos do not relax the usual rules: no secrets in git, keep loops small enough for the projector, and do not commit binaries.

**Three rules:**
1. Do not commit secrets while experimenting.  
2. Cap demo loops — 10k prints is enough; avoid locking the room projector.  
3. `gofmt`; no binaries in git.

**Steps:**
1. Quick.  
2. If the 10k demo is still running when you need the room back: Ctrl+C and move on.

---

## Slide 25 — Review bar

**On screen:** Instructor merges when…

**Explain simply:**  
Merge needs a clear quiz, a still-sync Create, and SMS health green. A mutex is not required this week.

1. Quiz answers show clear concurrency vs parallelism  
2. No naked `go` merged into Create without discussion  
3. Race lab evidence (`-race` output) if they claim a race  
4. SMS health + create still green  

**Steps:**
1. Collect quiz PRs.  
2. **Reject** PRs that add naked `go` to Create “for speed.”  
3. Optional race evidence is welcome; a missing mutex is **not** a fail this week.

---

## Slide 26 — Questions

**On screen:** Questions.

**Say (simple):**  
Answer questions, then 10k demo, then `-race` red, then fan-out. Create stays sync the whole time.

**Steps:**
1. 10k (or tiny `go`) demo if not done.  
2. `-race` **red** — students run it themselves.  
3. Fan-out lab (`go test ./validate/`).  
4. Confirm SMS Create still sync + health green.  
5. Start quiz answers.

**Do:** Leave “no naked go in handlers” on the board while they work.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class — prove the lab is red then green
cd docs/week-10-day-01/starter/goroutine-lab
go version
go test -race ./counter/    # DATA RACE expected
go test ./validate/

# SMS still sync
cd ../backend
go run ./cmd/server
curl -s localhost:8080/health
# Create + list as in week 9 — no go in the handler

# Live -race again
cd ../goroutine-lab
go test -race ./counter/
```

**Tiny `go` sketch (throwaway, not SMS):**

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ { // keep small on the projector; 10k is the named demo
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Println(i)
		}(i)
	}
	wg.Wait()
}
```

**Files to open:**
1. `goroutine-lab/counter/counter.go` — intentional race  
2. `goroutine-lab/validate/validate.go` — sync vs concurrent  
3. `backend/internal/handlers/student.go` — Create still sync  

**Troubleshooting (room walk):**

| Symptom | Fix |
| --- | --- |
| `-race` not available | Go 1.22+; `go version` |
| No DATA RACE | Use the provided counter lab as-is; enough iterations |
| Fan-out hangs | Follow starter `ValidateStudentConcurrent` |
| Prints out of order | Expected — scheduling is nondeterministic |
| Create “async” flakes | Remove naked `go`; keep sync |
| Loop variable bug | `go func(i int){ ... }(i)` |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week-9 404 + slog still work  
2. [ ] Can say concurrency vs parallelism  
3. [ ] Ran many-goroutine print demo (or watched instructor live)  
4. [ ] Can explain: `go f()` does not wait  
5. [ ] `go test -race ./counter/` shows DATA RACE  
6. [ ] Did not “fix” with mutex yet (unless already known)  
7. [ ] `go test ./validate/` passes  
8. [ ] Can say when fan-out is overkill for SMS  
9. [ ] Create still synchronous (no naked `go`)  
10. [ ] Health 200  
11. [ ] Quiz answers started  

---

## Appendix C — Q&A

**Q: Is a goroutine the same as an OS thread?**  
A: No. Many goroutines share a few OS threads. Remember: many Gs, few Ms.

**Q: Does `go f()` wait until `f` finishes?**  
A: No. It returns immediately. You must wait on purpose (WaitGroup, channel, …).

**Q: Why is the counter test supposed to fail `-race`?**  
A: The lab is broken on purpose so you **see** the bug. Mutex is week 12.

**Q: Should we speed up Create with `go`?**  
A: No. The client needs the result on this request. Maps will race. Course rule: no naked `go` in handlers.

**Q: Must fan-out go into SMS this week?**  
A: No. It is a kata. Sync validation is usually enough for these fields.

**Q: Are we learning channels today?**  
A: No. Week 11. If the fan-out starter uses a channel to collect errors, treat it as a pipe — do not redesign the API.

**Q: What if prints appear in a weird order?**  
A: That is normal. Goroutine scheduling is nondeterministic.

**Q: Can we set GOMAXPROCS to make the demo faster?**  
A: Not this class. Tuning is out of scope.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Board rule: no naked `go` in Create | Deep GMP / work-stealing |
| Live `-race` red (slide 15) | 10k prints (use 20–100 if needed) |
| Students run `-race` themselves | Timing comparison sync vs concurrent |
| Create still sync + health | Mutex discussion beyond “week 12” |
| Fan-out tests green | Channel explanation inside the kata |

Never skip: **`-race` red**. Do not teach the mutex fix today.

---

*Teaching aid for Week 10 Day 1 presentation — use beside the slides, not instead of them.*
