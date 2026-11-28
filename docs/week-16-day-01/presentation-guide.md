# Week 16, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-16-day-01.html` (26 slides)  
**Theme:** Review, Go design, refactor, demo — polish and ship.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–5 | Bridge, outcomes, rubric |
| Polish + design | 6–10 | Errors, refactor, Go idioms |
| Demo setup | 11–13 | Compose stretch, format, milestone |
| Live + lab | 14–18 | Model demo, refactor win, self-review, pitfalls, gate |
| Close | 19–26 | Portfolio, vocabulary, limits, grading, Q&A |

**One sentence for the day:** Ship is a review, not a feature dump — polish what you have, then walk someone through it in 8–10 minutes.

**Class flow (big steps for the day)**

1. Remind everyone what already works (login → list students).  
2. Walk the 8-point review rubric.  
3. Do two short polish passes (errors/logs, then naming/JSON).  
4. Name a few Go design ideas in plain English.  
5. Show one model demo with a timer (you go first).  
6. Students self-review + one small refactor.  
7. Rehearse, then student demos.  
8. Leave a portfolio README; no homework after the demo.

---

## Slide 1 — Title

**On screen:** Week 16, Day 1 — Review, Go design, refactor, demo.

**Say (simple):**  
This is the last week. We are **not** adding a big new feature. We polish the SMS you already built, then each person/team demos for 8–10 minutes.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **Polish → Demo → Merge → README**.  
3. Tell them the goal is a portfolio story, not perfection.

**Do:** Confirm Postgres + backend still start on the projector machine before class starts.

---

## Slide 2 — Since last week

**On screen:** Auth works. Today we ship the portfolio version.

**Explain simply:**
- Week 15: JWT login, Bearer on student routes, CORS, React login.
- That path should still work. Today we clean it and explain it.
- Capstone = **demo + merge `main` + short retrospective** (what you’d do in a v2).

**Ask:** “Who can still register → login → list students?”  
If someone is broken, fix that first — don’t start demos on a dead path.

**Steps:**
1. Spot-check one volunteer live (30–60 seconds).  
2. Tell the room: broken auth is today’s first fire, not “later.”

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 16 works, you can…

**Contract with the class (read aloud):**
1. Score your own PR with the course rubric.  
2. Fix errors/logging and keep one JSON error shape.  
3. Say one Go design choice in plain English (not buzzwords).  
4. Give an 8–10 minute demo of SMS end-to-end.  
5. Leave a portfolio README and 2–3 honest v2 ideas.

**Say:** Passing today is clarity + a working walkthrough. New endpoints are optional stretch, not the gate.

---

## Slide 4 — Software engineering frame

**On screen:** Ship is a review, not a feature dump.

**Explain:**
- Quality bar (from COURSE.md): layers, errors/logs, tests, Postgres, README, no secrets.
- After the demo there is **no weekly homework** — only the portfolio README.
- Docker Compose is stretch. Local `go run` + Postgres is enough to pass.

**Board line:** *Review beats features.*

**Steps:**
1. Point at the quality bar list.  
2. Explicitly say: “Compose will not block your demo grade.”

---

## Slide 5 — Rubric (8 points)

**On screen:** Code review checklist (weeks 8–16).

**Explain each point in one line:**

| # | Check | Plain English |
| --- | --- | --- |
| 1 | Builds + `gofmt` | Code compiles; formatting is clean |
| 2 | Errors + logs | Failures return errors and get logged; no panic on bad input |
| 3 | No secrets | No real passwords / JWT secrets in git |
| 4 | Status codes | 400/401/404/500 mean what they say |
| 5 | Parameterized SQL | Always `$1`, never string-concat user input |
| 6 | Go names | Idiomatic names (`MixedCaps`, clear nouns/verbs) |
| 7 | Tests | At least the tests from recent weeks still run |
| 8 | PR description | Says *what* changed and *why* |

**Steps (live):**
1. Open one volunteer PR (or their latest commit).  
2. Tick green/red on the projector for 3–4 items only (don’t spend 20 minutes).  
3. Tell everyone: “You will do the full list yourself in the lab.”

---

## Slide 6 — Pass 1: Errors and logging

**On screen:** Prefer `slog` + JSON `{"error":"..."}`.

