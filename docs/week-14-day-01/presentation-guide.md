# Week 14, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-14-day-01.html` (26 slides)  
**Theme:** PostgreSQL, SQL, CRUD, transactions, migrations — the map leaves memory.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 13 + SE frame |
| Core ideas | 5–12 | SQL, install, migrations, pgx, injection, repo, tx |
| Live + lab | 13–18 | Milestone, psql, injection, API persistence, pitfalls, gate |
| Close | 19–26 | Homework, vocabulary, limits, grading, Q&A |

**One sentence for the day:** Persist with pgx and `$1` placeholders — never concatenate user input into SQL.

**Class flow (big steps for the day)**

1. Remind everyone: week 13 tests/fakes stay; the in-memory map is no longer the real store.  
2. Install / confirm Postgres (apt or Docker) and align `.env`.  
3. Create `sms`, apply `001_init.sql`, show `\dt` on the projector.  
4. Walk pgx pool + `$1` / `$2` (and why concat is dangerous).  
5. Run the mandatory `sql-lab` injection demo.  
6. Wire Create/List through Postgres; **restart the server** to prove rows survive.  
7. Lab gate: migration + parameterized CRUD + restart proof.  
8. Assign homework A (users in DB) or documented B; tease week 15 JWT.

---

## Slide 1 — Title

**On screen:** Week 14, Day 1 — PostgreSQL, SQL, CRUD, transactions, migrations.

**Say (simple):**  
Week 13 gave you tests and fakes. Today students **survive a restart** because they live in PostgreSQL — not in a Go map.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **createdb → migrate → `$1` → Create/List → restart**.  
3. Tell them: JWT and React wait until week 15 — today is persistence only.

**Do:** Confirm who has Postgres (apt vs Docker) before anyone codes. Spot-check that the projector machine can reach Postgres.

---

## Slide 2 — Since last week

**On screen:** Green tests. Now persist for real.

**Explain simply:**
- Table-driven tests, httptest, fakes, and the CI habit from week 13 stay.  
- The in-memory map was a teaching scaffold — today it becomes **fake-only** for unit tests / CI without a live DB.  
- Week-12 `context.Context` on repos finally matters: every query takes the request context.

**Ask:** “Who can create a student, restart the server, and still see it?”  
Nobody — until today. That is the day’s proof.

**Steps:**
1. Acknowledge green tests as a win (30 seconds).  
2. Draw: map (dies on restart) → Postgres (survives).  
3. Do not open JWT or frontend talk yet.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 14 works, you can…

**Contract with the class (read aloud):**
1. Explain relational tables vs an in-memory map.  
2. Run `SELECT` / `INSERT` / `UPDATE` / `DELETE` in `psql`.  
3. Connect with a **pgx** pool from Go.  
4. Use only parameterized queries (`$1`, `$2`).  
5. Apply a SQL **migration file** (not a GUI click).  
6. Hit `GET /api/students` and see rows from Postgres.

**Say:** The lab gate later is simpler: Create + List survive a process restart.

**Steps:**
1. Point at the six bullets.  
2. Circle the last one: “That is what we prove live.”

---

## Slide 4 — Software engineering frame

**On screen:** The database is the source of truth.

**Explain:**
- App restarts must not erase students.  
- SQL is the API to that truth.  
- Never concatenate user input into SQL.  
- Course driver: `pgx` (`internal/database`).  
- Homework preview: prefer `users` table + persist register (or document deferral to week 15).

**Board line:** *DB is truth. `$1` is non-negotiable.*

**Steps:**
1. Say the board line aloud.  
2. Explicitly: “ORM and JWT are not today’s grade.”

---

## Slide 5 — Relational DB

**On screen:** Tables, rows, keys.

**Explain simply:**
- Table ≈ typed collection; row ≈ one student or user.  
- `SERIAL` (or identity) for ids; `UNIQUE` on email / username.  
- Foreign keys can wait — this week: `students` (+ `users` in the migration for homework).

