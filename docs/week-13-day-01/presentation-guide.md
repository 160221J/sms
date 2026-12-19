# Week 13, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-13-day-01.html` (26 slides)  
**Theme:** Testing and code quality — table-driven tests, httptest, fakes, vet, coverage, CI.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 12 + why tests/CI |
| Core ideas | 5–13 | Tables, dates, FullName, httptest, fakes, vet, Delve, CI |
| Live + lab | 14–18 | date-lab, health, Create+fake, pitfalls, gate |
| Close | 19–26 | Homework, vocabulary, limits, Q&A |

**One sentence for the day:** Interfaces exist so you can fake; CI exists so red never merges quietly.

**Class flow (big steps for the day)**

1. Remind: mutex + `-race` habit stays; today we **prove behavior**.  
2. Teach table-driven shape (`cases` + `t.Run`).  
3. Pure functions first (date parse, FullName).  
4. Call Gin with `httptest` (no real port).  
5. Introduce `StudentStore` + fake so handlers test without a DB/map panic story.  
6. Run `go vet` / cover; skim Delve once.  
7. Add GitHub Actions: gofmt → vet → test.  
8. Lab gate: ≥ health + fake Create + date-lab green; homework ≥5 tests + CI.

---

## Slide 1 — Title

**On screen:** Week 13, Day 1 — Testing and code quality.

**Say (simple):**  
You’ve used `go test` since week 2. Today you **own** it: table-driven tests, httptest, fakes behind interfaces, `go vet`, coverage, and CI so red never merges quietly.

**Steps for you:**
1. Open the deck fullscreen.  
2. Board: **Test → Fake → Vet → CI**.  
3. Say out loud: no Postgres today.

**Do:** Confirm projector can run `go test` in the week-13 starter before class.

---

## Slide 2 — Since last week

**On screen:** Green `-race`. Now prove behavior with tests.

**Explain simply:**
- Week 12: mutex + context on repository signatures.  
- Known gap: almost no `*_test.go` next to SMS code — students fill it.  
- Today’s stack: table-driven → httptest → interface+fake → vet/cover → CI.

**Ask:** “Who still runs `-race` before a PR?”  
Keep that habit. Today we **add** tests beside it.

**Steps:**
1. Show one package that still has zero tests (if true on a volunteer).  
2. Promise: by end of lab that package has at least one meaningful test.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 13 works, you can…

**Contract (read aloud):**
1. Write table-driven tests with `t.Run`.  
2. Hit Gin with `httptest` (health + one student handler).  
3. Swap the repo for an in-memory **fake** via an **interface**.  
4. Run `go vet` and `go test -cover`.  
5. Set one Delve breakpoint (skim — optional if time is short).  
6. Ship CI: gofmt, vet, test.

**Homework preview:** ≥5 tests + green (or clearly present) workflow.

---

## Slide 4 — Software engineering frame

**On screen:** Tests are how the next you trusts this code.

**Say out loud:**  
“Interfaces exist so you can fake dependencies. CI exists so red never merges quietly.”

**SMS milestone today:** `FullName`, date/validation tables, `GET /health` httptest, fake-backed Create, CI file.

**Board line:** *Proof beats “it worked on my laptop.”*

---

## Slide 5 — testing · t.Run · table-driven

**On screen:** cases slice + `t.Run`.

**Explain the shape (simple):**
- A **table** = a list of cases: name, input, want.  
- `t.Run(name, …)` makes each case its own subtest (easy to see which failed).  
- Assert `got` vs `want`; fail with `t.Fatalf` and show the inputs.

**Anti-pattern:** one giant test with 12 `if`s and no names.

**Steps (live sketch on board or editor):**
1. Write one case struct: `{name, in, want}`.  
2. Loop `for _, tc := range cases { t.Run(tc.name, …) }`.  
3. Inside: call the function → compare → fail with message.

---

## Slide 6 — Lab seed: Parse YYYY-MM-DD

**On screen:** layout is `2006-01-02`, **not** the letters `YYYY-MM-DD`.

**Hammer the footgun:**  
Go’s reference time is the layout. Using `"YYYY-MM-DD"` as the layout string **fails**.

**Table ideas to write with them:**
- valid date  
- empty string  
- wrong shape (`01-02-2006`)  
- invalid month  
- the mistaken layout `"YYYY-MM-DD"` itself  

**Bridge:** Same parse used for CreateStudent date-of-birth in SMS / starter.

**Steps:**
1. Show `time.Parse("2006-01-02", …)` once.  
2. Ask: “What happens if layout is YYYY-MM-DD?” → fail / wrong parse.  
3. Point at `date-lab` for the first lab action.

