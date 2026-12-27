# Week 4, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-04-day-01.html` (24 slides)  
**Theme:** Modules, packages, SMS skeleton, Git PRs, no secrets.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** print/PDF.

**Suggested timing (3–3.5 h)**

| Block | Clock | Slides | Focus |
| --- | --- | --- | --- |
| Open | 0:00–0:15 | 1–2 | Week 3 homework check |
| Frame | 0:15–0:30 | 3–4 | Outcomes + product clock |
| Packages | 0:30–1:00 | 5–8 | Packages, imports, export, `internal/` |
| Modules | 1:00–1:25 | 9–11 | `go mod init`, `go.mod`, tidy (light) |
| Layout | 1:25–2:10 | 12–15 | Tree, `cmd/server`, package jobs, live scaffold |
| Ship habits | 2:10–2:35 | 16–19 | Clean code, README, PR, `.env` |
| Lab | 2:35–end | 20–24 | Skeleton + PR URL, homework, next week, words, Q&A |

**One sentence for the day:** Name the module, lay out `cmd/` and `internal/`, print `sms starting`, and open a PR with no secrets in git.

**Class flow (big steps for the day)**

1. Spot-check Week 3 homework (`go test` green). Do not spend the hour on Unique.  
2. Say package vs module in one sentence each.  
3. Show `internal/` as a compiler boundary, not a style nickname.  
4. Live: `go mod init student-management-system` and read `go.mod`.  
5. Leave the SMS tree on the projector; type the scaffold with the class.  
6. `go run ./cmd/server` must print `sms starting`.  
7. Write a three-sentence README; open a PR; gitignore `.env`.  
8. Collect PR URLs. No HTTP, no Gin, no database today.

---

## Slide 1 — Title

**On screen:** Week 4, Day 1 — Modules, packages, and project shape. The SMS clock starts.

**Say (simple):**  
Welcome. Weeks 1–3 were language practice in throwaway folders. Today we start the **Student Management System** — the campus admin API you will demo in week 16. Today the server only proves the project builds. It prints `sms starting`. There is **no HTTP** today.

**Steps for you:**
1. Open the deck fullscreen. Press **N** for speaker notes.  
2. Write on the board and leave it up:

```text
module  = go.mod name / import prefix
package = one folder, one package clause
internal/  = app code (compiler boundary)
cmd/server = main only

go run ./cmd/server   →  sms starting

.gitignore must include .env
```

3. Confirm your own `~/epic-go/sms/backend` already prints `sms starting` before class.  
4. Have the Week 3 leftover list (who still had red homework tests).

**Do:** First 10 minutes are a homework spot-check, then modules + skeleton. Do not open Gin “because someone finished early.”

---

## Slide 2 — Since last week

**On screen:** Prove the katas, then start the product.

**Explain simply:**
- Week 3 homework: green `go test` on `Contains`, `Unique`, `Freq`, and friends.  
- Cold-call: why `s = append(s, x)`? What is the backing-array gotcha?  
- `gofmt` still required. Secrets still never go in git.  
- Today we stop writing throwaway folders and start the SMS repo layout.

**Ask:** “Who can explain, in one sentence, why a subslice append changed the original list?”  
If they cannot, note it for a 60-second recap — then move. The skeleton does not need a perfect `Unique`.

**Steps:**
1. Spot-check **three** homework folders: `cd homework && go test`.  
2. If half the room is red, spend **10 minutes only**, then move. SMS layout does not depend on perfect katas.  
3. Ask one person why `append` must be assigned. Ask another the gotcha sentence.  
4. Tell the room: from today, homework is a **pull request** on their SMS repo.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 4 works, you can…

**Contract with the class (read aloud):**
1. Explain package vs module in one sentence each.  
2. Run `go mod init` and read a `go.mod`.  
3. Use `internal/` as a boundary, not a random folder name.  
4. Scaffold the SMS backend tree used in this course.  
5. Ship a README that states the product in three sentences.  
6. Open a PR with a clean skeleton — no `.env`, no binaries.