**Steps:**
1. Draw one box for `students`, one for `users` on the board.  
2. Label primary keys and unique email/username.  
3. Keep the ERD minimal — no many-to-many today.

---

## Slide 6 — SQL four verbs

**On screen:** SELECT / INSERT / UPDATE / DELETE.

**Explain simply:**
These four verbs are what Go will ask Postgres to do. Same ideas as map Create/List/Update/Delete — but the data lives outside the process.

**On screen shape (say it):**

```sql
SELECT id, first_name FROM students ORDER BY id;
INSERT INTO students (first_name, ...) VALUES ($1, ...);
UPDATE students SET course = $1 WHERE id = $2;
DELETE FROM students WHERE id = $1;
```

**Steps (live, 2–3 minutes):**
1. Open `psql` against `sms` (or a throwaway DB if migration is next).  
2. Insert one row by hand, `SELECT` it, update `course`, optionally `DELETE`.  
3. Bridge: “Go will run these same verbs through pgx with `$1` placeholders.”

---

## Slide 7 — Install

**On screen:** PostgreSQL on Ubuntu + `psql` (or Docker).

**Explain simply:**
Everyone needs a running Postgres and matching `.env` values. Apt or Docker — both OK.

**Ubuntu path:**

```bash
sudo apt install postgresql postgresql-contrib
sudo -u postgres createdb sms
psql -U postgres -d sms
```

**Docker path (from pre-class):**

```bash
docker run --name sms-pg -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:16
```

**Align `.env`** (from `starter/backend/.env.example`):

```text
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=sms
```

**Steps:**
1. Poll the room: apt vs Docker.  
2. Have stragglers finish install while you show the `.env` names on screen.  
3. Do not debug every laptop yet — lab time is for that.

---

## Slide 8 — Migrations

**On screen:** Schema as SQL files — not a GUI click.

**Explain simply:**
A migration is versioned SQL that creates (or changes) tables. Same file on every laptop. Reviewable in a PR. No “I clicked Create Table in a GUI” that nobody else can reproduce.

**Apply:**

```bash
psql -U postgres -d sms -f migrations/001_init.sql
```

From the starter tree that is:

```bash
psql -U postgres -d sms -f docs/week-14-day-01/starter/backend/migrations/001_init.sql
```

**Tables in `001_init.sql`:** `users` + `students`.

**Steps:**
1. Open `001_init.sql` on the projector.  
2. Point at `SERIAL`, `UNIQUE`, `NOT NULL`.  
3. Apply it live once so `\dt` will work on the next slide.  
4. Say: “If you forget this step, Go will scream `relation does not exist`.”

---

## Slide 9 — pgx pool

**On screen:** Pool in `internal/database` — `pgxpool.New` → `Ping` → `Query` / `Exec` / `QueryRow`.

**Explain simply:**
- Pool = shared connections (don’t open a new connection per request by hand).  
- Pass `c.Request.Context()` into repository methods (week 12 payoff).  
- Placeholders are `$1`, `$2` (Postgres / pgx style), not `?`.

**Shape:**

```go
pool, err := pgxpool.New(ctx, dsn)
err = pool.Ping(ctx)
// Exec / Query / QueryRow with $1, $2
```

**Steps:**
1. Open `starter/backend/internal/database/` on the projector.  
2. Point at Connect + Ping.  
3. One sentence: “Handlers never talk to SQL strings directly — repositories do.”

---

## Slide 10 — SQL injection (mandatory)

**On screen:** BAD concat → GOOD `$1`.

**Explain simply:**
Concat lets the user change the *shape* of the query. Placeholders keep input as data — the database never treats the string as SQL keywords.

```go
// BAD
q := "SELECT * FROM students WHERE email = '" + email + "'"
// GOOD
q := "SELECT * FROM students WHERE email = $1"
row := pool.QueryRow(ctx, q, email)
```

