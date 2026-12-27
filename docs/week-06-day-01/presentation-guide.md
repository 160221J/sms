# Week 6, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-06-day-01.html` (24 slides)  
**Theme:** Functions, methods, `defer`, extract handlers from `main`. Keep health green. No new product feature required.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Health check, outcomes, why refactor |
| Functions | 5–8 | Parts, pass by value, multi-return, `defer` |
| Methods | 9–12 | Receiver, `New…`, pointer preview, one generic |
| Live + wiring | 13–17 | Extract handlers, `FullName` + test, thin `main`, ignore `err` |
| Close + lab | 18–24 | Gate, homework, words, review bar, Q&A |

Clock from presenter notes:

| Clock | Block | Slides |
| --- | --- | --- |
| 0:00–0:15 | Health check from week 5 | 1–2 |
| 0:15–0:30 | Outcomes + why refactor | 3–4 |
| 0:30–1:10 | Function parts, value, multi-return, defer | 5–8 |
| 1:10–1:40 | Methods, New…, pointer preview, generics light | 9–12 |
| 1:40–2:20 | **Live** extract handlers + FullName test | 13–16 |
| 2:20–end | Lab + PR | 17–end |

**One sentence for the day:** Move week-5 health and hello out of `main` into real functions and methods, keep `:8080` green, and ship `FullName` with a test.

**Class flow (big steps for the day)**

1. Spot-check three health endpoints. Repair a red server before any refactor.  
2. Name the parts of a function; never swallow `err`.  
3. Show `defer` as “run this when the function exits.”  
4. Show a method as a function with a receiver; copy `New…` + pointer method.  
5. Live: extract health (then hello) into `internal/handlers`. Thin `main` only wires.  
6. Add `FullName` + `go test ./internal/handlers`. Health JSON stays the same.  
7. Lab until the gate is green. Homework is the refactor PR.

Never skip green health after the move. Cut generics live typing first if late.

---

## Slide 1 — Title

**On screen:** Week 6, Day 1 — Functions and methods inside SMS — extract handlers from `main`, keep health green.

**Say (simple):**  
Week 5 left us a running API. Today we deepen functions and methods **inside** that API. We move health and hello out of `main` into a handlers package. We keep health green. Postgres and JWT stay for later weeks.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **green health → extract handlers → FullName test → thin main**.  
3. Tell them the goal is a clearer layout, with the same JSON on `:8080`.

**Do:** Confirm your own refactored demo starts, and keep a list of who still lacks week-5 health.

---

## Slide 2 — Since last week

**On screen:** A running API is the starting line.

**Explain simply:**
- `GET /health` returns 200 with the exact JSON. If it fails, fix that first.  
- Cold-call: what is a handler? What does Gin wrap?  
- Today we **refactor**. Postgres and JWT wait.  
- `gofmt` still wins. Unformatted PRs come back.

**Ask:** “What is a handler?” → the function the router calls for a method and path.  
“What does Gin wrap?” → routing and helpers over `net/http`.

**Steps:**
1. Spot-check three health endpoints live (`curl -i localhost:8080/health`).  
2. If anyone is red, pair them with a working laptop before theory.  
3. Tell the room: a red server blocks the refactor.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 6 works, you can…

**Contract with the class (read aloud):**
1. Name the parts of a function: name, params, results.  
2. Return `(value, error)` and check `err`.  
3. Use `defer` for cleanup at function exit.  
4. Tell a function from a method; preview pointer receivers.  
5. Move health/hello into `internal/handlers`; keep `:8080` green.  
6. Ship `FullName(first, last string) string` with a test.

**Say:** Deep structs wait for week 7. Generics get one example today.

**Steps:**
1. Read the six outcomes as the day’s contract.  
2. Point at outcomes 5 and 6: those are the lab gate.

---

## Slide 4 — Software engineering frame

**On screen:** Refactor is a feature when the layout was lying.

**Explain:**
- `main` that owns every route will rot. Handlers belong in a package with one job: talk HTTP.  
- SMS milestone: extract. The product surface stays the same.  
- PR description says what moved and why — “fixed stuff” is too vague.  
- Green health before and after is the proof.

**Board line:** *Extract. Keep health green.*

**Steps:**
1. Open week-4 empty `internal/` idea: today the handlers folder gets real code.  
2. Show the week-5 `main` with inline handlers for 20 seconds.  
3. Say: “After today, `main` wires. Handlers speak HTTP.”