**Say:** The lab is `go mod init` + `cmd/server` printing `sms starting`. `GET /health` is week 5. A finished skeleton beats a long lecture on `go get`.

**Steps:**
1. Read the six outcomes.  
2. Point at outcome 6: “A PR with `.env` in it will be sent back.”  
3. Tell them the lab gate slide lists the same checks they tick before leaving.

---

## Slide 4 — Software engineering frame

**On screen:** The product clock starts today.

**Explain:**
- Weeks 1–3 were language fuel. From now on every week lands something in **SMS**.  
- Today: empty module + folders + README. Not an HTTP server yet.  
- Spiral teaching: just enough layout to grow handlers next week.  
- One repo per student. Instructor is collaborator. Homework is a **PR**.

**Board:** Draw a short 12-week arc: skeleton → HTTP → DB → auth → demo. Do not promise JWT today.

**Steps:**
1. Draw the arc in four ticks: W4 skeleton, W5 HTTP, later DB + login, W16 demo.  
2. Say: “Excitement is allowed. Extra features today are not.”  
3. Remind: one GitHub repo per student; invite you as collaborator if they have not already.  
4. If someone has no GitHub from week 1, write their name down — fix it before they leave.

---

## Slide 5 — Packages

**On screen:** A package is a folder of Go files with the same name.

**Explain simply:**
- All `.go` files in one directory share **one** `package` name.  
- `package greeter` with `Hello` is a library. Other code imports it. You do not `go run` a library by itself.  
- `package main` + `func main` = a program you can `go run`.  
- Two files in the same folder **cannot** use different package names.

**Ask:** “Can `handlers.go` say `package handlers` and `health.go` in the same folder say `package health`?” → No.

**Steps:**
1. Show the `greeter/greeter.go` snippet from the slide.  
2. Connect to week 3: `slicekit` was already a package; `control.go` was `package main`.  
3. Ask the same-folder question above.  
4. Say: “Today `cmd/server` will be `package main`. The `internal/*` folders will be libraries later.”

---

## Slide 6 — Imports

**On screen:** Import path = module path + folder.

**Explain:**
- Standard library uses short paths: `fmt`, `strings`, `net/http`.  
- Your code uses the module name from `go.mod`, then the directory: `student-management-system/internal/models`.  
- Wrong import path (or a missing `go.mod`) often shows: `package … is not in std`.  
- Ritual from earlier weeks still holds: **module first, then import**.

**Steps:**
1. Show the two import lines on the slide.  
2. Point: `"fmt"` is stdlib. The long path is **their** module + folder.  
3. Remind them of the classroom `gotest` / `greeter` error from earlier weeks.  
4. Say: “We will not import `internal/models` for real today. Remember the shape so week 5 is not a surprise.”

---

## Slide 7 — Export rules

**On screen:** Capital letter = visible outside the package.

**Explain simply:**

| Card | Plain English |
| --- | --- |
| Exported | `Hello`, `Student`, `NewHandler` — other packages can use these names |
| Unexported | `hello`, `parseEnv`, `db` — private to this package. Prefer private by default |
| Same package | Files in one folder see each other’s unexported names. Tests in the same package can too |
| Not Java `public` | There is no `public` keyword. The first letter **is** the rule |

**Ask:** “Should a helper that only `handlers` uses start with a capital?” → No. Keep it lowercase unless another package must call it.

**Steps:**
1. Recap from week 1 in four short hits — do not reteach the whole week.  
2. SMS later: `models.Student` is exported; internal helpers stay lowercase.  
3. One example: `parseEnv` stays private inside `config`.  
4. Move on. This is a recap, not a new topic.

---

## Slide 8 — `internal/`

**On screen:** Go’s built-in “do not import me from outside.”