**Say:** If someone types `x' OR '1'='1`, the BAD query becomes a different WHERE clause. The GOOD query still has exactly one `$1` and the evil string is only an argument.

**Steps:**
1. Read BAD and GOOD aloud.  
2. Tell them `sql-lab` is next (slide 15) — do not skip that demo.  
3. Rule for the rest of the course: no concat SQL in app paths.

---

## Slide 11 — Repository

**On screen:** Replace the map with SQL.

**Explain simply:**
- `StudentRepository` talks to Postgres with parameterized SQL.  
- Keep the **`StudentStore` interface** from week 13 — fake for unit tests / CI without DB; pgx for real.  
- Handlers stay dumb: bind → call store → JSON.

**Sketch on screen:**

```go
func (r *StudentRepository) GetAll(ctx context.Context) ([]Student, error) {
    rows, err := r.pool.Query(ctx, query) // SELECT ... FROM students
    // ...
}
```

**Steps:**
1. Open `internal/repository/student_repository.go` (and `fake_student.go`).  
2. Point: same interface, two implementations.  
3. Ask: “Why keep the fake?” → unit tests and CI without Postgres.

---

## Slide 12 — Transactions

**On screen:** All succeed or all roll back.

**Explain simply:**
A transaction groups several SQL statements. Either every statement commits, or none of them do. Pattern:

```go
tx, err := pool.Begin(ctx)
defer tx.Rollback(ctx) // no-op after Commit
// Exec A, Exec B
return tx.Commit(ctx)
```

**Sketch:** create student + audit row (audit table optional — pattern matters). Or register-user pieces later.

**Depth limit:** one live Begin/Commit is enough; do **not** teach every isolation level.

**Steps:**
1. Write Begin → work → Commit / Rollback on the board.  
2. Say when you’d use it (two related writes that must not half-apply).  
3. If lab time is tight, cut deeper theory and move to the milestone.

---

## Slide 13 — SMS milestone

**On screen:** Postman hits Postgres.

**Checklist (read aloud):**
1. `createdb sms` → apply `001_init.sql`  
2. Wire `database.Connect` in `main`  
3. `POST /api/students` inserts a row  
4. `GET /api/students` lists from Postgres  
5. **Restart the server** — rows still there

**Say:** Step 5 is the money shot. Without a restart proof, you have not shown persistence.

**Steps for you:**
1. Put the five steps on the board.  
2. Tell them the next three slides are you doing this live.

---

## Slide 14 — Live demo: psql

**On screen:** Create DB, apply migration, SELECT.

**You do this for real** — projector must show tables.

**Steps (follow exactly):**

```bash
createdb sms
psql -d sms -f docs/week-14-day-01/starter/backend/migrations/001_init.sql
psql -d sms -c '\dt'
```

1. Confirm `\dt` lists `students` and `users`.  
2. Optionally: `SELECT * FROM students;` (empty is fine).  
3. Say: “If `\dt` is empty, stop and fix migration before touching Go.”

---

## Slide 15 — Live demo: injection

**On screen:** Concat breaks · `$1` holds.

**Path:** `docs/week-14-day-01/starter/sql-lab`

**Steps:**

```bash
cd docs/week-14-day-01/starter/sql-lab
go test -v ./inject/
```

1. Point at the BAD query text containing `OR '1'='1` (from `BadLookupEmail`).  
2. Show GOOD keeps `$1` and never splices the argument into the SQL string.  
3. Say: “Your Create/List must look like GOOD. If I find concat in a PR, I reject it.”

**Do not skip.** This is the mandatory safety demo of the day.

---

## Slide 16 — Live demo: API + DB

**On screen:** Create → List survives restart.

**Path:** `docs/week-14-day-01/starter/backend`

**Steps:**

```bash
cd docs/week-14-day-01/starter/backend
cp -n .env.example .env   # edit DB_* if needed
go run ./cmd/server
```

In another terminal:

```bash
curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","course":"SE"}'
curl -s localhost:8080/api/students
```

