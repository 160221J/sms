# Week 1, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-01-day-01.html` (25 slides)  
**Theme:** Toolchain, first Go program, `gofmt`, Git/GitHub. No SMS code.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–5 | Welcome, course shape, outcomes |
| SE + why Go | 6–11 | Software engineering loop, why Go, SMS tease |
| Tools | 12–16 | Pinned versions, live install, VS Code, format on save |
| First program | 17–19 | Anatomy, export rule, `gofmt` / `go run` / `go build` |
| Git | 20–22 | Init, ignore, commit, push to GitHub |
| Close | 23–25 | Lab gate, next session, Q&A |

**One sentence for the day:** Get every laptop to Go 1.25 with `gofmt` on save, write Hello, Epic Learn, and put that file on GitHub — SMS starts week 4.

**Class flow (big steps for the day)**

1. Welcome the room and say this is a software engineering course that uses Go.  
2. Draw the SE loop and leave it on the board.  
3. Pin the same tools: Go 1.25.x from go.dev, Ubuntu (or WSL), VS Code, GitHub.  
4. Install Go together. Check `go version`.  
5. Set up VS Code so save runs `gofmt`.  
6. Type `hello.go` with the class. Show `Println` vs `println`.  
7. Run `gofmt`, `go run`, `go build`, then `./hello`.  
8. `git init`, `.gitignore`, commit, push. Collect GitHub URLs.

---

## Slide 1 — Title

**On screen:** Week 1, Day 1 — Software engineering, why Go, your toolchain, and the first program you will put on GitHub.

**Say (simple):**  
Welcome. Today we set up the tools, write one small Go program, and put it on GitHub. The Student Management System starts in week 4.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **Install → Hello → GitHub**.  
3. Tell them SMS is later. Today is foundations so that project is possible.

**Do:** Have slides open locally. Do not depend on GitHub in the room. Keep the Go 1.25 linux-amd64 tarball on a USB stick in case wifi fails.

---

## Slide 2 — Who is teaching

**On screen:** Umesh Indrajith — background, practice, this room.

**Say (simple):**  
I am Umesh Indrajith. I studied at University of Moratuwa and work as a Senior Software Engineer. In this room we learn how Go is used to ship backend systems. If the install fails, say so immediately.

**Keep it short.** Credibility, then class norms.

**Steps:**
1. One minute of intro.  
2. Ubuntu lab. Windows students will use WSL2 + Ubuntu.  
3. During install, help your neighbour. Do not sit broken until the lab.

---

## Slide 3 — Software engineering, using Go

**On screen:** This is not “memorise syntax for 16 weeks”.

**Explain simply:**
- You will learn to design, build, test, review, and explain working software.  
- Go is the language. Git, HTTP, databases, and tests are the job.  
- By week 16 you have a portfolio project: the Student Management System.

**Say:** Juniors are hired for shipping and explaining. Repeat: this is an SE course that uses Go.

**Steps:**
1. Read the four bullets.  
2. Point at “explain”. They will say the work out loud all term.

---

## Slide 4 — The shape of the course

**On screen:** Weeks 1–3 · Weeks 4–16 · Why REST so early?

**Explain:**

| Block | What happens |
| --- | --- |
| Weeks 1–3 | Language enough to be dangerous: types, control flow, slices, maps, first functions, Git every week |
| Weeks 4–16 | One product: SMS. Students, then Postgres, then login |
| Why REST early | So you have something to demo from week 5. We deepen functions and structs inside that project |

**Say:** Leave them knowing SMS starts week 4–5. If someone asks about cloud, that is a later conversation.

**Steps:**
1. Walk the three cards.  
2. Do not oversell. Tease SMS only.

---

## Slide 5 — Outcomes

**On screen:** If Day 1 works, you can…

**Contract with the class (read aloud):**
1. Explain what software engineering is, in two sentences.  
2. Say why we chose Go for a backend course.  
3. Run Go 1.25, VS Code, and `gofmt` on Ubuntu (or WSL).  
4. Write, run, and build `Hello, Epic Learn`.  
5. Put that program on GitHub.

