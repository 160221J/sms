# Week 9, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-09-day-01.html` (26 slides)  
**Theme:** Errors, wrapping, slog, env config, bcrypt register preview, JWT preview only.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–2 | Week 8 repo check |
| Outcomes + frame | 3–4 | Contract + error JSON |
| Core ideas | 5–11 | error, sentinel, wrap, HTTP map, validation, slog, config |
| Auth preview | 12–14 | bcrypt register, JWT one-slide, milestone |
| Live | 15–17 | ErrNotFound → 404, slog JSON, optional register |
| Lab + close | 18–26 | Gate, homework, vocabulary, limits, Q&A |

**One sentence for the day:** Errors are part of the API contract — name the failure, wrap it, map it to JSON, and log 5xx with slog.

**Class flow (big steps for the day)**

1. Confirm week-8 create / list / get still work through the repository.  
2. Write the JSON error contract on the board: `{"error":"..."}`.  
3. Teach `error` as a value, sentinel `ErrNotFound`, wrap with `%w`, check with `errors.Is`.  
4. Map not-found → 404, bind failure → 400, unexpected → 500 + `slog.Error`.  
5. Show Gin binding and structured logs (no `fmt.Println`).  
6. Load port / JWT secret from env; ship `.env.example` only.  
7. Preview bcrypt register and JWT as idea-only — do **not** lock student routes.  
8. Live: missing student → 404. Live: one slog JSON line.  
9. Lab until the gate is green. Register is stretch.

---

## Slide 1 — Title

**On screen:** Week 9, Day 1 — Errors, wrapping, validation, slog — and a light register/login preview. Still no Postgres.

**Say (simple):**  
Week 8 gave us a repository. Today we stop returning “maybe empty” and start returning real **errors**. Clients get the same JSON shape. Operators get slog lines. Postgres still waits.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **ErrNotFound → 404 · slog · .env.example**.  
3. Tell them: no database this week; restart still clears memory.

**Do:** Confirm the week-9 starter (or a volunteer week-8 API) builds and `GET /health` returns 200 before class starts.

```bash
cd docs/week-09-day-01/starter/backend
go run ./cmd/server
```

---

## Slide 2 — Since last week

**On screen:** Repo owns the map. Handlers own HTTP status.

**Explain simply:**
- Create / list / get should still be green through `StudentRepository`.  
- Last week `GetByID` used `ok == false` when the id was missing.  
- Today we replace that bool with a real `error` value — and we log properly.  
- JWT middleware can wait. Register/login is optional stretch. Student routes stay open.

**Ask:** “What does `ok == false` mean in GetByID? Why not panic?”  
Answer: the student is missing. Panic would crash a normal 404 case.

**Steps:**
1. Spot-check one volunteer: create, list, get an existing id.  
2. Spend the first 10 minutes only on broken week-8 extracts. After that, move on.  
3. Tell the room: today’s new work is error values + logs.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 9 works, you can…

**Contract with the class (read aloud):**
1. Treat `error` as a value; use a sentinel `ErrNotFound`.  
2. Wrap with `%w`; check with `errors.Is` / `errors.As`.  
3. Never panic in an HTTP handler — return `{"error":"..."}`.  
4. Validate with Gin `binding`; log 5xx with `log/slog`.  
5. Load config from env (`.env.example`, never commit secrets).

**Say:** The lab gate is missing student → **404 JSON**. Homework adds slog + `.env.example`. Auth register is stretch, not the gate.

**Steps:**
1. Read the five outcomes aloud.  
2. Point: lab today, homework after, stretch only if 404 mapping is already done.

---

## Slide 4 — Software engineering frame

**On screen:** Errors are part of the API contract.

**Explain:**
- Clients and operators need predictable JSON and logs.  
- A panic is a bug, not a status code.  
- Same shape everywhere: `{"error":"student not found"}`.  
- **4xx** = client problem. **5xx** = our problem — and we **log** it.  
- Secrets live in environment variables, not in git.

**Board line:** *Same JSON. 4xx vs 5xx. Log 5xx. Secrets in env.*

**Steps:**
1. Write the JSON contract on the board and leave it up for the lab.  
2. Write the table: `404` / `400` / `500`.  
3. Say: “If the body shape changes per handler, clients cannot parse failures.”

---

## Slide 5 — error as a value

**On screen:** The second return is the handshake.

```go
s, err := repo.GetByID(id)
if err != nil {
    // decide: 404, 400, or 500 — do not panic
    return
}
c.JSON(http.StatusOK, s)
```