Then:
1. **Ctrl+C** the server.  
2. `go run ./cmd/server` again.  
3. `curl -s localhost:8080/api/students` — Ada is still there.

**Contrast:** week 8 memory wipe on restart.  
**Say:** Unit tests still use the Fake (`go test ./...` needs no DB). Persistence proof needs Postgres.

---

## Slide 17 — Pitfalls

**On screen:** Common week-14 bugs.

**Explain each with a fix (quiz aloud):**

| Bug | Fix |
| --- | --- |
| connection refused | Start Postgres; check `DB_PORT` |
| relation "students" does not exist | Run migration |
| database "sms" does not exist | `createdb sms` (or Docker `POSTGRES_DB`) |
| password authentication failed | Fix `.env` to match real user/password |
| Concat SQL “just for a demo leftover” | Delete it from Create/List/Get |
| `context.Background()` everywhere | Prefer `c.Request.Context()` |
| NULL `date_of_birth` scan error | Pointer / `pgtype` / careful Scan |

**Steps:**
1. Cold-call 3–4 rows: “What’s the fix?”  
2. Room walk later: “Show me the `$1` in Create.”

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

**Gate checklist (put on the board):**
- [ ] Postgres up; `sms` DB exists  
- [ ] Migration applied; `\dt` shows students  
- [ ] Injection BAD vs GOOD understood  
- [ ] Create + List via API hit Postgres  
- [ ] Optional: transaction sketch / users persist  

**Steps:**
1. Remaining class time = students through the gate.  
2. Walk the room: look for concat SQL and missing migrations first.  
3. Stretch only after Create/List + restart works.

---

## Slide 19 — Homework

**On screen:** Users in DB (preferred) or note the defer.

**Prefer A:** Persist `/api/register` into `users` (table already in `001_init.sql`). Parameterized inserts; never log passwords.

**B (only if JWT is the week-15 focus):** Keep users in memory one more week — PR must say why; students already on Postgres.

**PR must include:** migrate steps + “parameterized only.”

**Steps for students:**
1. Choose A or B.  
2. If A: wire register → `users` with `$1`… placeholders.  
3. Document migrate commands in the PR / README.  
4. No real DB passwords in git.

---

## Slide 20 — Next session

**On screen:** Week 15 — Auth, frontend wiring.

**Explain simply:**
- JWT + Bearer middleware; protect student routes.  
- CORS + React app against their API.  
- Bring a working Postgres-backed List/Create.

**Say:** If Create/List still dies on restart tonight, fix that before week 15 — auth on a memory map is a dead end.

**Steps:** One-sentence teaser only; do not demo JWT today.

---

## Slide 21 — Words to keep

**On screen:** Migration · Parameterized · pgx pool · Transaction.

**Oral quiz (keep it light):**
1. **Migration?** → versioned SQL that defines schema.  
2. **Parameterized?** → `$1` placeholders; never concat input.  
3. **pgx pool?** → shared connections to Postgres.  
4. **Transaction?** → commit all or roll back all.

**Steps:** Cold-call four people; correct gently; move on.

---

## Slide 22 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-14-day-01/starter/
  sql-lab/                    # injection BAD vs GOOD
  backend/
    migrations/001_init.sql
    internal/database/        # pgx pool
    internal/repository/      # SQL StudentRepository + fake
    .env.example