**Explain simply:**
- Bad input → return an error response; **do not panic**.  
- Server bugs → log with `slog.Error`, send a safe message to the client.  
- Do not print passwords or full DB errors to the browser.  
- At package boundaries, wrap with `%w` so `errors.Is` still works.

**Before / after (say it):**

```text
Before: panic, or c.String(500, err.Error())
After:  slog.Error(...) + c.JSON(500, {"error":"internal error"})
```

**Steps:**
1. Open one student handler that still uses `fmt.Println` or `c.String` for errors.  
2. Change it live to the after shape.  
3. Hit the endpoint once so they see JSON, not a panic stack.

---

## Slide 7 — Pass 2: Refactor

**On screen:** Naming, dead code, one JSON shape.

**Explain:**
- Delete unused handlers and big commented blocks.  
- One error JSON shape everywhere: `{"error":"..."}`.  
- Rename vague names (`data`, `tmp`, `Handle`).  
- Run `gofmt` and `go vet` before you demo.

**Steps for students (give them this recipe):**
1. Search for `c.String` and `fmt.Println` in handlers.  
2. Search for commented-out old code → delete if unused.  
3. Pick one bad name → rename.  
4. Run:

```bash
gofmt -w .
go vet ./...
go test ./...
```

5. Commit: `refactor: consistent JSON errors` (or similar).

---

## Slide 8 — Go design (idioms first)

**On screen:** Idioms first — SOLID only as a lens.

**Say (simple):**  
We care about clear Go, not memorizing SOLID letters. Use SOLID only if it helps you explain a choice.

**Five ideas in plain English:**

1. **Small interfaces** — depend on only the methods you need.  
2. **Composition** — build bigger types from smaller ones; don’t invent inheritance trees.  
3. **Accept interfaces, return structs** — functions take interfaces; constructors return concrete types.  
4. **Package clarity** — handlers handle HTTP; repository talks to DB.  
5. **A little copying beats a little dependency** — don’t add a package for 10 lines.

**Do not:** Quiz “what does the L in SOLID stand for?”

**Ask:** “Where in your SMS do you already accept an interface?” → often the store/fake from week 13.

---

## Slide 9 — Example: accept interfaces, return structs

**On screen:** `StudentStore` + `NewStudentHandler`.

**Explain:**
- Interface = “anything that can List/Create students.”  
- Production passes `*StudentRepository` (Postgres).  
- Tests pass a fake (week 13).  
- Constructor still returns `*StudentHandler` (concrete).

**Steps:**
1. Open their (or starter) handler constructor on the projector.  
2. Point: interface in, concrete out.  
3. One sentence: “This is why tests don’t need a real database.”

---

## Slide 10 — Example: package clarity

**On screen:** `cmd/server` + `internal/...` tree.

**Explain simply:**
- `cmd/server` = start the app only.  
- `handlers` = HTTP in/out.  
- `repository` = SQL / storage.  
- `middleware` = cross-cutting (JWT).  
- `models` = shapes.  
- `config` / `database` / `utils` = shared wiring.

**Rule of thumb:** If you don’t know which folder a file belongs in, the responsibility is still muddy — fix that before adding folders.

**Steps:**
1. Show their tree for 30 seconds.  
2. Ask: “Where would a new `AuditLog` write go?” (repository, not handler).

---

## Slide 11 — Stretch: Docker Compose

**On screen:** `api + postgres` sketch.

**Say:** Nice to have. **Not required to pass.**

**When it helps:** “One command boots DB + API” for a hiring manager.

**When to skip:** If Docker is slow or broken today — demo with local Postgres.

**Steps (only if time):**
1. Open `docs/week-16-day-01/starter/docker-compose.yml`.  
2. Say: “You still need a real Dockerfile for `api`; this is a sketch.”  
3. Move on — do not debug Docker during demo hour.

---

## Slide 12 — Demo format (8–10 minutes)

**On screen:** Timed agenda.

**Give them this script (also in `starter/demo-kit/demo-script.md`):**

| Time | What you do |
| --- | --- |
| 0:00–1:00 | What SMS is + your stack (Go, Gin, Postgres, JWT, React) |
| 1:00–4:30 | Live path: health → register → login → list/create (Postman or React) |
| 4:30–7:00 | Code tour: route → middleware → handler → repository SQL |
| 7:00–8:30 | Tests/CI + one design choice |
| 8:30–10:00 | v2 retrospective (2–3 bullets) — then **stop** |