**Explain simply:**
- Go functions often return `(value, err)`. The second value is a handshake: “did this work?”  
- Ignoring `err` with `_` needs a spoken reason. In handlers there is no good reason.  
- `error` is an interface: anything with `Error() string`.  
- Connect this to weeks 6–7 multiple returns. Same idea, now for HTTP.

**Steps:**
1. Read the snippet line by line.  
2. Ask: “What should the handler do on `err != nil`?” → pick a status; send JSON; return.  
3. Ask one pair: “Show me `_ = repo.Create(...)` — would you merge that?” → no.

---

## Slide 6 — Sentinel vs custom

**On screen:** Name the expected failures.

```go
var ErrNotFound = errors.New("not found")

// later, richer:
type ValidationError struct { Field, Msg string }
func (e ValidationError) Error() string { return e.Field + ": " + e.Msg }
```

**Explain:**
- **Sentinel:** a package-level `var ErrX = errors.New(...)`. Compare with `errors.Is`.  
- **Custom type:** use when you need fields (which input failed). Unwrap with `errors.As`.  
- This week’s lab uses a **sentinel** `ErrNotFound`.

**Say:** “not found” is a named, expected failure. Callers should be able to ask: is this that failure?

**Steps:**
1. Open `starter/backend/internal/apperrors/errors.go` on the projector.  
2. Point at `ErrNotFound` (and mention `ErrConflict` only as the register stretch).  
3. Say: prefer the sentinel for not-found this week. Skip custom validation types unless someone asks.

---

## Slide 7 — Wrapping

**On screen:** `%w`, `Is`, and `As`.

```go
if err != nil {
    return fmt.Errorf("get student %d: %w", id, err)
}
if errors.Is(err, apperrors.ErrNotFound) {
    c.JSON(404, gin.H{"error": "student not found"})
    return
}
```

**Explain simply:**
- `%w` keeps the chain so callers can still **see** the root cause.  
- `%v` / `%s` turn the error into text and **break** `errors.Is`.  
- Add context (which id). Keep the cause.

**Live one wrap + Is.** Skip `errors.As` unless someone asks.

**Steps:**
1. Open `student_repository.go` `GetByID` — it returns `fmt.Errorf("student %d: %w", id, apperrors.ErrNotFound)`.  
2. Open the handler: `errors.Is(err, apperrors.ErrNotFound)` → 404.  
3. Ask: “If the repo used `%v`, would the handler still get 404?” → usually no; it would fall through to 500.

---

## Slide 8 — HTTP mapping

**On screen:** Repo returns errors · handler picks status.

| Case | Status |
| --- | --- |
| `errors.Is(err, ErrNotFound)` | **404** |
| Bad input / bind failure | **400** |
| Anything unexpected | **500** + `slog.Error` |
| `panic(err)` inside a Gin handler | **never** |

**Explain:**
- The repository does **not** know HTTP. It returns `error`.  
- The handler is the only place that picks status codes.  
- Leave this table on the board for the lab.

**Steps:**
1. Copy the three-row map onto the board.  
2. Room walk later: ask “404 or 500?” for a missing student. Answer must be **404**.  
3. Say: panic is not a mapping.

---

## Slide 9 — Validation

**On screen:** Reject junk before it hits the repo.

```go
type CreateStudentRequest struct {
    FirstName string `json:"first_name" binding:"required"`
    Email     string `json:"email" binding:"required,email"`
    Course    string `json:"course" binding:"required"`
}
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(400, gin.H{"error": "invalid request"})
    return
}
```

**Explain:**
- Bind **before** the repository runs.  
- Match this repo’s `RegisterRequest` / `CreateStudentRequest` style.  
- A clear `"invalid request"` is enough today. Dumping raw validator text is optional polish.

**Steps:**
1. POST a student with missing `email`.  
2. Show **400** and JSON, not a panic.  
3. Say: “The repo should never see this body.”

```bash
curl -s -i -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada"}'
```

---

## Slide 10 — slog

**On screen:** Structured logs, not `fmt.Println`.

```go
slog.Info("student created", "student_id", s.ID)
slog.Error("create failed", "err", err)
```

**Explain simply:**
- slog writes a **level**, a **message**, and named **attrs**.  
- Production uses a JSON handler: machines can search `err` and `student_id`.  
- Log 5xx with enough context to replay. **Never log passwords.**  
- Homework: kill leftover print debugging.

**Steps:**
1. Open `cmd/server/main.go`. Point at `slog.SetDefault(... JSONHandler ...)`.  
2. Say: set the default logger **once** in `main`.  
3. Tell them they will see a JSON line in the terminal during the live demo.

---