---

## Slide 5 — Functions

**On screen:** Parts of a function.

```go
func FullName(first, last string) string {
    return first + " " + last
}

func Max(nums []int) (int, bool) {
    // name · params · results
}
```

**Explain simply:**
- **Name** — exported if capital (`FullName`).  
- **Parameters** — typed; same type can share: `first, last string`.  
- **Results** — zero, one, or many. Named results: use sparingly.

**Say:** You wrote `FullName` in week 2/3. Today that story lives inside SMS.

**Steps:**
1. Point at `FullName`: name, two params, one result.  
2. Point at `Max`: two results.  
3. Ask: “Is `fullname` exported?” → lowercase stays inside the package.

---

## Slide 6 — Pass by value

**On screen:** Arguments are copies — unless you share memory.

```go
func bump(n int) { n++ }
func main() {
    x := 3
    bump(x)
    fmt.Println(x) // still 3
}
```

**Explain simply:**
- Ints, structs (by default), and other values are copied into the function.  
- Slices and maps copy the *header* but share the backing data — the week-3 gotcha returns.  
- Methods that must change a struct usually use a **pointer receiver** (preview).

**Steps:**
1. Type or show the `bump` snippet. Run it if time.  
2. Say: “`x` stays 3 because `n` was a copy.”  
3. Plant the need for `*StudentHandler` later. Skip a pointer deep-dive.

---

## Slide 7 — Multiple returns

**On screen:** `return x, err` is the Go handshake.

```go
func ParsePort(s string) (int, error) {
    if s == "" {
        return 0, fmt.Errorf("port required")
    }
    // ...
    return 8080, nil
}

port, err := ParsePort(os.Getenv("PORT"))
if err != nil {
    log.Fatal(err)
}
```

**Explain simply:**
- Go often returns a value **and** an error.  
- Check `err` before you use the value.  
- Ignoring `err` with `_` is a bug unless you can explain why.  
- Handlers will return JSON errors — still check `err` from callees.

**Steps:**
1. Read `ParsePort` and the caller’s `if err != nil`.  
2. Say: week 9 deepens errors. Today: always look at `err`.  
3. Ask: “What is wrong with `port, _ := ParsePort(...)` in production start-up?” → you hide a failure.

---

## Slide 8 — `defer`

**On screen:** Run this when the function exits.

```go
func work() {
    f, err := os.Open("notes.txt")
    if err != nil { return }
    defer f.Close() // runs at end of work — even on early return

    // read f ...
}
```

**Explain simply:**
- `defer` schedules a call for function exit, including early `return`.  
- LIFO: last `defer` runs first.  
- Use for close, unlock, and later `recover` patterns.  
- In HTTP handlers, prefer returning; `defer` shines with files and mutexes (week 12).

**Steps:**
1. If time, live-demo open + `defer f.Close()`.  
2. Draw two defers on the board: last scheduled runs first.  
3. Skip `recover` today.

---

## Slide 9 — Methods

**On screen:** A function with a receiver.

```go
type HealthHandler struct{}

func (h *HealthHandler) Get(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "ok", "message": "Backend is running",
    })
}

h := &HealthHandler{}
r.GET("/health", h.Get)
```

**Explain simply:**
- Same idea as a plain function — plus a home type for state later (repo, config).  
- The receiver `(h *HealthHandler)` is the extra first piece.  
- Course target: `(h *StudentHandler)` style methods in `internal/handlers`.  
- Register the method value `h.Get`. Calling `h.Get()` runs it immediately, which is the wrong shape for the router.

**Steps:**
1. Point at the receiver: this is what makes it a method.  
2. Point at `r.GET("/health", h.Get)` — pass the method, do not call it.  
3. Struct fields can stay empty today. Constructor is next.

---

## Slide 10 — Constructors

**On screen:** `New…` is just a function that returns a value.

```go
type HelloHandler struct{}

func NewHelloHandler() *HelloHandler {
    return &HelloHandler{}
}

func (h *HelloHandler) Get(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"message": "hello from SMS"})
}
```

**Explain simply:**
- Copy the shape. Full struct theory can wait.  
- `NewHelloHandler` returns a ready pointer.  
- Later `NewStudentHandler(repo)` will inject dependencies.

**Steps:**
1. Read constructor, then method, then “`main` will call `New…`”.  
2. Say: this is the shape in `docs/week-06-day-01/starter/backend/internal/handlers/`.  
3. Move to pointer preview.