**Explain:**
- Anything under a directory named `internal` is only importable by the tree rooted at the **parent** of `internal`.  
- `cmd/server` may import `internal/handlers`. Another module elsewhere **cannot** import this `internal/`.  
- That is a **compiler rule**, not a style guide. Use it as the SMS boundary.  
- Put product code in `internal/`. Put the process entry in `cmd/`.

**Say:** One sentence is enough: `internal` stops accidental public APIs. Do not deep-dive `go list`.

**Steps:**
1. Draw `backend/` on the board with `cmd/server` and `internal/handlers`.  
2. Say: “Code inside this backend may import `internal`. A stranger’s module may not.”  
3. Point at the slide tree. Leave `internal/` on the board all day.  
4. If someone asks “can I put `main` inside `internal`?” → No. Entry stays in `cmd/server`.

---

## Slide 9 — Modules

**On screen:** `go mod init` names the project.

**Explain simply:**
- `go mod init student-management-system` creates `go.mod` with a module path.  
- That path prefixes your imports.  
- Weeks 2–3 used modules as a ritual. Today we teach what it **means**.  
- One module for the SMS backend is enough for this course.

**Steps:**
1. Live type:

```bash
mkdir -p ~/epic-go/sms/backend && cd ~/epic-go/sms/backend
go mod init student-management-system
cat go.mod
```

2. Use **`student-management-system`** as the module path — it matches the course lab.  
3. If a student already ran init, do **not** run it again. Open the existing `go.mod`.  
4. Say: “From now on this is not `epiclearn/week03`. This module lives until week 16.”

---

## Slide 10 — `go.mod`

**On screen:** The file that defines your module.

**Explain:**
- `module student-management-system` = import prefix for your packages.  
- `go 1.25` = language version you target. Pin **1.25.x** in class.  
- Later, `require` lines appear when you `go get` Gin, pgx, and so on. **Not today.**  
- `go.sum` appears when dependencies arrive (week 5+). Do not teach it deeply now.

**Steps:**
1. `cat go.mod` on the projector. Read the two lines aloud.  
2. Ask: “If I import my models package next week, what path do I type?” → `student-management-system/internal/models`.  
3. Tell them a typo in the module path will break every later import. Keep it consistent.  
4. If their file shows a different Go version, align to the class pin (1.25.x) if that is what the lab machines run.

---

## Slide 11 — `go get` and `go mod tidy` (light)

**On screen:** Add a dependency later; keep `go.mod` honest now.

**Explain simply:**
- `go get example.com/mod@v1.2.3` — add or upgrade a dependency.  
- `go mod tidy` — add missing requires, remove unused ones. Run it before you push.  
- Today you may have **zero** third-party deps. That is fine. Tidy still keeps `go.mod` honest.  
- Commands: `go mod tidy` then `go build ./...`.

**Pace valve:** If layout eats time, **show the slide and move**. They will feel tidy when Gin arrives in week 5.

**Steps:**
1. If time: run `go mod tidy` and `go build ./...` in the empty module (build may say nothing to build until `main.go` exists — that is fine; run again after the scaffold).  
2. If a student types `go get github.com/gin-gonic/gin`, stop them: “Week 5.”  
3. Say: “No third-party deps are required to pass today.”  
4. Prefer a finished tree over a tidy lecture.

---

## Slide 12 — SMS backend tree

**On screen:** Memorise the jobs.

**Explain:**

```text
backend/
  cmd/server/main.go      # process entry — only main
  internal/config/        # env / settings
  internal/handlers/      # HTTP adapters (week 5+)
  internal/repository/    # data access
  internal/models/        # structs / domain shapes
  internal/routes/        # wire URLs to handlers
  internal/middleware/    # JWT later
  internal/database/      # Postgres later
  internal/utils/         # JWT helper later — tradeoff
  go.mod
  README.md
```

Empty packages today are correct. Folders + maybe a `.gitkeep` or a placeholder `main` only.