**Say:** Everything today maps to one of these. SMS is not today.

**Steps:**
1. Read the list slowly.  
2. Tell them the last two items are the lab gate.

---

## Slide 6 — Building software that other people can trust

**On screen:** Programming is writing instructions. Software engineering is delivering a system that can be changed, tested, and run by a team.

**Explain:**
- Software has users, constraints, and a lifespan longer than the demo.  
- Quality means correctness, readability, security of secrets, and tests.  
- We follow a process. “It works on my machine” is the start, not the finish.

**Ask:** “Who has shipped something another person had to run?” That gap is software engineering.

**Steps:**
1. Ask the question and wait.  
2. If the room is quiet, use a class assignment they once sent as a zip.

---

## Slide 7 — Requirements → design → implement → test → review

**On screen:** The loop we will use all 16 weeks.

**Explain each box in one line:**

| Step | Plain English |
| --- | --- |
| Requirements | Who is it for? What must it do? What is out of scope? |
| Design | Folders, API shape, data. A little design beats a mess |
| Implement | Go code. Small steps. Commit often |
| Test & review | `go test`, then another human reads it. That is the job |

**Board line:** *requirements → design → implement → test → review*

**Steps:**
1. Draw the loop on the board and leave it up for the term.  
2. Say: week 13 is the deep test week. They will see `go test` as a command today and in week 2.

---

## Slide 8 — How we work here

**On screen:** A course, not a playlist.

**Explain:**
- I type, you type. Watching is not the skill.  
- Homework is a **GitHub pull request**, not a zip on WhatsApp.  
- Unformatted code comes back. `gofmt` is required.  
- AI tools are allowed. If you cannot explain the line, it is not yours.

**Say:** Be warm and firm. Set the AI rule now so week 8 is quieter.

**Steps:**
1. Read the four bullets.  
2. Point: today they commit and push. Pull requests start later.

---

## Slide 9 — A language designed for building services

**On screen:** Why Go — created at Google (2007–2009) for large systems.

**Explain simply:**
- Simple language, strong toolchain, good concurrency, one static binary.  
- Used for APIs, CLIs, and cloud tooling.  
- Fast to compile. Easy to read.  
- We chose it because a beginner can reach a real HTTP API in this course.

**Say:** Many of you know Java or Python. Go is a fit for backend services and for this timetable.

**Steps:**
1. Keep this to a few minutes.  
2. If install is running late later, this is a story you can shorten.

---

## Slide 10 — What we are buying

**On screen:** Six cards — Simplicity, Toolchain, Concurrency, One binary, Standard library, Garbage collection.

**Explain each card:**

| Card | Plain English |
| --- | --- |
| Simplicity | Small language. Fewer ways to write the same thing. Good for teams |
| Toolchain | `go run`, `go build`, `gofmt`, `go test`, `go mod` — one installer |
| Concurrency | Goroutines. Weeks 10–12. Mention now, practise later |
| One binary | Compile and copy. Run the server without a virtualenv ritual |
| Standard library | HTTP and JSON live in stdlib. We add Gin after they have seen `net/http` |
| Garbage collection | You will still learn pointers. You will not manage malloc by hand |

**Pause on toolchain.** That is today’s practical why.

**Steps:**
1. Name all six.  
2. Linger on toolchain: today they will use `gofmt`, `go run`, and `go build`.

---

## Slide 11 — Student Management System (SMS)

**On screen:** Staff register and log in. Staff create, list, update, delete students. Go API + PostgreSQL.

**Explain:**
- A React UI is provided. You are graded on Go.  
- **Not today.** Weeks 1–3 are the tools. Project kickoff is week 4.

**Say:** Show a running SMS only if the lab machine already has it. Otherwise a screenshot later. Do not dive into Gin today.

**Steps:**
1. Two minutes max.  
2. Return to tools: “To get there, first everyone needs the same Go.”