---

## Slide 11 — Pointer vs value · preview

**On screen:** Why handlers use `*HealthHandler`.

| Idea | Plain English |
| --- | --- |
| Value receiver | `func (h HealthHandler)` — method gets a copy. Fine for tiny immutable helpers. |
| Pointer receiver | `func (h *HealthHandler)` — shared instance; can hold repo/db later. |
| Course default | HTTP handlers: pointer receivers. Matches this repo. |
| Deep dive | Stack/heap and escape analysis — week 8. Memorise the pattern today. |

**Explain simply:**  
The star means “pointer receiver.” That is enough today.

**Steps:**
1. Read the four cards.  
2. Say: copy `(h *HealthHandler)` on every SMS handler method this week.  
3. Skip `&` / `*` theory beyond that sentence.

---

## Slide 12 — Generics · one example

**On screen:** Then stop.

```go
func First[T any](s []T) (T, bool) {
    var zero T
    if len(s) == 0 {
        return zero, false
    }
    return s[0], true
}

v, ok := First([]string{"SE", "CS"})
```

**Explain simply:**
- One generic helper so the syntax is familiar in docs.  
- SMS does not need a generics library this week.

**Steps:**
1. Show the slide. Read the signature once.  
2. If the refactor clock is tight, skip live typing.  
3. Advance to the milestone.

---

## Slide 13 — SMS milestone

**On screen:** Extract week 5 into `internal/handlers`.

```text
backend/
  cmd/server/main.go          # build engine, register routes, Run
  internal/handlers/
    health.go                 # HealthHandler + Get
    hello.go                  # HelloHandler + Get
    name.go                   # FullName (+ test)
```

**Explain simply:**
- `main` stays thin. Routes can stay in `main` or a tiny `routes` register.  
- Health JSON contract must stay the same.

**Steps:**
1. Leave this tree on the projector during the lab.  
2. Point: `health.go`, `hello.go`, `name.go`.  
3. Say: the JSON keys stay `status` and `message`.

---

## Slide 14 — Live demo: Move health out of `main`

**On screen:** Extract health.

```go
// internal/handlers/health.go
package handlers
func NewHealthHandler() *HealthHandler { return &HealthHandler{} }
func (h *HealthHandler) Get(c *gin.Context) { /* c.JSON ... */ }

// cmd/server/main.go
h := handlers.NewHealthHandler()
r.GET("/health", h.Get)
r.Run(":8080")
```

**Explain simply:**  
The JSON body moves into `HealthHandler.Get`. `main` builds the handler and registers `h.Get`. After the move, curl must still show 200 and the same keys.

**Steps (type live):**
1. Confirm `curl -i http://localhost:8080/health` is 200 **before** the move. Stop the server.  
2. Create `internal/handlers/health.go` with package `handlers`, struct, `NewHealthHandler`, pointer method, exact JSON.  
3. Fail compile once on a wrong import path so they see the error. Fix to `student-management-system/internal/handlers`.  
4. Thin `main`: `go get` is already done; import handlers; wire `r.GET("/health", h.Get)`.  
5. `go run ./cmd/server` then `curl -i http://localhost:8080/health`. Health must still be 200 with the same keys.  
6. Repeat the extract for hello (`hello.go`).

Starter files: `docs/week-06-day-01/starter/backend/internal/handlers/health.go` and `hello.go`.

**Watch for:** `r.GET("/health", h.Get())` (called too early) and a nil pointer because `New…` was skipped.

---

## Slide 15 — Live demo: `FullName`

**On screen:** Helper for later student responses.

```go
// internal/handlers/name.go
package handlers
func FullName(first, last string) string {
    first = strings.TrimSpace(first)
    last = strings.TrimSpace(last)
    if first == "" { return last }
    if last == "" { return first }
    return first + " " + last
}
```

**Explain simply:**
- Trim both sides.  
- Empty last → first only. Empty first → last only.  
- Both present → one space between.  
- Add `name_test.go`. `go test ./internal/handlers` must be green.

**Steps:**
1. Type `FullName` with the trim rules.  
2. Add a table-driven test (Ada/Lovelace, trim, empty last, empty first). See starter `name_test.go`.  
3. From `backend/`:

```bash
go test ./internal/handlers -v
```