**Steps:**
1. Leave this tree on the projector **for the rest of the lab**.  
2. Read each folder’s job in one line. Do not write handlers.  
3. Say: “Git does not keep empty folders. We will add `.gitkeep` so GitHub shows the tree.”  
4. Reference skeleton (after they type their own): `docs/week-04-day-01/starter/backend/`. Do not paste a zip of the finished repo.

---

## Slide 13 — `cmd/server`

**On screen:** One process entry — keep it thin.

**Explain simply:**
- `cmd/<name>` is the usual Go pattern for executables in a repo.  
- Today `main` only proves the module builds. Next week it will call routes.  
- Run from `backend/`: `go run ./cmd/server`.  
- Expected output: `sms starting`.

**Ask:** “If I am in the repo root and type `go run main.go`, why might that fail?” → There is no `main.go` at the root. The program lives in `cmd/server`.

**Steps:**
1. Type `cmd/server/main.go` live (or show it on the next demo slide).  
2. Run:

```bash
cd ~/epic-go/sms/backend
gofmt -w cmd/server/main.go
go run ./cmd/server
```

3. The room should see `sms starting`. That line is the lab gate output.  
4. If someone runs from the wrong directory, walk them back to `backend/`.

---

## Slide 14 — One job per folder

**On screen:** handlers, repository, models, config.

**Explain:**

| Folder | Job today (in one line) |
| --- | --- |
| `handlers` | Talk HTTP. Translate request → call something else → JSON. **Empty until week 5.** |
| `repository` | Talk data. Maps today in later weeks, SQL later. No Gin imports here. |
| `models` | Shapes: `Student`, `User`. No business workflow. |
| `config` | Read env. Fail fast if required secrets are missing (later). |

Also on the tree: `routes` wires URLs; `middleware` is JWT later; `database` is Postgres later; `utils` is a later JWT helper tradeoff.

**Steps:**
1. Read the four cards.  
2. Ask: “Where would a SQL `SELECT` live?” → `repository`, not `handlers`.  
3. Tell them empty folders are OK today. Create `.gitkeep` (or a one-line package comment file) so git tracks them.  
4. Do not write a `Student` struct “to fill the folder.” Naming the folders is the work.

---

## Slide 15 — Live demo: scaffold

**On screen:** Type the skeleton with me.

**Say:** Students follow. Fix Windows/WSL path issues (stay in Ubuntu / WSL, not PowerShell). Do not paste a zip of the finished repo. They must type it.

**Steps:**
1. Type with the class:

```bash
cd ~/epic-go/sms/backend
go mod init student-management-system
mkdir -p cmd/server internal/{config,handlers,repository,models,routes,middleware,database,utils}
```

Skip `go mod init` if you already ran it on slide 9.

2. Create `cmd/server/main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("sms starting")
}
```

The slide also shows a one-liner `printf` version. Typing the file is better.

3. Track empty dirs:

```bash
touch internal/config/.gitkeep internal/handlers/.gitkeep \
  internal/repository/.gitkeep internal/models/.gitkeep \
  internal/routes/.gitkeep internal/middleware/.gitkeep \
  internal/database/.gitkeep internal/utils/.gitkeep
```

4. Format and run:

```bash
gofmt -w cmd/server/main.go
go run ./cmd/server
```

5. `ls` the tree so they see `go.mod` + `cmd/` + `internal/`.  
6. If `go mod init` complains the module already exists, `cat go.mod` and continue.  
7. After they succeed, you may open `docs/week-04-day-01/starter/backend/` as a reference — not as a paste source.

---

## Slide 16 — Clean code

**On screen:** Small files, clear names, no junk drawer.

**Explain:**
- A package name is a noun for its job: `handlers`, not `stuff`.  
- Prefer many small files over one 800-line `main.go`.  
- The course keeps `internal/utils` for JWT later. That is a **tradeoff**, not a virtue. Do not dump random helpers there this week.  
- `gofmt` on save. Unformatted PRs are returned.