## Slide 11 — Config

**On screen:** Environment, not hard-coded secrets.

```go
type Config struct {
    Port      string
    JWTSecret string
}
// godotenv.Load() optional; os.Getenv wins
// ship .env.example — never commit .env
```

**Explain:**
- Port comes from `PORT`. If empty, default **8080**.  
- `JWT_SECRET` can live in the struct now. We do **not** sign real JWTs as the lab gate.  
- DB vars can appear later; we still do **not** connect Postgres this week.  
- `.env.example` in git. `.env` gitignored.

**Steps:**
1. Open `internal/config/config.go` and `.env.example`.  
2. Point: placeholders only — `JWT_SECRET=change-me-in-real-deployments`.  
3. Ask: “Is `.env` allowed in the PR?” → no.

---

## Slide 12 — Auth · light

**On screen:** Hash passwords. Sign a string later.

**Explain simply:**
- `bcrypt`: store a **hash**, never the password.  
- JWT: a signed claim string. Middleware can wait until week 15 if the room is slow.  
- Prefer `POST /api/register` (+ login) **without** locking student routes yet.

**This is a pace valve.** If error mapping is behind, skip live register.

**Steps:**
1. Say: “In-memory users are enough for the stretch.”  
2. Do not demo JWT middleware today.  
3. If the room is behind on 404s, say “stretch after the gate” and move to the milestone.

---

## Slide 13 — JWT preview

**On screen:** One slide — then stop.

```text
// idea only: header.payload.signature
// payload might carry user_id + exp
// verify signature with JWT_SECRET from config
```

**Explain:**
- Product story: login returns a token; **later** middleware checks it.  
- Do **not** protect `/api/students` today unless the room is flying.  
- Week 15 is the full lock.

**Steps:**
1. Spend **one slide**. Do not live-code JWT signing.  
2. If useful, open `models/user.go` and show `LoginRequest` / password hash `json:"-"`.  
3. Starter login returns a placeholder message: `login ok (JWT wiring comes later)`. Say that out loud so nobody thinks Bearer is done.

**Say:** Preview only. Stop here.

---

## Slide 14 — SMS milestone

**On screen:** Consistent errors + logs.

```text
GET /api/students/:id missing → 404 {"error":"student not found"}
Unexpected repo failure → 500 + slog.Error
Optional: POST /api/register (in-memory users)
```

**Explain:**
- Files to teach toward: `auth_handler.go` (stretch), `models/user.go`, `config/config.go`.  
- Still no Postgres. Restart still clears memory.

**Steps:**
1. Board two columns: **Lab** vs **Stretch**.  
2. Lab: 404 / 400 / 500 + slog + health green.  
3. Stretch: register (+ login placeholder).

---

## Slide 15 — Live demo: ErrNotFound

**On screen:** Sentinel from repo → 404 in handler.

```go
// repository
if !ok { return models.Student{}, apperrors.ErrNotFound }

// handler
if errors.Is(err, apperrors.ErrNotFound) {
    c.JSON(404, gin.H{"error": "student not found"})
    return
}
slog.Error("get student", "id", id, "err", err)
c.JSON(500, gin.H{"error": "internal error"})
```

**Explain simply:**  
The repository names the miss (`ErrNotFound`, often wrapped with `%w`). The handler asks `errors.Is`. If it matches, the client gets **404** JSON. Anything else is **500** plus a slog line. Missing student is expected — it is not a crash.

**Do this live. Do not skip.**

**Steps:**
1. Start the starter server if it is not already up.  
2. Create one student so list is not empty.  
3. Curl a missing id:

```bash
curl -s -i localhost:8080/api/students/999
```

4. Show status **404** and body `{"error":"student not found"}`.  
5. Open two files only: repository `GetByID` (wrap with `%w`) and handler `GetByID` (`errors.Is`).  
6. Mention the 500 path: unexpected error → `slog.Error` + `{"error":"internal error"}`. Do not panic.

**After:** “Your lab is this mapping on **your** GetByID.”

---

## Slide 16 — Live demo: slog + config