4. Show red → green once if a rule is wrong (good teaching).  
5. Leave the PASS line on screen.

---

## Slide 16 — Wiring

**On screen:** What `main` should look like after.

```go
func main() {
    r := gin.Default()
    health := handlers.NewHealthHandler()
    hello := handlers.NewHelloHandler()
    r.GET("/health", health.Get)
    r.GET("/api/hello", hello.Get)
    r.Run(":8080")
}
```

**Explain simply:**
- `main` wires routes. Handler methods hold the JSON.  
- Optional: `internal/routes.Register(r)` if the file stays tidy.  
- Accept routes in `main` if the handlers package is real.

**Steps:**
1. Open starter `cmd/server/main.go` on the projector.  
2. Hit health and hello once more so the room sees green after wiring.  
3. Say: copy this thin `main` as the target.

---

## Slide 17 — Ignoring errors

**On screen:** `_` is a choice; check `error` returns.

```go
// bad — you hid a failure
json.Marshal(x)

// ok only if you truly do not care (rare)
_, _ = fmt.Println("note")

// usual
b, err := json.Marshal(x)
if err != nil { /* handle */ }
```

**Explain simply:**
- The blank identifier means “I see this value; I choose to skip it.”  
- Reviewers will ask about ignored `error` returns.  
- Prefer the usual `if err != nil` path.

**Steps:**
1. Keep this slide short.  
2. Connect to the homework review bar.  
3. Move into the lab gate.

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

**Say (simple):**  
The lab is done when health and hello stay 200, handler code lives in `internal/handlers`, `main` mostly wires, `FullName` tests pass, and the PR describes the move.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] Health still **200** after refactor  
- [ ] Hello still **200**  
- [ ] Handler code lives in `internal/handlers`  
- [ ] `main` mostly wires routes  
- [ ] `go test ./internal/handlers` green for `FullName`  
- [ ] PR opened describing the move  

**Steps:**
1. Put the gate on the board.  
2. Hand out lab sheets. Remaining class time = lab + PR.  
3. Typical fires: wrong package name, import cycle, forgot `go test` path, calling `h.Get()` when the router needs `h.Get`.  
4. Sign off only after you see layout + 200 + PASS.

---

## Slide 19 — Homework

**On screen:** PR the refactor — the product stays the same.

**Explain:**
- Required: handlers package + thin `main` + green tests for `FullName`.  
- README: note the new layout in one paragraph.  
- Stretch: `internal/routes` registers paths; `main` only `Run`.  
- Keep JWT, Postgres, and student CRUD for later weeks.

**Steps:**
1. Read the due date from `homework.md`.  
2. PR description: 5–10 lines on what moved and why.  
3. If the refactor is real and health is green, that is a pass.

---

## Slide 20 — Next session

**On screen:** Week 7 — structs, JSON tags, in-memory students.

**Explain simply:**
- `models.Student`, create + list via Postman.  
- JSON tags matching this repo.  
- Bring a clean handlers layout and green health.

**Steps:**
1. Say: student CRUD starts next week, after today’s layout is clean.  
2. Ask them to keep health green and tests passing.  
3. Optional pre-class: Postman collection ready.

---

## Slide 21 — Words to keep

**On screen:** Function · Method · defer · Constructor.

**Say (simple):**  
These four words should come out clean next week. A function has a name, params, and results. A method also has a receiver. `defer` runs at exit. `NewX()` returns a ready value.

**Oral quiz (keep it light):**
- **Function** — “Name the three parts.” → name, params, results  
- **Method** — “What extra piece?” → a receiver type  
- **defer** — “When does it run?” → at function exit (LIFO)  
- **Constructor** — “What does `NewX()` do?” → returns a ready value  

**Steps:**
1. Ask two volunteers two of the four words.  
2. Correct gently. Leave the cards up for 20 seconds.

---

## Slide 22 — Review bar

**On screen:** Instructor merges when…

**Explain simply:**  
A merge-ready PR is formatted, keeps the health JSON, moves handler bodies out of `main`, and shows green `FullName` tests. The PR text says what moved.

1. `gofmt` clean; health JSON unchanged  
2. Handler bodies live in `internal/handlers`  
3. `go test ./internal/handlers` green  
4. PR says what moved — submitted as a GitHub PR

**Steps:**
1. Collect PR URLs before they leave.  
2. Spot-check one PR on the projector: thin `main`, green test, same health JSON.  
3. Return a PR that still pastes all JSON logic inside `main`.