**Steps:**
1. Call out `utils` honestly: “We will put a JWT helper there later. Today the folder stays empty.”  
2. Ask them to run `gofmt -l .` in `backend/` — no output means clean.  
3. If someone’s `main.go` already has extra experiments, move experiments out. Keep `main` thin.  
4. Remind: unformatted PRs come back.

---

## Slide 17 — README

**On screen:** The contract of the repo.

**Explain simply:**
- Three sentences: what SMS is, who uses it, what “done” looks like this term.  
- How to run (even if today it only prints `sms starting`).  
- Module path, Go version, link to their GitHub.  
- A README that says “final year project” and nothing else **fails** the homework.

A usable start (from the slide / starter):

```text
# Student Management System
Staff register/login, then manage student records via a Go API.
This repo is the Epic Learn course backend (weeks 4–16).
```

Starter also shows run commands and Go 1.25.x. See `docs/week-04-day-01/starter/backend/README.md`.

**Steps:**
1. Show a **bad** README on the projector: title only, or “my project.”  
2. Rewrite it live in about two minutes into three product sentences + how to run.  
3. Ask a neighbour: “Could you start this repo from the README alone?”  
4. Students copy the habit, not necessarily every starter sentence. Their words are better if they are clear.

---

## Slide 18 — Git / PR

**On screen:** Homework is a pull request, not a zip.

**Explain:**
- Branch names: short, purposeful (`week-04-skeleton`).  
- PR description: what and why (three lines is enough today).  
- Instructor merges only if `gofmt` is clean and `.env` is absent.  
- If someone has no GitHub from week 1, fix that before they leave.

**Steps:**
1. Walk the commands on the slide:

```bash
git checkout -b week-04-skeleton
git add .
git commit -m "Add SMS backend skeleton and README"
git push -u origin week-04-skeleton
# open PR on GitHub → invite instructor as collaborator
```

2. Adapt if their default branch or remote names differ — the idea is branch → push → PR.  
3. Show one sample PR description on the board:

```text
Add the SMS backend module, folder tree, and README.
No HTTP yet. .env is gitignored.
```

4. Collect the PR URL on the instructor sheet. A push with no PR is not done.  
5. If Git is new for someone, pair them. Do not accept a zip.

---

## Slide 19 — Secrets

**On screen:** `.env` stays local. `.env.example` is committed.

**Explain simply:**
- `.gitignore` includes `.env`, `*.exe`, `/bin/` (and similar build junk).  
- `.env.example` may list **names** with empty values: `PORT=8080`, `DATABASE_URL=`, `JWT_SECRET=`. Safe to commit.  
- Real secrets never go in git history.  
- We do not need a real `.env` yet. Create the ignore rule **now** so week 5 is safe.

**Say:** This is a merge blocker. Check `.gitignore` in the lab. Never skip this slide.

**Steps:**
1. Show the `.gitignore` and `.env.example` blocks from the slide (starter files match).  
2. Have every student open `.gitignore` and confirm `.env` is listed.  
3. If someone already committed `.env`:

```bash
git rm --cached .env
# fix .gitignore, commit again
```

4. Scan a volunteer PR file list for `.env`, `server`, or `*.exe`.  
5. Repeat: empty values in the example. No real passwords, even “test” ones they plan to keep.

---

## Slide 20 — Lab gate

**On screen:** Done when all of this is true.

**Explain simply:**  
The lab is done when the module is named, the tree is in place, the server prints `sms starting`, the README is usable, `.env` is ignored, and you can open the PR. Empty `internal/*` folders are fine. HTTP is not required.

**Gate checklist (also on the lab sheet):**
- [ ] `backend/go.mod` exists with module `student-management-system`  
- [ ] Folder tree matches the slide (empty `internal/*` folders are fine)  
- [ ] `go run ./cmd/server` prints `sms starting`  
- [ ] README has three product sentences + how to run  
- [ ] `.env` is gitignored; no binaries committed  
- [ ] Branch pushed; PR URL shown to instructor  