---

## Slide 7 — FullName

**On screen:** pure function — easiest win.

**Rules (keep short):**
- Trim spaces.  
- Empty last → first only.  
- Both empty → `""`.

**Why start here:** No HTTP, no DB — pure logic. Perfect for table-driven practice.

**Steps for students:**
1. Find `FullName` / `FullNameOf` in `internal/models`.  
2. Write 4–5 table cases.  
3. `go test ./internal/models -v` until green.

---

## Slide 8 — httptest

**On screen:** `gin.New` → register route → `httptest` recorder → `ServeHTTP`.

**Explain simply:**
- You do **not** start `:8080`.  
- Build a request in memory, call the router, read status + body.  
- Order: **health first** (easy JSON), then one student handler.

**Common fail:** forgot to register the route on the test engine → 404.

**Steps (recipe):**
1. `gin.SetMode(gin.TestMode)`  
2. `r := gin.New()` · register handler  
3. `w := httptest.NewRecorder()`  
4. `req := httptest.NewRequest(...)`  
5. `r.ServeHTTP(w, req)`  
6. Assert `w.Code` and JSON body  

---

## Slide 9 — Interfaces + fakes (core SE slide)

**On screen:** `StudentStore` interface; real repo vs `FakeStudentStore`.

**Board drawing (leave up):**

```text
Handler ──► StudentStore ◄── Fake (tests)
                ▲
                └── StudentRepository (production)
```

**Say:** This is why interfaces exist in this course — not ceremony.  
Handler constructor takes the **interface**, not only `*StudentRepository`.

**Steps:**
1. Open the interface definition.  
2. Open the fake (in-memory).  
3. Open the handler constructor — show it accepts the interface.  
4. One sentence: “Week 14 Postgres plugs in here without rewriting handlers.”

---

## Slide 10 — go vet · cover

**On screen:** Quality commands next to test.

```bash
go vet ./...
go test ./... -cover
gofmt -l .    # must be empty in CI
```

**Explain:**
- `vet` catches suspicious code (often before runtime).  
- Coverage is a **signal**, not a religion — cover the new logic you wrote.  
- CI will fail dirty `gofmt`.

**Steps:**
1. Run all three on the projector once.  
2. Point at a cover % for `models` or `handlers`.  
3. Don’t chase 100%.

---

## Slide 11 — Delve (skim)

**On screen:** Breakpoint in a handler (once).

**Goal:** see locals once — not master the debugger.

```bash
dlv test ./internal/handlers
# break Create · continue · next · print req
```

**Steps:**
1. Set one breakpoint.  
2. Continue to it.  
3. Print one variable.  
4. Quit.

**Cut** entirely if lab time is short. Say: “Optional stretch — tests matter more today.”

---

## Slide 12 — CI (GitHub Actions)

**On screen:** gofmt · vet · test on every PR.

**Explain:**
- Starter ships `.github/workflows/ci.yml` under the backend module.  
- When they adopt it in their fork, move to **repo root** (or set `working-directory`).  
- Badge optional. `-race` on CI optional if cgo is painful — local `-race` still required from week 12.

**Steps:**
1. Open the workflow YAML on projector.  
2. Read the three steps aloud: gofmt → vet → test.  
3. Tell them: homework includes committing this file.

---

## Slide 13 — SMS milestone

**On screen:** Fill the test gap.

**Checklist to leave on the board:**
- [ ] FullName tests  
- [ ] Date / validation table tests  
- [ ] Health httptest  
- [ ] One student handler + fake store  
- [ ] CI workflow committed  

**Say:** Five tests minimum for homework — these five buckets get you there.

---

## Slide 14 — Live demo: table-driven date-lab

**On screen:** Parse date cases go red → green.

**Steps:**
1.

```bash
cd docs/week-13-day-01/starter/date-lab
go test ./...
go test -v ./parse/
```

2. Optional teaching vibe: break one case (wrong want) → show red → fix → green.  
3. Point at case names in the `-v` output.

---

## Slide 15 — Live demo: health httptest

**On screen:** Health returns 200 + JSON.

**Steps:**
1.

```bash
cd docs/week-13-day-01/starter/backend
go test ./internal/handlers/ -v -run Health
```

2. Open the test file — show `Code == 200` and JSON `status: ok`.  
3. Ask: “Did we listen on a port?” → No.

---

## Slide 16 — Live demo: Fake + Create

**On screen:** Handler test without a real map panic story.

**Steps:**
1.

```bash
go test ./internal/handlers/ -v -run Create
```

2. Point at the fake’s `Creates` counter (or equivalent).  
3. Point at `full_name` in the response JSON.  
4. Say: “Proof the handler used the fake — not magic.”