```

**Say:** Their SMS fork is where the real work lands. These starter files are teaching aids — copy the pattern.

**Order of work:** Migration first → sql-lab → API Create/List → restart proof.

**Steps:** Open the folder once on the projector so nobody asks “where is sql-lab?” later.

---

## Slide 23 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not JWT / frontend wiring (week 15).  
- Not ORMs — raw SQL with pgx.  
- Not every isolation level.  
- Not production connection-pool tuning.

Keep the spiral honest: persistence + safe SQL today.

---

## Slide 24 — Safety

**On screen:** Still true.

**Three rules:**
1. No real passwords in git — `.env` is local (names only in README).  
2. Parameterized queries only after the injection demo — no concat leftovers.  
3. `gofmt`; no binaries in git.

**Ask:** “If I open your Create handler, do I see `$1`?” If no → fix before the PR.

---

## Slide 25 — Review bar (instructor sign-off)

**On screen:** Instructor merges when…

1. Migration file present and documented.  
2. Students CRUD uses pgx + `$n` placeholders.  
3. List survives process restart.  
4. No string-concat SQL in production paths.

**Reject:** string-built queries in Create / List / Get.

**Say:** Restart proof + `$1` everywhere is most of the week-14 bar.

---

## Slide 26 — Questions

**On screen:** Questions.

**Close with steps for the rest of class / evening:**
1. `createdb sms` (if needed).  
2. Apply `001_init.sql`.  
3. Run `sql-lab` (`go test -v ./inject/`).  
4. Create + List via API, then **restart** and List again.  
5. Start homework A (or document B).

**Do:** Point back at the board gate. Stay for install/migration blockers.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
# Postgres up (apt service or Docker sms-pg)
createdb sms 2>/dev/null || true
psql -d sms -f docs/week-14-day-01/starter/backend/migrations/001_init.sql
psql -d sms -c '\dt'

cd docs/week-14-day-01/starter/sql-lab && go test -v ./inject/

cd docs/week-14-day-01/starter/backend
cp -n .env.example .env
go test ./...          # unit tests use Fake (no DB)
go run ./cmd/server

# During API demo
curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","course":"SE"}'
curl -s localhost:8080/api/students
# Ctrl+C, go run again, GET again — rows remain
```

**Files to open (max three):**
1. `migrations/001_init.sql`  
2. `sql-lab/inject/inject.go` (BAD vs GOOD)  
3. `internal/repository/student_repository.go` (SQL with `$1`)

---

## Appendix B — Student day checklist (print / share)

1. [ ] Postgres running; `.env` matches user/password/db  
2. [ ] `sms` DB exists; `001_init.sql` applied; `\dt` shows students (+ users)  
3. [ ] `sql-lab`: `go test -v ./inject/` understood (BAD vs GOOD)  
4. [ ] `POST /api/students` inserts; `GET /api/students` lists from Postgres  
5. [ ] Server restarted — List still shows the row  
6. [ ] No string-concat SQL in Create/List/Get  
7. [ ] Homework A started (users persist) **or** B documented in the PR  

---

## Appendix C — Q&A

**Q: Why keep the fake if we have Postgres?**  
A: Unit tests and CI without a live database. The lab *proof* still needs Postgres for persistence.

**Q: Why not GORM / an ORM?**  
A: Course teaches SQL + pgx first so injection and migrations stay visible.

**Q: Users still in memory?**  
A: Starter leaves register in-memory on purpose — homework prefers moving it to `users` (option A). Option B is only if you defer to JWT week and document why.

**Q: Apt or Docker?**  
A: Both fine. Match `.env` to whatever you run.

**Q: `relation "students" does not exist`?**  
A: Migration not applied. Run `psql -d sms -f .../migrations/001_init.sql`.

**Q: Tests fail without a database?**  
A: Unit tests should use the Fake store. Don’t force pgx into every test.

**Q: NULL date_of_birth scan error?**  
A: Don’t scan NULL into a plain `time.Time` — use a pointer, `pgtype`, or `COALESCE`.

**Q: Do we need transactions for the gate?**  
A: Optional stretch. Create + List + restart + `$1` is the gate.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Migration apply + `\dt` (slide 14) | Deep ERD / foreign keys |
| Injection `sql-lab` demo (slide 15) | Long transaction theory |
| API Create/List + restart (slide 16) | Live UPDATE/DELETE tour |
| Lab gate on board (slide 18) | Homework deep-dive in class |

Never skip: **injection BAD vs GOOD** + **Create/List survives restart**.

---

*Teaching aid for Week 14 Day 1 presentation — use beside the slides, not instead of them.*
