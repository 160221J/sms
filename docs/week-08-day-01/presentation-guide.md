# Week 8, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-08-day-01.html` (26 slides)  
**Theme:** Pointers, nil crash, repository layer, GC picture — HTTP stops owning the map.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 7, outcomes, HTTP must not own storage |
| Core ideas | 5–12 | Pointers, nil, receivers, value vs share, stack/heap, escape, GC, make vs new |
| Live demo | 13–18 | Milestone, nil crash, extract repo, thin handler, wiring, 404 split |
| Lab + close | 19–26 | Gate, homework, next week, vocabulary, layout, limits, safety, Q&A |

**One sentence for the day:** A pointer is an address; nil means no address; handlers talk HTTP and the `StudentRepository` owns the map.

**Class flow (big steps for the day)**

1. Spot-check week 7: POST create + GET list still work.  
2. Draw `&` and `*` on the board until the room can point at “address” vs “value.”  
3. Crash a nil `*StudentHandler` on purpose, then fix it with `NewStudentHandler(repo)`.  
4. Sketch stack vs heap and GC at picture level only.  
5. Move the map (and mutex) into `internal/repository/student_repository.go`.  
6. Handler holds `*StudentRepository` and has **no** map fields; `repository` does not import `gin`.  
7. Lab: create / list / get still green; homework is a PR plus a memory diagram.

---

## Slide 1 — Title

**On screen:** Week 8, Day 1 — Pointers, memory pictures, and a StudentRepository — HTTP stops owning the map.

**Say (simple):**  
Last week students lived in a map inside the handler. That was temporary. Today we name **pointers** properly, we **crash on nil** once so the bug feels real, then we move storage into a repository.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **pointer → nil crash → repository owns the map**.  
3. Say: “No JWT. No Postgres. The store is still a map — it just lives in a new folder.”

**Do:** Confirm starter or a week-7 sample still serves health and create/list on `:8080` before class.

---

## Slide 2 — Since last week

**On screen:** Students live in the handler. That was temporary.

**Explain simply:**
- POST / GET / GET:id still work from an in-memory map.  
- Cold-call: what is a pointer receiver? Why did handlers use `*StudentHandler`?  
- Today we name that idea, then extract storage.  
- Still no database. The repository shape matches the course repo; a map sits underneath.

**Ask:** “Where does the student map live in your week-7 code?”  
Answer today should still be “handler.” After lab the answer must be “repository.”

**Steps:**
1. Spot-check **three** create/list demos in the first 10 minutes.  
2. Fix broken week-7 PRs in that window only.  
3. Keep a week-7 sample ready for anyone who lost their code.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 8 works, you can…

**Contract with the class (read aloud):**
1. Read and write through `&` and `*`; explain a nil pointer panic.  
2. Say why maps and slices already share backing data.  
3. Sketch stack vs heap / GC at picture level (not assembly).  
4. Move the student map into `internal/repository`.  
5. Keep handlers talking HTTP only — they call the repo.

**Say:** Lab is crash → fix → extract. Memory diagrams are **homework**, not a reason to skip the live panic.

**Steps:**
1. Read the five outcomes aloud.  
2. Circle “nil pointer panic” and “repository” as the two gates.  
3. Tell them diagrams go in the homework PR, not as a lab blocker.

---

## Slide 4 — Software engineering frame

**On screen:** HTTP must not own storage forever.

**Explain:**
- A **repository** hides where data lives.  
- Handlers stay thin: bind JSON, call repo, map results to status codes.  
- Same shape as `backend/internal/repository/student_repository.go` in the course repo — without `pgx` yet.  
- Week 14 swaps the map for SQL. Handlers should barely change.  
- If map writes (later: SQL) sit inside a Gin handler, the layering is lying.

**Board line:** *Handlers = HTTP. Repository = storage.*

**Steps:**
1. Open the real (or starter) `student_repository.go` for 20 seconds.  
2. Say: “Week 14 changes this file more than it changes `student.go` handlers.”

---

## Slide 5 — Pointers

**On screen:** `&` address · `*` value at address.

**Explain simply:**
- A pointer holds a **memory address**, not the value itself.  
- `&x` means “address of x.” `*p` means “the value at that address.”  
- Writing through `*p` changes `x`.  
- Methods that must share or mutate one instance use **pointer receivers**.

**Live type and draw:**

```go
x := 10
p := &x
fmt.Println(*p) // 10
*p = 20
fmt.Println(x)  // 20
```