**Rules:**
- Hard stop at 10:00. Questions after.  
- Prefer a short clear path over five half-broken features.  
- Backup if React dies: Postman only.

**Steps for you:**
1. Put a visible timer on screen.  
2. Tell them you will model this next.

---

## Slide 13 — Milestone

**On screen:** Demo + merged `main` + retrospective.

**Explain:**
1. **Demo** — working auth → protected students → Postgres.  
2. **Merge** — PR into their `main` (or clearly merge-ready).  
3. **Retrospective** — honest v2 (pagination, OpenAPI, refresh tokens, better Students UI…).

**Say:** Portfolio, not perfection. A stub Students page is OK if the API story is clear.

---

## Slide 14 — Live demo: instructor model

**On screen:** Show an 8-minute walkthrough once.

**You do this for real** — students watch the clock with you.

**Steps (follow exactly):**
1. Start timer at 8:00 (or 10:00).  
2. One sentence product + stack.  
3. Live calls:

```bash
curl -s localhost:8080/health
# register → login → copy token
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/students
```

4. Open two files only: `auth_middleware.go` (or equivalent) and student repository SQL.  
5. Run `go test ./...` (or show CI green).  
6. Say two v2 ideas.  
7. Stop when the timer hits — even mid-sentence if needed (teaches the hard stop).

**After:** “That is the shape. Shorter is fine; longer is not.”

---

## Slide 15 — Live demo: one refactor win

**On screen:** One inconsistent error → one shape.

**Steps:**
1. Find a handler that still does `c.String(500, err.Error())` (or invent a tiny bad example).  
2. Change to:

```go
slog.Error("list students", "err", err)
c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
```

3. Re-hit the route → JSON body.  
4. Say: “Do this same pass across your handlers before you demo.”

Keep this under 3 minutes.

---

## Slide 16 — Live lab: self-review

**On screen:** Score yourself on the 8-point rubric.

**Path:** `docs/week-16-day-01/starter/review-lab/checklist.md`

**Steps for students:**
1. Open the checklist.  
2. For each of the 8 rows: pass / fail + one note.  
3. Pick the **easiest red item** and fix it now (15–25 minutes silent).  
4. Pair share (2 minutes each): “My one fix was…”

**Instructor walk:** Look for secrets in git and missing Bearer protection first — those sink demos.

---

## Slide 17 — Pitfalls

**On screen:** What sinks a final demo.

**Explain each with a fix:**

| Pitfall | Fix |
| --- | --- |
| Empty DB on demo machine | Register live; don’t rely on yesterday’s data |
| Secrets in README | Env **names** only |
| Ten features, no story | One path: login → list → one create |
| Can’t explain Copilot code | Don’t show it; show code you own |
| Overtime | Cut features; keep the request→DB story |

**Ask:** “What’s your backup if React fails?” → Postman.

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

**Gate checklist (also on lab sheet):**
- [ ] Self-review checklist completed  
- [ ] At least one refactor landed (errors/JSON/naming)  
- [ ] Demo script rehearsed once with a timer  
- [ ] Portfolio README draft exists  
- [ ] Backup path ready (Postman)

**Steps:**
1. Put the gate on the board.  
2. Remaining class time = rehearse + start demos (demos may continue next session).

---

## Slide 19 — Portfolio README

**On screen:** README a hiring manager can run.

**Must include (template: `starter/demo-kit/PORTFOLIO_README.md`):**
1. What SMS is (2–3 sentences)  
2. Stack  
3. How to run (Postgres, API, frontend)  
4. Env var **names** (no real secrets)  
5. Example `curl`s  
6. One-line architecture  
7. Tests / CI note  
8. v2 list (≤3 bullets)

**Steps for students:**
1. Copy the template into their repo README (or `PORTFOLIO.md`).  
2. Replace placeholders with their real commands.  
3. Ask a classmate to follow the README cold — if they can’t start the API, fix the README.

---

## Slide 20 — Words to keep

**On screen:** Layer · Idiom · Retrospective · Portfolio.