**On screen:** JSON logs and `.env.example`.

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
cfg := config.Load()
r.Run(":" + cfg.Port) // default 8080
```

```text
# .env.example
PORT=8080
JWT_SECRET=change-me
```

**Explain simply:**  
Logs should look like JSON: a level, a message, and named fields. The port comes from config, default 8080. Git gets `.env.example` with placeholders. Real secrets stay out of the repo.

**Steps:**
1. Watch the server terminal. Create a student or hit a path that logs `slog.Info`.  
2. Point at **one JSON log line** (`level`, `msg`, attrs).  
3. Open `.env.example`. Say placeholders only.  
4. If `.env` exists locally, show `.gitignore` so it never lands in git.  
5. Optional: `PORT=9090 go run ./cmd/server` and curl `:9090/health` — then put it back on 8080.

Keep this under 5 minutes.

---

## Slide 17 — Live demo · stretch: Register

**On screen:** `POST /api/register` in memory.

```text
bcrypt hash → store User (password_hash omitted in JSON)
conflict on duplicate username → 409
Do not protect student routes yet
```

**Explain simply:**  
Register stores a bcrypt hash, not the password. A second register with the same username is **409**. Student routes stay open — this is a preview, not the week-15 lock.

**Skip live if the ErrNotFound lab needs the rest of class.**

**Steps (only if time):**
1. Point at `AuthHandler.Register` in the starter.  
2. Register once:

```bash
curl -s -X POST localhost:8080/api/register \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","username":"ada","email":"ada@example.com","password":"secret1"}'
```

3. Register the same username again → **409** `{"error":"username already exists"}`.  
4. GET `/api/students` still works **without** a token. Say that on purpose.

**Never** log the password. Never echo it in JSON.

---

## Slide 18 — Lab · rest of class

**On screen:** Done when all of this is true.

**Explain simply:**  
The lab is green when a missing student is 404 JSON, bind failures are 400, unexpected errors are 500 with slog, and health still works. Register is extra.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] `ErrNotFound` defined; repo returns it for missing students  
- [ ] Handler maps not-found → 404; unexpected → 500 + slog  
- [ ] Bind failures → 400 with `{"error":...}`  
- [ ] No panics on the student paths  
- [ ] Health still green; PR started  

**Steps:**
1. Put the gate on the board. Register is **stretch**.  
2. Students: copy or adapt the starter mapping; do not panic.  
3. Smoke:

```bash
curl -s localhost:8080/api/students/999
# expect 404 {"error":"student not found"}
curl -s localhost:8080/health
```

4. Instructor walk: “404 or 500?” Must be 404. Look for `errors.Is` before generic 500.

---

## Slide 19 — Homework

**On screen:** `slog` + `.env.example`

**Explain / give them the checklist from `homework.md`:**
1. Replace `fmt.Println` debugging with `slog` (`Info` / `Error` + attrs like `student_id`, `err`).  
2. Add `.env.example` (`PORT`, `JWT_SECRET` placeholders). Keep `.env` gitignored.  
3. Wire `internal/config` so the server port comes from env (default `8080`).  
4. PR shows a sample JSON log line for a 5xx or create path.  
5. Stretch: in-memory register (+ login token if ready). Do **not** protect student routes yet.

**Steps:**
1. Open the homework sheet. Fill the due date if you use the blank.  
2. Say: lab mapping must **stay** green in the homework PR.

---

## Slide 20 — Next session

**On screen:** Week 10 — goroutines and the scheduler.

**Explain:**
- Next week: concurrency vs parallelism; `go f()`.  
- Why handlers must not fire-and-forget without a plan.  
- Bring **clean error mapping and slog**.  
- **Do not teach channels today.**

**Steps:**
1. One minute preview only.  
2. Remind: week 10 cold-call will be “what is a goroutine?”

---

## Slide 21 — Words to keep

**On screen:** Sentinel · Wrap · slog · Config.

**Explain simply:**  
These four words should be sayable next week without looking at the slides.

**Oral quiz (keep it light):**
- **Sentinel** — “How do we compare it?” → `errors.Is`  
- **Wrap** — “Which verb in `fmt.Errorf`?” → `%w`  
- **slog** — “What do we log on 5xx?” → Error + attrs, never passwords  
- **Config** — “What file is allowed in git?” → `.env.example` only

**Steps:**
1. Four quick questions, two students each.  
2. Correct any `%v` vs `%w` mix-up immediately.

---

## Slide 22 — Layout reminder

**On screen:** Where the new files live.

```text
backend/
  .env.example
  cmd/server/main.go
  internal/config/config.go
  internal/apperrors/errors.go      # ErrNotFound
  internal/models/{student,user}.go
  internal/repository/...
  internal/handlers/{student,auth}.go