**Steps:**
1. Draw a box labeled `x = 10` and an arrow `p` pointing at the box.  
2. Type the snippet; print before and after `*p = 20`.  
3. Ask: “If I copy `p`, do both arrows point at the same box?” → yes.

---

## Slide 6 — Nil pointers

**On screen:** Zero value of a pointer is `nil`.

**Explain simply:**
- `var h *handlers.StudentHandler` is `nil`: **no address yet**.  
- Nil is not “an empty struct.” Calling `h.List(c)` panics: nil pointer dereference.  
- Always construct with `NewStudentHandler(repo)` or `&StudentHandler{...}` **before** use.

**Say:** Everyone hits this. We crash on purpose so the stack trace is familiar, then we heal.

**Steps:**
1. Show the two-line panic on the slide.  
2. Promise: “Live demo in a few minutes — you will see the crash.”  
3. Do not spend 15 minutes of theory first. Keep this slide short.

---

## Slide 7 — Pointer receivers

**On screen:** Why handlers use `*StudentHandler`.

**Explain:**
- One handler instance is shared across requests. It holds the repo (later: other deps).  
- A value receiver would **copy** the struct. A pointer receiver keeps the same `h`.  
- Course default for HTTP handlers: pointer receivers.  
- New piece today: the field is `repo *repository.StudentRepository`, not a map.

**Steps:**
1. Point at `func (h *StudentHandler) Create`.  
2. Ask: “If `h` were a copy, which repo would Create write to?” → a copy, or a nil repo if they forgot to wire it.  
3. Connect to week 6: they already used pointer receivers; today we can say **why**.

---

## Slide 8 — Value vs reference

**On screen:** Structs copy · maps and slices share.

**Explain each card in one line:**

| Kind | Plain English |
| --- | --- |
| Struct / int | Passed by value — callee gets a copy unless you pass a pointer |
| Map / slice header | Header is copied; backing data is **shared**. Mutations show up |
| String | Immutable bytes; header copied. Changing needs a new string |
| Pointer | Explicit shared memory. Check for nil before dereference |

**Say:** That is why the handler and repo must share **one** map through a pointer to the repository. Two maps mean create works and list stays empty.

**Steps:**
1. One board sketch only.  
2. Do not deep-dive slice growth today.  
3. Ask: “If I pass a map into a function and insert a key, does the caller see it?” → yes.

---

## Slide 9 — Stack vs heap · picture

**On screen:** Where values live (enough for today).

**Explain simply:**
- **Stack** — short-lived locals; cheap; gone when the function returns.  
- **Heap** — longer-lived or shared; GC cleans unreachable objects.  
- Returning `&local`, or storing a pointer in a long-lived struct, often means the value lives on the heap.  
- You do not call `free()`. The runtime does.

**Say:** Picture level only. No assembly. No escape-analysis dump unless someone asks later.

**Steps:**
1. Draw two regions: stack (tall, empties) and heap (bag of boxes).  
2. Put `x` on the stack. Put “the StudentRepository that `main` keeps” on the heap.  
3. Tell them a notebook sketch of this is homework later — start the picture now.

---

## Slide 10 — Escape analysis · one slide

**On screen:** Does this value outlive the function?

**Explain:**
- The compiler decides stack vs heap.  
- `NewStudentRepository()` returns `&StudentRepository{...}` so callers can keep using it after the constructor returns — that value **escapes**.  
- Rule of thumb: if something else keeps a pointer to it, it escapes.  
- Optional: `go build -gcflags="-m"` can print escape notes. Students do **not** memorize the flag.

**Steps:**
1. Show the constructor on the slide.  
2. If the room is on time, run `-m` once and circle “escapes to heap.”  
3. If create/list extract is late, skip the flag. Never require it for the lab.

---

## Slide 11 — Garbage collection

**On screen:** Unreachable = reclaimable.

**Explain simply:**
- When nothing points at an object, GC **may** free it later.  
- Leaks in Go are usually still-**reachable** junk: a map that grows forever, forgotten goroutines (later weeks).  
- Today’s map store lives until process exit. That is fine for week 8.

**Say:** Restart still clears students. GC is not a database.

**Steps:**
1. One minute only.  
2. Ask: “If `main` still holds the repo pointer, can GC delete the map?” → no, it is still reachable.  
3. Move on.

---

## Slide 12 — make vs new · light

**On screen:** Only if it comes up.