**Oral quiz (keep it light):**
- **Layer** — “Where does SQL live?” → repository  
- **Idiom** — “Accept interfaces, return…” → structs  
- **Retrospective** — “Name one v2 idea that isn’t an apology.”  
- **Portfolio** — “What makes a README useful?” → runnable steps

---

## Slide 21 — Layout reminder

**On screen:** Where week-16 materials live.

```text
docs/week-16-day-01/starter/
  review-lab/checklist.md
  refactor-lab/
  demo-kit/demo-script.md
  demo-kit/PORTFOLIO_README.md
  docker-compose.yml          # stretch
```

**Say:** Their SMS code stays in their fork. These files are teaching aids — copy what helps.

**Steps:** Open the folder once on the projector so nobody asks “where is the checklist?” later.

---

## Slide 22 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not Kubernetes / microservices.  
- Not a second React course.  
- Not grading SOLID letter-by-letter.  
- Not requiring Docker Compose to pass.

Keep the spiral honest to the end.

---

## Slide 23 — Safety

**On screen:** Still true on demo day.

**Three rules:**
1. No real JWT secrets or DB passwords in git.  
2. Never log passwords.  
3. AI policy: you may use Copilot/ChatGPT — you must explain every line you show.

**Ask:** “If I point at this function, can you explain it without reading comments?” If no → don’t demo that file.

---

## Slide 24 — Review bar (instructor sign-off)

**On screen:** Instructor signs off when…

1. Demo tells a clear **request → middleware → handler → repo → DB** story.  
2. Rubric is mostly green (honest notes on any red).  
3. `main` is merged or merge-ready with a README.  
4. v2 retrospective is spoken aloud.

**Say:** This is where most of the final SMS 25% lives — the oral walkthrough matters.

---

## Slide 25 — Grading reminder

**On screen:** Final SMS (weeks 14–16) = 25%.

**Explain:**
- Postgres + auth + README + oral walkthrough.  
- Weekly PRs (weeks 4–15) already banked their share.  
- Professionalism (5%): pairing, review comments, honesty about AI code.

**No surprises.** If they can demo the path and explain it, they are in good shape.

---

## Slide 26 — Questions

**On screen:** Questions → then self-review → refactor → rehearse → demo.

**Close with steps for the rest of class:**
1. Fill the checklist (10–15 min).  
2. Land one refactor (15–25 min).  
3. Rehearse with a phone timer once (10 min).  
4. Start demos in the published order.

**Do:** Publish the demo order list now (names/teams + approximate times).

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
cd backend
gofmt -l .
go test ./...
# set .env (DB_* + JWT_SECRET), migrate if needed
go run ./cmd/server

# During model demo — keep Postman/curl ready
curl -s localhost:8080/health
# register / login / Bearer list  (see starter/demo-kit/demo-script.md)

# Visible timer on projector. Hard stop.
```

**Files to open (max two):**
1. Auth middleware (Bearer → `user_id`)  
2. Student repository (SQL with `$1`)

---

## Appendix B — Student day checklist (print / share)

1. [ ] Login → list students works on my laptop  
2. [ ] Rubric self-score done  
3. [ ] One refactor committed  
4. [ ] Demo script rehearsed once  
5. [ ] Portfolio README draft  
6. [ ] Postman backup ready  
7. [ ] Demo delivered ≤ 10 minutes  

---

## Appendix C — Q&A

**Q: Must we finish `Students.jsx`?**  
A: No. Stub is fine if Postman (or dashboard) shows the API clearly.

**Q: Must Docker Compose work?**  
A: No. Stretch only.

**Q: Can we use Copilot?**  
A: Yes — if you can explain every line you show. If you can’t, it doesn’t count.

**Q: What if my DB is empty on demo day?**  
A: Register a user live. Don’t apologize for two minutes of setup — just do it.

**Q: What if I go over 10 minutes?**  
A: Instructor stops you. Cut features next time; keep the story.

**Q: Do we have homework after the demo?**  
A: No weekly homework. Portfolio README is the closing artifact.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Rubric walk (slide 5) | Deep SOLID talk |
| Instructor 8-min model | Compose stretch |
| Self-review + one refactor | Second live error demo |
| Student demos | Long Q&A between demos |

Never skip: **model demo with timer** + **self-review checklist**.

---

*Teaching aid for Week 16 Day 1 presentation — use beside the slides, not instead of them.*