---

## Slide 12 — Everyone uses the same versions

**On screen:** Go 1.25.x from go.dev. Ubuntu in the lab. VS Code + official Go extension. Git + GitHub.

**Explain:**
- Go 1.25.x from [https://go.dev/dl/](https://go.dev/dl/). The Ubuntu package from `apt install golang-go` is often years behind.  
- Windows: WSL2 + Ubuntu. macOS is fine.  
- VS Code + official Go extension. GoLand is optional if you already have it.  
- Git + a GitHub account. Postman comes when we do HTTP.

**Say:** Pinning versions avoids 90 minutes of “works on my machine”.

**Steps:**
1. Ask: “Did anyone already run `apt install golang-go`?” If yes, we will remove it.  
2. Confirm Windows students will type class commands in Ubuntu, not PowerShell.

---

## Slide 13 — Install Go 1.25 on Ubuntu

**On screen:** Live demo — wget, tar, PATH, `go version`.

**Explain simply:**
- Download the official tarball, replace `/usr/local/go`, and put `/usr/local/go/bin` on `PATH`.
- Then `go version` must print `go1.25.x`.

**Say:** We install together. If yours fails, raise your hand now.

**You do this for real.** Check [https://go.dev/dl/](https://go.dev/dl/) the morning you teach. The patch may be `1.25.0`, `1.25.1`, and so on. Match the filename.

```bash
wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

**Expected:** `go version go1.25.x linux/amd64`

**Windows:** open the Ubuntu app under WSL, then the same commands.  
**macOS:** pkg from go.dev, or Homebrew `go`, still check `go version`.  
**If wget is blocked:** browser download into `~/Downloads`, then `sudo tar` from there. USB tarball if wifi fails.

**Steps:**
1. Show go.dev/dl first.  
2. Type the commands with the room.  
3. Walk people who get `go: command not found` — PATH needs a new terminal or `source ~/.bashrc`.  
4. If `go version` shows 1.18 from apt: `sudo apt remove golang-go gccgo-go`, then install from go.dev. `which go` must be `/usr/local/go/bin/go`.

**Do not** `apt install golang-go`.

---

## Slide 14 — `go version` and `go env`

**On screen:**

```bash
go version
go env GOROOT GOPATH GOMODCACHE GO111MODULE
```

**Explain simply:**
- `GOROOT` — where the Go install lives (usually `/usr/local/go`).  
- `GOPATH` — old workspace idea. Class projects do **not** go there.  
- **Modules** — a folder with `go.mod` is the project. That is week 4. Today one file is enough.

**Say:** GOPATH confusion is leftover from old tutorials. For this course, ignore GOPATH except that it exists. Work in `~/epic-go`.

**Steps:**
1. Run both commands on the projector.  
2. Show `~/epic-go` as the class home:

```bash
mkdir -p ~/epic-go/hello
cd ~/epic-go/hello
```

3. Windows: keep `~/epic-go` on the Linux home, not `D:\`.

---

## Slide 15 — VS Code, set up for Go

**On screen:** Live demo — install the Go extension, open a folder, install tools.

**Explain:**
1. Install VS Code if needed. Open it.  
2. Extensions: search **Go** by the Go Team at Google. Install it.  
3. Open a folder you will use for this course, e.g. `~/epic-go`.  
4. Command Palette (`Ctrl+Shift+P`): **Go: Install/Update Tools** — install all (`gofmt`, `gopls`, `dlv`).

**Say:** The Go extension will nag to install tools. That nag is success.

**Windows WSL:** install VS Code on Windows, then from Ubuntu run `code .`. The bottom-left bar should say **WSL: Ubuntu**. Install the Go extension **in WSL**.

**GoLand:** File → new project, enable `gofmt` on save. Do not support two IDEs live. VS Code is the class default.

**Steps:**
1. Walk slowly. Everyone opens `~/epic-go/hello` with **File → Open Folder**, not a single file.  
2. Command Palette → **Go: Install/Update Tools**.  
3. Status bar should say **Go**.

---

## Slide 16 — Format on save = `gofmt`

**On screen:** User Settings JSON.

```json
{
  "editor.formatOnSave": true,
  "[go]": {
    "editor.defaultFormatter": "golang.go",
    "editor.formatOnSave": true
  }
}
```

**Explain:**
- `Ctrl+Shift+P` → **Preferences: Open User Settings (JSON)**.  
- You can paste `docs/week-01-day-01/vscode-settings.json`.  
- From today, unformatted Go is returned.

**Say:** This is culture. The whole team’s code looks the same.

**Steps (live):**
1. Paste the JSON. Save settings.  
2. Create a messy `hello.go` (odd spaces, braces in the wrong place).  
3. Save. It should snap into shape.  
4. If save does nothing: folder not opened, or tools not installed.

---

## Slide 17 — Anatomy of a Go file

**On screen:**

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Epic Learn")
}
```

**Explain simply:**
- `package main` + `func main` → an executable program.  
- `import "fmt"` — standard library formatted I/O.  
- Save as `hello.go` in `~/epic-go/hello`.  
- Braces group the function. Statements do not need semicolons.

**Say:** Type it from scratch. Students type with you. Do not paste the starter until they have typed it. Reference after they type: `docs/week-01-day-01/starter/hello.go`.

**Steps:**
1. New file `hello.go`.  
2. Type every line with the class.  
3. Save. Format on save should tidy it.

---

## Slide 18 — Exported vs unexported

**On screen:** Capital letter means exported. `fmt.Println` works. `fmt.println` will not compile.

**Explain:**
- A name that starts with a **capital letter** is exported (visible from other packages).  
- `fmt.Println` works because `Println` is exported.  
- `fmt.println` fails with `undefined: fmt.println`.  
- This is not Java’s `public` keyword. The capital letter **is** the rule.

**Board line:** *Println (capital P), not println*

**Do not** use `Main` vs `main` as the example. `main` must be lowercase because it is the special entry function, not because of export. `Println` is the clean example.

**Steps:**
1. Change `Println` to `println` live.  
2. Run `go run hello.go`. Read the error aloud.  
3. Fix it back to `Println`. That failure is the teaching moment.

---

## Slide 19 — Three commands

**On screen:** Live demo — `gofmt`, `go run`, `go build`.

```bash
gofmt -w hello.go           # rewrite the file in standard format
go run hello.go             # compile in a temp place and run
go build -o hello hello.go  # produce a binary (no go.mod needed yet)
./hello                     # run the binary
```

**Explain:**
- `go run` — while learning.  
- `go build` — what you ship (a file you can copy).  
- `go test` exists. We use it on a real function in week 2.

**Today use file names.** There is no `go.mod` until week 4, so skip `go build .`.

**Steps:**
1. Make the file ugly on purpose.  
2. `gofmt -w hello.go` — show the rewrite.  
3. `go run hello.go` — they should see `Hello, Epic Learn`.  
4. `go build -o hello hello.go` then `ls -l hello` then `./hello`.  
5. Say: “The binary stays off GitHub. Next we ignore it.”

---

## Slide 20 — Why Git on day 1

**On screen:** If it is not on GitHub, it is a story you told. The course artefact is the history of your work.

**Say (simple):**  
From today, work lives in commits. From week 4, homework is pull requests. Students who skip Git now will struggle in week 5.

**Steps:**
1. Draw three boxes on the board and leave them up: **working tree → stage (`git add`) → commit**. Then **GitHub (`git push`)**.  
2. Tell them GitHub URLs are a completion gate for the lab.

---

## Slide 21 — Init, ignore, commit

**On screen:** Live demo — identity, `git init`, `.gitignore`, add, commit.

```bash
git config --global user.name  "Your Name"
git config --global user.email "you@example.com"

git init
echo -e "hello\n*.exe" > .gitignore   # we will improve this
git add hello.go .gitignore
git status
git commit -m "Add Hello Epic Learn"
```

The student handout also shows the short form `echo hello > .gitignore`. Either is fine if `hello` is ignored. The starter file `docs/week-01-day-01/starter/.gitignore` also lists `hello.exe`.

**Explain:**
- Working tree = files on disk.  
- Staging = what you chose to keep in the next snapshot.  
- Commit = that snapshot, with a message.  
- `.gitignore` keeps the binary `hello` out of the repo.

**Do not** teach branch/merge today.

**Steps:**
1. Set name and email (their real GitHub email is best).  
2. `git init` in `~/epic-go/hello`.  
3. Write `.gitignore` so `hello` is listed.  
4. `git add hello.go .gitignore` — do not `git add hello`.  
5. `git status` then `git commit -m "Add Hello Epic Learn"`.  
6. If Git says `Please tell me who you are`, run the two `git config` lines.

---

## Slide 22 — A remote is a backup and a classroom

**On screen:**

```bash
git branch -M main
git remote add origin https://github.com/YOU/hello-epic-learn.git
git push -u origin main
```

**Explain:**
- Create an **empty** repo on github.com (no README if you already committed locally).  
- Add the instructor as collaborator if that is how this batch submits.  
- `git clone` copies a repo onto a new machine. We will use it for SMS in week 4.

```bash
git clone https://github.com/YOU/hello-epic-learn.git
cd hello-epic-learn
```

**Auth:** GitHub HTTPS + personal access token, or `gh auth login`. Have a fallback for students with no 2FA yet.

**Steps:**
1. Create the empty GitHub repo on the projector (your demo repo can already exist; for students: empty, no README).  
2. `git branch -M main`, then `remote add`, then `push`.  
3. Open the GitHub page: `hello.go` and `.gitignore` visible; **no** `hello` binary.  
4. Walk the room during push. Typical: 403 token, or unrelated histories because they added a README on the website.  
5. If the binary is on GitHub: add `hello` to `.gitignore`, `git rm --cached hello`, commit, push.

---

## Slide 23 — Done when all of this is true

**On screen:** Lab gate.

**Say (simple):**  
You leave when Go 1.25 works, format-on-save works, both ways of running hello print the message, and I have your GitHub URL. The compiled binary stays off GitHub.

**Gate checklist (also on `docs/week-01-day-01/lab-sheet.html`):**
- [ ] `go version` shows 1.25.x  
- [ ] VS Code formats a Go file on save  
- [ ] `hello.go` prints `Hello, Epic Learn` via `go run` and via `./hello`  
- [ ] GitHub repo contains `hello.go`, not the compiled binary  
- [ ] Show me the GitHub URL before you leave  

**Steps:**
1. Put the gate on the board.  
2. Pair people who are done with people who are stuck.  
3. Typical failures: PATH not reloaded, apt Go, format-on-save off, binary committed, Git identity missing, PowerShell instead of WSL.  
4. Tick your URL sheet (`docs/week-01-day-01/instructor-checklist.md`). Homework is on the student handout — there is no homework slide.

---

## Slide 24 — Week 1 wrap / Week 2 start

**On screen:** Next session.

**Say:**
- If anyone’s install is still broken, we fix it first.  
- Then: variables, types, zero values, operators, strings.  
- Bring a working `go version` and your GitHub URL.

**Homework (handout + `homework.md`):**
- `why-go.md` — half page, own words (template: `why-go.template.md`).  
- Screenshot or paste of `go version` showing **go1.25**.  
- Same GitHub repo as `hello.go`.

**Steps:**
1. Tell them the due date.  
2. If this batch has a second weekday for week 1, you may add a short Git recap and Tour of Go welcome. Do not start slices until week 3.

---

## Slide 25 — Questions

**On screen:** Questions.

**Say (simple):**  
Ask now. Then we finish the lab. I need your GitHub URL before you leave.

**Steps:**
1. Take questions.  
2. Then start or continue the install lab. Stay standing.  
3. End by collecting GitHub URLs and ticking the lab sheet.  
4. Nobody leaves without `go version` showing 1.25.x and a GitHub URL that contains `hello.go`.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class — your own machine
go version   # go1.25.x linux/amd64
# USB: Go 1.25 linux-amd64 tarball from https://go.dev/dl/
# Your hello repo already pushed (git push cannot fail on the projector)

# Install (match the filename on go.dev/dl that morning)
wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
go env GOROOT GOPATH

mkdir -p ~/epic-go/hello
cd ~/epic-go/hello

# After they type hello.go
gofmt -w hello.go
go run hello.go
go build -o hello hello.go
./hello

# Git
git init
echo -e "hello\n*.exe" > .gitignore
git add hello.go .gitignore
git status
git commit -m "Add Hello Epic Learn"
git branch -M main
git remote add origin https://github.com/YOU/hello-epic-learn.git
git push -u origin main
```

**VS Code:** Go extension (Go Team at Google) → **Go: Install/Update Tools** → paste format-on-save JSON.

**Do not today:** `apt install golang-go`, `go build .`, modules lecture, SMS code, slices, REST.

**Files:** `docs/week-01-day-01/install.md` · `troubleshooting.md` · `starter/hello.go` · `starter/.gitignore` · `vscode-settings.json`

---

## Appendix B — Student day checklist (print / share)

1. [ ] `go version` shows go1.25.x  
2. [ ] VS Code folder is `~/epic-go/hello` (or WSL equivalent)  
3. [ ] Go extension installed; save reformats a messy Go file  
4. [ ] `go run hello.go` prints `Hello, Epic Learn`  
5. [ ] `go build -o hello hello.go` then `./hello` prints the same  
6. [ ] GitHub has `hello.go` and `.gitignore`  
7. [ ] Compiled `hello` is **not** on GitHub  
8. [ ] I showed the instructor the GitHub URL  

Homework before next class: `why-go.md` + `go version` proof in the same repo.

---

## Appendix C — Q&A

**Q: Can I `apt install golang-go`?**  
A: Install Go 1.25 from go.dev. The apt package is often too old. We need `go1.25.x`.

**Q: I am on Windows. PowerShell or Ubuntu?**  
A: Ubuntu under WSL2. All course commands live there. VS Code should say **WSL: Ubuntu**.

**Q: `go version` says command not found after I edited `.bashrc`.**  
A: Close the terminal and open a new one, or run `source ~/.bashrc`. Check `echo $PATH` contains `/usr/local/go/bin`.

**Q: Why did `fmt.println` fail?**  
A: Names that start with a capital letter are exported. Use `fmt.Println`.

**Q: Can I `go build .`?**  
A: Today use `go run hello.go` and `go build -o hello hello.go`. `go.mod` starts in week 4.

**Q: GitHub asked for a password and failed.**  
A: Use a personal access token, or `gh auth login`. Create an empty repo with no README if you already committed locally.

**Q: There is a large `hello` file on GitHub.**  
A: That is the compiled binary. Add `hello` to `.gitignore`, `git rm --cached hello`, commit, and push.

**Q: May I use Copilot?**  
A: Yes, if you can explain every line. If you cannot, it is not yours.

**Q: When do we start SMS?**  
A: Week 4. Today is toolchain + first program on GitHub.

**Q: Where is the homework?**  
A: Student handout and `docs/week-01-day-01/homework.md`. There is no homework slide.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Live Go install + `go version` | Long Why Go stories (slides 9–10) |
| Format on save | Extra IDE options (GoLand) |
| Type `hello.go` + `Println` fail | Deep GOROOT/GOPATH talk |
| `gofmt`, `go run`, `go build` | Second binary walkthrough |
| Git commit + GitHub URL | `git clone` demo |

Never skip: **`gofmt` on save** and **GitHub URL with `hello.go`**.  
If install eats time, cut Why Go stories. Keep `gofmt` and Git.

---

*Teaching aid for Week 1 Day 1 presentation — use beside the slides, not instead of them.*