```

**Say:** Auth handler is optional for the lab gate. Their SMS stays in their fork; the starter is the shape to copy.

**Steps:**
1. Open the starter tree once on the projector.  
2. Point at `apperrors/errors.go` and `handlers/student.go` — the two files that unlock 404 mapping.

---

## Slide 23 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not Postgres — users/students still in memory.  
- Not full auth middleware on every route.  
- Not a logging platform — stdout JSON is enough.  
- Not panicking “to be honest” in handlers.

**Steps:**
1. Keep the spiral honest.  
2. If someone asks about Docker or JWT lock: “later weeks.”

---

## Slide 24 — Safety

**On screen:** Secrets and passwords.

**Say (simple):**  
Passwords and JWT secrets stay out of git and out of logs. Format the code. Do not commit binaries.

**Three rules:**
1. Never commit `.env` or real JWT secrets.  
2. Never log raw passwords or full tokens.  
3. `gofmt`; no binaries in git.

**Steps:**
1. Quick — under 1 minute.  
2. Ask: “If `.env` is in the PR, what do we do?” → remove it, rotate the secret.

---

## Slide 25 — Review bar

**On screen:** Instructor merges when…

**Explain simply:**  
Merge needs proof: 404 JSON for a missing student, 500 + slog for server bugs, and no `.env` in git.

1. Missing student → 404 JSON, not panic / empty 200  
2. Unexpected errors → 500 + slog (evidence in PR)  
3. `.env.example` present; `.env` absent from git  
4. gofmt clean; PR describes error mapping  

**Steps:**
1. Collect PR URLs.  
2. Reject panics on missing student.  
3. Reject committed `.env`.

---

## Slide 26 — Questions

**On screen:** Questions.

**Say (simple):**  
Answer questions, then go live on 404, then lab. Register waits until the mapping works.

**Steps:**
1. Live `ErrNotFound` → 404 if you have not already.  
2. Show one slog JSON line.  
3. Lab until the gate is green.  
4. Stretch register only after 404 mapping works.

**Do:** Leave the 404/400/500 table on the board while they code.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
cd docs/week-09-day-01/starter/backend
go run ./cmd/server

curl -s localhost:8080/health

# Create
curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","course":"SE"}'

# Missing → 404
curl -s -i localhost:8080/api/students/999

# Bad bind → 400
curl -s -i -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada"}'

# Stretch register
curl -s -X POST localhost:8080/api/register \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","username":"ada","email":"ada@example.com","password":"secret1"}'
```

**Files to open (max three):**
1. `internal/repository/student_repository.go` — wrap with `%w`  
2. `internal/handlers/student.go` — `errors.Is` → 404; else 500 + slog  
3. `cmd/server/main.go` — JSON slog + `config.Load()`

**Troubleshooting (room walk):**

| Symptom | Fix |
| --- | --- |
| Missing id still 200 / empty | Repo must return `ErrNotFound` |
| Always 500 on missing | Map with `errors.Is` before generic 500 |
| `errors.Is` false after wrap | Use `%w`, not `%v` / `%s` |
| Panic in handler | Return JSON; never `panic(err)` |
| slog not JSON | `slog.NewJSONHandler(os.Stdout, nil)` |
| Secrets in git | Remove; gitignore; rotate |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week-8 create / list / get still work  
2. [ ] `ErrNotFound` defined; repo returns it when missing  
3. [ ] Handler `errors.Is` → 404 JSON  
4. [ ] Bad JSON / bind → 400  
5. [ ] Unexpected path → 500 + slog; no panic  
6. [ ] `GET /health` → 200  
7. [ ] PR started  
8. [ ] Homework plan: slog + `.env.example` + `internal/config`  
9. [ ] Stretch (optional): in-memory register  

---

## Appendix C — Q&A

**Q: Must we add Postgres?**  
A: No. Still in memory. Restart clears data.

**Q: Must we protect student routes with JWT?**  
A: No. Preview only. Middleware is week 15 (or later if the room is slow).

**Q: Is register required to pass the lab?**  
A: No. Stretch. 404 mapping is the gate.

**Q: Can we panic on missing students “just this once”?**  
A: No. 404 JSON.

**Q: `%v` or `%w`?**  
A: `%w` if a caller must still `errors.Is` the cause.

**Q: Should we log the password on failed login?**  
A: No. Never log raw passwords or full tokens.

**Q: What if `.env` is missing?**  
A: Fine. `config.Load` defaults port to 8080. Do not commit `.env`.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| HTTP map 404 / 400 / 500 (slide 8) | JWT deep-dive (keep slide 13 to 30 seconds) |
| Live missing id → 404 (slide 15) | Live register (slide 17) |
| Wrap + `errors.Is` | Custom `ValidationError` / `errors.As` |
| Lab gate | Extra slog dashboards talk |

Never skip: **404 vs 500** and the **live missing-id curl**.

---

*Teaching aid for Week 9 Day 1 presentation — use beside the slides, not instead of them.*