---

## Slide 23 — Safety

**On screen:** Still true while refactoring.

**Say (simple):**  
A refactor still keeps secrets out of git, keeps `go.mod`, keeps port 8080, and commits in small steps so health stays easy to restore.

**Four rules:**
1. No secrets in git.  
2. Keep `go.mod`. Repair imports and leave the module file in place.  
3. Keep port `:8080` unless the whole class agrees otherwise.  
4. Commit working health before a big move — small steps.

**Steps:**
1. Read the four rules.  
2. Encourage: commit after each extract (health, then hello, then `FullName`).  
3. If someone deleted `go.mod`, restore it from the week-5 tree.

---

## Slide 24 — Questions

**On screen:** Questions → then live extract health → FullName test → lab.

**Say (simple):**  
Take questions, then the room refactors: restore red health first, extract handlers, run `FullName` tests, open the PR.

**Steps:**
1. Anyone with red health: restore week-5 JSON first.  
2. Everyone: extract health and hello; thin `main`.  
3. `FullName` + `go test ./internal/handlers`.  
4. Open the PR with a real description.  
5. After Q&A, walk the room. Pair someone stuck with someone done.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class — week 5 must be green
cd backend
go run ./cmd/server
curl -i http://localhost:8080/health

# After extract
go run ./cmd/server
curl -i http://localhost:8080/health
curl -s http://localhost:8080/api/hello
go test ./internal/handlers -v
gofmt -l .
```

Minimal health handler (troubleshooting reset):

```go
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

func (h *HealthHandler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Backend is running",
	})
}
```

Thin `main` target: starter `cmd/server/main.go`.

**Files to open (max three):**
1. `internal/handlers/health.go`  
2. `cmd/server/main.go`  
3. `internal/handlers/name_test.go`

**Typical failures:**

| Symptom | Fix |
| --- | --- |
| health 404 after move | `r.GET("/health", h.Get)` — pass the method value `h.Get` |
| `invalid memory address` | `h := handlers.NewHealthHandler()` before register |
| package handlers not found | folder `internal/handlers` + import `student-management-system/internal/handlers` |
| `go test` no tests | from `backend/`: `go test ./internal/handlers` |
| import cycle | handlers must not import the package that imports handlers |
| FullName test fail | trim both; empty last → first only |
| still all code in main | move bodies into handler methods |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week-5 `GET /health` was 200 before the move  
2. [ ] Health still 200 after refactor (same JSON)  
3. [ ] Hello still 200  
4. [ ] Handler code lives in `internal/handlers`  
5. [ ] `main` mostly wires routes  
6. [ ] `FullName` + `go test ./internal/handlers` PASS  
7. [ ] `gofmt` clean  
8. [ ] PR opened describing the move  

---

## Appendix C — Q&A

**Q: Must handlers be methods? Can they stay as functions?**  
A: A plain function is enough to pass if it lives in `internal/handlers`. Methods + `New…` are the course target and match later student handlers.

**Q: Can routes stay in `main`?**  
A: Yes, if `main` only wires and the handler bodies moved. Stretch is `internal/routes`.

**Q: Must I use pointer receivers?**  
A: Use pointer receivers on HTTP handlers this week. That is the course default.

**Q: Why `FullName` if we have no students yet?**  
A: Week 7 student responses will need a display name. The helper and its test land now.

**Q: Do we add JWT or Postgres this week?**  
A: Keep the product at health + hello. This week’s work is the handlers layout.

**Q: Health JSON changed after the move.**  
A: Copy the week-5 keys exactly: `"status": "ok"`, `"message": "Backend is running"`.

**Q: `go test` says no tests.**  
A: Run from `backend/`: `go test ./internal/handlers`. The test file must be `name_test.go` in that package.

**Q: Compile error: undefined handlers.**  
A: Check the module path and that files sit under `internal/handlers` with `package handlers`.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Health check (slide 2) | Generics live typing (slide 12) |
| Function parts + check `err` | Pointer deep-dive beyond the star |
| Live extract health (slide 14) | Second live hello extract (students copy the pattern) |
| `FullName` + `go test` | Stretch `internal/routes` |
| Lab gate + thin `main` | Long oral quiz |

Never skip: **green health after the move** + **handlers package + FullName test**.

---

*Teaching aid for Week 6 Day 1 presentation — use beside the slides.*