---

## Slide 17 — Pitfalls

**On screen:** Common week-13 bugs.

| Bug | Why it happens | Fix |
| --- | --- | --- |
| Layout `"YYYY-MM-DD"` | Copied from other languages | Use `"2006-01-02"` |
| httptest 404 | Route not registered on test engine | Register before `ServeHTTP` |
| Concrete-only handler | Constructor takes `*Repo` only | Depend on `StudentStore` |
| CI without gofmt | Forgot formatting step | Add `gofmt -l .` |
| Giant test | No `t.Run` | One subtest per case |

**Quiz aloud:** pick two rows and ask for the fix.

---

## Slide 18 — Lab gate

**On screen:** Done when all of this is true.

- [ ] Date-lab green  
- [ ] FullName + health green  
- [ ] Handler test with fake  
- [ ] `go vet` clean  
- [ ] CI workflow file present  

**Steps for rest of class:**
1. Start in `date-lab`.  
2. Then backend models/handlers tests.  
3. Copy/adapt CI file.  
4. Instructor sign-off on lab sheet.

---

## Slide 19 — Homework

**On screen:** CI + at least 5 tests.

**Required:**
1. ≥5 meaningful tests across packages.  
2. GitHub Actions: gofmt, vet, test.  
3. PR notes: what you covered (optional cover %).

**Reject:** tests that only `fmt.Println`; handlers with no seam for a fake.

---

## Slide 20 — Next session

**On screen:** Week 14 — PostgreSQL.

**Say:** Migrations, pgx, parameterized queries, injection demo.  
Green tests from today will catch schema mistakes when the map becomes SQL.

**Bring:** working tests + CI habit.

---

## Slide 21 — Words to keep

**Cold-call:**
1. **Table-driven?** → cases + `t.Run`.  
2. **httptest?** → in-process HTTP without Listen.  
3. **Fake?** → test double behind an interface.  
4. **CI?** → gofmt · vet · test on every PR.

---

## Slide 22 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-13-day-01/starter/
  date-lab/                      # start here
  backend/
    internal/models/             # FullName + ParseDate
    internal/repository/         # interface + fake
    internal/handlers/*_test.go
    .github/workflows/ci.yml
```

**Steps:** Open the tree once so nobody asks “where do I start?”

---

## Slide 23 — Honest limits

**Say clearly:**
- Not Postgres (week 14).  
- Not 100% coverage theater.  
- Not mock frameworks — hand-written fakes only.  
- Not mastering Delve.

---

## Slide 24 — Safety

- Use `example.com` fixtures.  
- `gofmt`; ignore `cover.out` in git.  
- CI on PRs, not only laptops.

---

## Slide 25 — Review bar

**Instructor merges when:**
- ≥5 meaningful tests  
- CI present (+ green or clear evidence)  
- Interface + fake used  
- gofmt / vet clean  

**Reject:** print-only “tests”; concrete-only handlers with no seam.

---

## Slide 26 — Questions

**Close with steps:**
1. First lab action: `go test` in `date-lab`.  
2. Then health httptest in backend.  
3. Then Fake + Create.  
4. Add CI before you leave.

---

## Appendix A — Demo cheat sheet

```bash
cd docs/week-13-day-01/starter/date-lab && go test -v ./parse/

cd ../backend
go test ./...
go test ./internal/handlers/ -v -run 'Health|Create'
go vet ./...
gofmt -l .
go test ./... -cover
```

---

## Appendix B — Student day checklist

1. [ ] Date-lab green  
2. [ ] FullName table tests  
3. [ ] Health httptest  
4. [ ] Create + fake  
5. [ ] `go vet` / `gofmt` clean  
6. [ ] CI workflow file in PR  

---

## Appendix C — Q&A

**Q: Why not testify/gomock?**  
A: Hand-written fakes teach the interface seam. Frameworks later if needed.

**Q: Why ignore `ctx` in the fake?**  
A: Same spiral as week 12 — signature now; DB cancel week 14.

**Q: CI under `starter/backend/.github` won’t run on the monorepo.**  
A: Correct — when adopting, move workflow to repo root or set `working-directory`. The file is the teaching artifact.

**Q: How many tests is “enough”?**  
A: Homework floor is 5 meaningful ones. Quality > count.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Table-driven + date-lab | Delve |
| httptest health | Long cover talk |
| Interface + fake Create | Extra validation tables |
| CI file walkthrough | Live Actions badge setup |

Never skip: **fake behind interface** + **at least one httptest**.

---

*Teaching aid for Week 13 Day 1 presentation — use beside the slides, not instead of them.*