**Explain:**
- `make(map[int]models.Student)` → map ready to use.  
- `new(StudentRepository)` → `*StudentRepository` with zero fields; the map **inside** is still nil. Writing to a nil map panics.  
- Course style: `NewStudentRepository()` that `make`s (or composite-literals) the map.

**Steps:**
1. If nobody asks, skip live typing.  
2. If someone writes `new` and then panics on map assign, this is the fix: constructor + make.  
3. Do not turn this into a 20-minute comparison.

---

## Slide 13 — SMS milestone

**On screen:** `StudentRepository` owns the map.

**Explain:**

```text
backend/internal/repository/student_repository.go
  Create / GetAll / GetByID (/ Update / Delete)

handlers.StudentHandler { repo *repository.StudentRepository }
// handlers call repo — no map fields on the handler
```

- Routes and status codes stay the same as week 7.  
- No JWT. No Postgres. Restart still clears memory.

**Board the package split** and leave it up through the lab.

**Steps:**
1. Write the two boxes: handler | repository.  
2. Say: “Same URLs. New owner of the map.”  
3. If they have homework PUT/DELETE, those methods move too.

---

## Slide 14 — Live demo: Nil crash

**On screen:** Break it on purpose.

**Say (simple):**  
The route can register with a nil handler. The crash happens on the first request, when Go tries to use a receiver that has no address. We fix it by constructing the handler for real.

**You do this for real.** Students must **see** the panic once.

**Steps:**
1. In `main.go`, temporarily:

```go
var h *handlers.StudentHandler
r.GET("/api/students", h.List)
```

2. Start the server — **registration succeeds**. Say: “Go did not save you at boot.”  
3. `curl -s localhost:8080/api/students` → process panics: invalid memory address or nil pointer dereference.  
4. Name the bug: **nil receiver**. Point at the stack line in `List`.  
5. Fix:

```go
repo := repository.NewStudentRepository()
h := handlers.NewStudentHandler(repo)
r.GET("/api/students", h.List)
```

6. Restart. Hit list again — empty array is OK; panic is not.

**After:** “Lab starts with this crash. Do not skip it because it feels dangerous. It is a teaching crash.”

---

## Slide 15 — Live demo: Repository

**On screen:** Extract the map.

**Explain:**
- `StudentRepository` holds `mu`, `students`, `nextID`.  
- `NewStudentRepository()` builds an empty map and `nextID = 1`.  
- Move Create / List / GetByID **bodies** into repo methods.  
- Keep the mutex **with the map**. Do not leave a second map on the handler.

**Steps:**
1. Create `internal/repository/student_repository.go`.  
2. Paste or type the struct + constructor from the starter.  
3. Move map read/write into `Create`, `GetAll`, `GetByID`.  
4. `go build ./...` — import path must match `go.mod`.

**Pace:** If PUT/DELETE exist, move them too. If not, three methods are enough today.

---

## Slide 16 — Live demo: Handler

**On screen:** Thin HTTP over the repo.

**Explain:**
- `NewStudentHandler(repo *repository.StudentRepository)` stores the pointer.  
- `GetByID` parses the param, calls `h.repo.GetByID(id)`, maps `!ok` to 404.  
- Handler still picks status codes. Repo returns data (and bool or error).

**Steps:**
1. Delete map fields from `StudentHandler`.  
2. Show Create: bind JSON → `h.repo.Create` → 201.  
3. Restart. Create + list with curl.  
4. Hit health — still 200.  
5. If list is empty after create, search for a leftover map on the handler.

---

## Slide 17 — Wiring

**On screen:** What main looks like after.

**Explain:**

```go
repo := repository.NewStudentRepository()
students := handlers.NewStudentHandler(repo)
r.POST("/api/students", students.Create)
r.GET("/api/students", students.List)
r.GET("/api/students/:id", students.GetByID)
```

- Construct repo first, inject into handler. That is dependency injection **without a framework**.  
- Later weeks inject a DB pool the same way.  
- Contrast week 7: `NewStudentHandler()` owned the map itself.

**Steps:**
1. Show week-7 `main` and week-8 `main` side by side if you can.  
2. Point: one new line constructs the repo.  
3. Leave this wiring on screen while students start the lab.

---

## Slide 18 — Not found

**On screen:** Repo returns data · handler picks status.

**Explain:**
- Repo: `(Student, bool)` **or** `(Student, error)` — pick one style and stick to it. Starter uses bool for missing.  
- Handler maps missing → 404, bad id → 400, success → 200.  
- **Hard rule:** `repository` must not import `gin`. No `c.JSON` in the repo.