**Steps:**
1. Put the gate on the board. Hand out the lab sheet.  
2. Pair stuck students. Walk the room with the troubleshooting sheet.  
3. Typical: `go run` from the wrong directory, missing `go.mod`, missing `.gitkeep`, `.env` committed by mistake, trying to add Gin early.  
4. Tick only after you **see** `sms starting`, the README, and the PR (or a push + PR in progress if GitHub is slow — still collect the URL before they leave if possible).  
5. Sign the lab sheet initials / time.

---

## Slide 21 — Homework

**On screen:** PR the skeleton before next class.

**Explain:**
- Same gate as the lab — finished and pushed.  
- PR title example: `Week 4 — SMS backend skeleton`.  
- Optional: one paragraph in the PR on why `internal/` exists.  
- Do **not** add Gin or HTTP yet. That is week 5.

Unlike weeks 2–3, homework **is** on a slide today because the deliverable is the PR itself. The handout and `homework.md` still have the full tree.

**Steps:**
1. Point at `docs/week-04-day-01/homework.md` for the required files: `go.mod`, `.gitignore`, `.env.example`, `README.md`, `cmd/server/main.go`, `.gitkeep` in each `internal/*`.  
2. Fill the due date on the homework sheet before you send it.  
3. Say: “If you finish in class, homework is already done. If not, the same PR is due before next session.”  
4. Repeat: no Gin, no HTTP handlers, no real secrets.

---

## Slide 22 — Next session

**On screen:** Week 5 — HTTP, JSON, Gin, first SMS API.

**Explain:**
- Stdlib `net/http` hello, then Gin.  
- `GET /health` → JSON `{"status":"ok"}`.  
- Bring a merged or reviewable skeleton PR.  
- Postman arrives. The API becomes real.

**Say:** Do not start Gin today even if the lab finishes early.

**Steps:**
1. Tease week 5 in one minute.  
2. Extra time: improve the README, add `.env.example`, add a one-line package comment in an empty folder.  
3. If someone already added Gin, ask them to revert before the PR. Keep week 5 as week 5.  
4. Remind: bring the skeleton PR URL next class.

---

## Slide 23 — Words to keep

**On screen:** Package · Module · `internal/` · `cmd/`.

**Explain simply:**
- **Package** — a folder of Go files with one package clause.  
- **Module** — the versioned unit named in `go.mod`; that name is the import prefix.  
- **`internal/`** — compiler-enforced privacy for your app code.  
- **`cmd/`** — where `main` packages / executables live (`cmd/server` today).

**Oral quiz (keep it light, if time):**
- **Package** — “What is a package?” → a folder of Go files with one package clause.  
- **Module** — “What does `go.mod` name?” → the module / import prefix.  
- **`internal/`** — “Who may import it?” → code in the tree rooted at the parent of `internal`.  
- **`cmd/`** — “Where does `main` live?” → `cmd/server`.

**Steps:**
1. Ask four students, one word each.  
2. If an answer is fuzzy, point at the board list and restate.  
3. If the lab is still running, skip the quiz and keep collecting PR URLs.  
4. Tell them they should say these four words correctly next week.

---

## Slide 24 — Questions

**On screen:** Questions.

**Say:** Take questions. Start or continue the scaffold immediately if anyone has not printed `sms starting`. Collect PR URLs / GitHub links before they leave.

**Steps:**
1. Answer questions that unblock the skeleton, README, ignore file, or PR.  
2. Park HTTP questions: “Next week. Today the program only prints.”  
3. Keep walking. Tick the lab sheet.  
4. After class: message the due date for unfinished PRs; spot-check three PRs for `gofmt`, tree, and no secrets; note anyone missing a collaborator invite for week 5.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class — your copy already works
cd ~/epic-go/sms/backend
go run ./cmd/server
# expect: sms starting

# Live scaffold (type with the class)
mkdir -p ~/epic-go/sms/backend
cd ~/epic-go/sms/backend
go mod init student-management-system
mkdir -p cmd/server internal/{config,handlers,repository,models,routes,middleware,database,utils}

# cmd/server/main.go — package main; fmt.Println("sms starting")

gofmt -w cmd/server/main.go
go run ./cmd/server

# empty dirs for GitHub
touch internal/config/.gitkeep internal/handlers/.gitkeep \
  internal/repository/.gitkeep internal/models/.gitkeep \
  internal/routes/.gitkeep internal/middleware/.gitkeep \
  internal/database/.gitkeep internal/utils/.gitkeep

go mod tidy
go build ./...
gofmt -l .
```

**Files to open (max three):**
1. `go.mod` (module path + Go version)  
2. `cmd/server/main.go`  
3. `.gitignore` (show `.env`)

**If a folder is a mess:**

```bash
rm -rf ~/epic-go/sms
mkdir -p ~/epic-go/sms/backend
cd ~/epic-go/sms/backend
go mod init student-management-system
# recreate folders + main.go from the handout — they type it
```

Do not paste the whole finished course repo.

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week 3 homework `go test` was green (or I know what is still red)  
2. [ ] `backend/go.mod` module is `student-management-system`  
3. [ ] Tree has `cmd/server` + `internal/{config,handlers,repository,models,routes,middleware,database,utils}`  
4. [ ] Empty `internal/*` folders have `.gitkeep`  
5. [ ] `go run ./cmd/server` prints `sms starting`  
6. [ ] README: three product sentences + how to run + Go version  
7. [ ] `.gitignore` includes `.env`; no binaries in git  
8. [ ] `.env.example` has placeholder names only  
9. [ ] Branch pushed and PR opened; URL shown  
10. [ ] No Gin, no HTTP, no real secrets  

---

## Appendix C — Q&A

**Q: Do we write HTTP handlers today?**  
A: No. Week 5. Today the program prints `sms starting`.

**Q: Why `go run ./cmd/server`?**  
A: `main` lives in `cmd/server`. Run that package from `backend/`.

**Q: GitHub does not show my empty folders.**  
A: Git ignores empty directories. Add a `.gitkeep` file in each `internal/*` folder and commit.

**Q: I see `package … is not in std`.**  
A: You are missing `go.mod`, or the import path does not match the module line. Run tools from `backend/`.

**Q: Can the module path be my GitHub URL?**  
A: The course lab uses `student-management-system`. If you choose a different path, say so in the PR and keep it consistent forever.

**Q: Must I add Gin now so week 5 is easier?**  
A: No. Adding Gin today is out of scope. Week 5 introduces it.

**Q: Is a real `.env` required?**  
A: No. You need `.gitignore` and `.env.example` with empty values. A real `.env` stays local later.

**Q: What if I committed `.env`?**  
A: Remove it from git (`git rm --cached .env`), fix `.gitignore`, commit again. Then tell the instructor.

**Q: Homework is a zip, like some other classes?**  
A: No. Homework is a GitHub pull request.

**Q: The README can wait until the API exists?**  
A: No. Three sentences + how to run is part of today’s gate.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Week 3 spot-check (10 min max) | Long kata repair |
| Package vs module in two sentences | Deep `go list` / export quiz |
| `internal/` one-sentence rule | Extra layout history |
| Live `go mod init` + read `go.mod` | Deep `go get` / `go.sum` talk (slide 11) |
| Live scaffold + `sms starting` | Typing every folder comment |
| README rewrite (2 min) | Long README workshop |
| `.env` gitignore check | Extra Git theory |
| PR URL collected | Optional `internal/` paragraph |

Never skip: **`sms starting`** + **`.env` in `.gitignore`** + **PR URL**.

---

*Teaching aid for Week 4 Day 1 presentation — use beside the slides, not instead of them.*