**Ask:** “If the repo imported gin, could we reuse it from a test without HTTP?” → no, that is the smell.

**Steps:**
1. Show `GetByID` in both files.  
2. Grep (or search) student repos later: no `gin` in `internal/repository`.  
3. Stretch teaser only: sentinel `ErrNotFound` is week 9 / homework stretch.

---

## Slide 19 — Lab gate

**On screen:** Done when all of this is true.

**Say:** You are done when the crash is fixed, the map lives only in the repository, and create/list/get still work.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] Nil-pointer crash demonstrated (or narrated) and fixed  
- [ ] `internal/repository/student_repository.go` owns the map  
- [ ] Handler holds `*StudentRepository`; no map fields on handler  
- [ ] `repository` package does not import `gin`  
- [ ] Postman create + list + get still pass; health green  
- [ ] PR started describing the move  

**Steps:**
1. Put the gate on the board.  
2. Memory diagrams are homework — do not block sign-off on art.  
3. Walk question: “Where does the map live now?” Answer must be **repository**.

**Smoke (lab sheet):**

```bash
curl -s -X POST localhost:8080/api/students -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","course":"SE"}'
curl -s localhost:8080/api/students
curl -s localhost:8080/health
```

---

## Slide 20 — Homework

**On screen:** PR the extract + draw memory.

**Give them this (full list in `homework.md`):**
1. Handler → repository for create/list/get (and update/delete if they have them).  
2. PR description: notebook photo or ASCII of stack/heap for `&x` / nil crash.  
3. Still no JWT / Postgres.  
4. README one paragraph: why handlers no longer hold the map.  
5. Stretch: repo returns `error`; `ErrNotFound` → 404; `go test` on Create + GetByID.

**Say:** Phone photos of a whiteboard are fine. Clarity over art.

**Steps:**
1. Write the due date.  
2. Show one tiny ASCII example of `p → x` so nobody panics about drawing.  
3. Collect PR URLs after class.

---

## Slide 21 — Next session

**On screen:** Week 9 — errors, validation, slog, JWT preview.

**Explain:**
- `fmt.Errorf` with `%w`, `errors.Is` / `As`.  
- Consistent `{"error":"..."}`; structured logs.  
- Bring a clean handler → repository split.

**Say:** Do not teach wrapping today beyond a one-line teaser.

**Steps:**
1. Pre-class: extracted repo, create/list still green.  
2. Tell them week 9 builds on this layout, so a half-extract will hurt.

---

## Slide 22 — Words to keep

**On screen:** Pointer · Receiver · Repository · Escape.

**Oral quiz (keep it light):**
- **Pointer** — “What is nil?” → no address  
- **Receiver** — “Why `*StudentHandler`?” → share one instance  
- **Repository** — “Who owns the map now?” → `StudentRepository`  
- **Escape** — “Constructor returns `&StudentRepository{...}` — why heap?” → caller keeps using it  

**Say:** These four words should be easy next week when errors get more precise.

**Steps:**
1. Call on four people.  
2. If someone says “nil means empty struct,” redraw the missing arrow.  
3. Keep the quiz under two minutes.

---

## Slide 23 — Layout reminder

**On screen:** Where the new files live.

```text
backend/
  cmd/server/main.go              # wire repo → handler → routes
  internal/models/student.go
  internal/repository/
    student_repository.go         # map + mutex + CRUD
  internal/handlers/
    student.go                    # HTTP only; holds *StudentRepository
```

**Say:** Match this repo’s folders. Ignore a `database` package until week 14.

**Steps:**
1. Open the starter tree.  
2. Ask: “Which package may import gin?” → handlers (and main), **not** repository.  
3. Ask: “Where is `NewStudentRepository` called?” → `main.go`.

---

## Slide 24 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not Postgres — repository still wraps a map.  
- Not a deep OS memory course — pictures beat dumps.  
- Not interface-heavy DI — concrete `*StudentRepository` is fine.  
- Races under load are still week 12.

**Board line:** *Same map. New owner. SQL later.*

**Steps:**
1. Read the four bullets.  
2. Say: “Concrete `*StudentRepository` is enough. Do not invent an interface just to look advanced.”  
3. Remind them week 14 swaps the map for SQL; today’s extract is the reason handlers can stay still.

---

## Slide 25 — Safety

**On screen:** Still true while refactoring.

**Three rules:**
1. Commit working week-7 routes **before** the extract.  
2. Do not “fix” by deleting `go.mod`.  
3. `gofmt`; no secrets; port `:8080`.

**Explain simply:** A refactor can break create/list even when the compiler is happy. Keep the last working commit, then move files.

**Say:** Small steps: crash-fix commit, then repo-extract commit. If list goes empty, look for two maps before rewriting everything.

**Steps:**
1. Tell them to commit week-7 green routes first.  
2. Forbid deleting `go.mod` as a “reset.”  
3. After extract, re-run create and list before starting homework diagrams.

---

## Slide 26 — Questions

**On screen:** Questions → then nil demo → extract repo → lab.

**Say:** Take a few questions, then crash, fix, and extract. The lab is the rest of class.

**Steps:**
1. Reproduce the nil panic once, then fix construction.  
2. Add `internal/repository` and move the map.  
3. Thin the handler; wire `main`.  
4. Smoke create / list / get / health; start the PR.

**Do:** Leave the layout slide or the two-box board drawing up. Collect PRs. Accept that homework diagrams can arrive with the PR.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
cd docs/week-08-day-01/starter/backend   # or week-7 sample to extract live
gofmt -l .
go run ./cmd/server

# Smoke after extract
curl -s localhost:8080/health
curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","course":"SE"}'
curl -s localhost:8080/api/students
curl -s localhost:8080/api/students/1

# Nil crash (temporary main.go — revert after)
# var h *handlers.StudentHandler
# r.GET("/api/students", h.List)
# curl → panic. Then NewStudentHandler(repo).

# Optional, only if time:
# go build -gcflags="-m" ./...
```

**Files to open (max three, in order):**
1. `cmd/server/main.go` (wiring + nil register)  
2. `internal/repository/student_repository.go` (map lives here)  
3. `internal/handlers/student.go` (HTTP only)

**Room fires:**
| Symptom | Fix |
| --- | --- |
| `panic: ... invalid memory address` | `New…()` before `r.GET`; check the repo field is assigned |
| `undefined: repository` | Package path `internal/repository`; module path matches `go.mod` |
| Create works, list empty | Two maps — delete map fields from the handler |
| Import cycle | Repo imported handlers — undo; repo must not know HTTP |
| `go: download go1.25` fails | `go 1.22` in starter `go.mod` or `GOTOOLCHAIN=local` |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week 7 create + list still worked at the start  
2. [ ] I can say what `&` and `*` do  
3. [ ] Nil crash seen and fixed with `NewStudentHandler(repo)`  
4. [ ] `internal/repository/student_repository.go` owns the map  
5. [ ] Handler has `repo *StudentRepository` and no map fields  
6. [ ] `repository` does not import `gin`  
7. [ ] POST create, GET list, GET :id / 404 still work; health 200  
8. [ ] PR started; homework: memory diagram in the description  

---

## Appendix C — Q&A

**Q: Do we need a repository interface today?**  
A: No. Concrete `*StudentRepository` is the course style this week.

**Q: Must we run `go build -gcflags="-m"`?**  
A: No. Optional demo. Pictures of stack vs heap are enough.

**Q: Why did registering a nil handler succeed?**  
A: Gin stores the method value. The crash happens on the **first request**, when the method runs.

**Q: Can the map stay on the handler if the repo also has a map?**  
A: No. One owner. Two maps is the “create works, list empty” bug.

**Q: Should the repo return 404?**  
A: No. Repo returns missing data (`ok == false` or an error). Handler writes 404.

**Q: Is Postgres this week?**  
A: No. Same repository shape; map underneath. SQL is week 14.

**Q: What if I never saw a nil panic on my laptop?**  
A: Do it once. Then fix it. The lab sheet asks for the crash.

**Q: Can homework diagrams be a phone photo?**  
A: Yes. Clear labels beat a pretty drawing.

**Q: Can we use Copilot?**  
A: Yes — if you can explain every line you show, including why the repo has no gin import.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| `&` / `*` live type + board arrows | Escape `-m` flag |
| Live nil panic → fix | make vs new (unless someone hits it) |
| Extract map into repository | Deep GC lecture |
| Handler has no map; repo has no gin | Interface DI |
| Lab smoke create/list/get | Stretch `ErrNotFound` |

Never skip: **nil panic live** + **repository owns the map** + **create/list still green**.

---

*Teaching aid for Week 8 Day 1 presentation — use beside the slides, not instead of them.*
