# Week 5, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-05-day-01.html` (25 slides)  
**Theme:** HTTP, JSON, stdlib then Gin, `GET /health`, Postman. CORS mention only.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Skeleton check, outcomes, why REST now |
| Ideas | 5–6 | HTTP four words; JSON body |
| Live stdlib | 7 | `net/http` Hello — 30 minutes |
| Live Gin | 8–13 | `go get`, health, hello, tiny struct |
| Prove it | 14–17 | Status, 400 pattern, curl, Postman |
| Close + lab | 18–25 | CORS word, layout, gate, homework, Q&A |

Clock from presenter notes:

| Clock | Block | Slides |
| --- | --- | --- |
| 0:00–0:15 | Week 4 skeleton check | 1–2 |
| 0:15–0:30 | Outcomes + why REST now | 3–4 |
| 0:30–0:50 | HTTP + JSON concepts | 5–6 |
| 0:50–1:20 | **Live** `net/http` hello | 7 |
| 1:20–2:10 | Gin, health, hello, minimal struct (**live**) | 8–13 |
| 2:10–2:30 | Status, validation light, curl | 14–16 |
| 2:30–end | Postman lab + PR | 17–end |

**One sentence for the day:** The week-4 process learns to speak HTTP — stdlib first, then Gin, then a Postman 200 on `GET /health`.

**Class flow (big steps for the day)**

1. Spot-check three week-4 skeletons (`sms starting`). Repair a broken module before any Gin.  
2. Draw four HTTP words: method, path, status, body.  
3. Type a throwaway `net/http` Hello and hit it with `curl`.  
4. Add Gin in `backend/`. Replace the print with `GET /health` JSON.  
5. Add `GET /api/hello`. Keep the health keys exact: `status`, `message`.  
6. Prove with `curl -i`, then Postman collection `SMS` → Week 5.  
7. Lab until the gate is green. Homework is PR + Postman proof.

Never skip stdlib HTTP. Never skip a 200 in Postman.

---

## Slide 1 — Title

**On screen:** Week 5, Day 1 — HTTP, JSON, and Gin — the first SMS API you can hit from Postman.

**Say (simple):**  
Week 4 left us a process that prints `sms starting`. Today that process answers the network. First we write a tiny standard-library server so Gin is not magic. Then we ship `GET /health` on port **8080**. There is no database and no JWT today.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **stdlib Hello → Gin health → curl → Postman**.  
3. Tell them the goal is a classmate hitting `http://localhost:8080/health` without reading anyone’s mind.

**Do:** Confirm your own projector backend already returns health 200, and keep a printed lab sheet for every student.

---

## Slide 2 — Since last week

**On screen:** Skeleton first. Then the network.

**Explain simply:**
- `go run ./cmd/server` still prints `sms starting` (or we fix that in 10 minutes).  
- Module path and `internal/` tree are in place. The week-4 PR should be reviewable.  
- Today that process learns to speak **HTTP**. The print becomes a listening server.  
- `gofmt` and no `.env` in git stay the rules.

**Ask:** “Who can still run the week-4 skeleton?” If someone is broken, fix the module first.

**Steps:**
1. Spot-check three skeletons on the projector (30–60 seconds each).  
2. If a module path drifted, restore `student-management-system` before anyone types Gin.  
3. Tell the room: a broken skeleton is today’s first fire.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 5 works, you can…

**Contract with the class (read aloud):**
1. Name HTTP methods, paths, and common status codes.  
2. Write a tiny `net/http` server so you can say what Gin wraps.  
3. Use Gin: router, `gin.Context`, `c.JSON`.  
4. Return JSON with a minimal struct + tags.  
5. Ship `GET /health` on `:8080` and prove it in Postman and `curl`.

**Say:** Functions deepen in week 6. Structs deepen in week 7. Today a handler is a function the router calls. We copy a working shape.

**Steps:**
1. Read the five outcomes as the day’s contract.  
2. Point at outcome 5: Postman proof is the gate.

---

## Slide 4 — Software engineering frame

**On screen:** Why REST before a full functions course?

**Explain:**
- So every remaining week has a **running product**. You copy a handler shape now; you deepen functions and structs inside SMS next.  
- Spiral pacing: just enough theory to ship a vertical slice.  
- Today’s milestone: health JSON. Login waits. Postgres waits.  
- A classmate should hit your API from Postman without reading your brain.

**Board line:** *Incomplete theory is intentional. Product clock matters.*

**Steps:**
1. Point at the milestone line: health JSON.  
2. Say login and Postgres wait.  
3. Reassure: we chose product first on purpose.

---

## Slide 5 — HTTP

**On screen:** Client asks. Server answers.

**Explain simply — board these four words:**

| Word | Plain English |
| --- | --- |
| Method | `GET` read · `POST` create · `PUT` replace · `DELETE` remove |
| Path | `/health` · `/api/hello` · later `/api/students` |
| Status | `200` OK · `400` bad input · `404` missing · `500` server fault |
| Body | Often JSON. Headers carry metadata (`Content-Type`) |

**Say:** Today is almost all `GET` + `200`. The other methods wait for later weeks.

**Steps:**
1. Write the four words on the board and leave them up.  
2. Ask: “If I want to read health, which method?” → `GET`.  
3. Ask: “If the server is fine, which status?” → `200`.

---

## Slide 6 — JSON

**On screen:** The body shape APIs speak.

```json
{
  "status": "ok",
  "message": "Backend is running"
}
```

**Explain simply:**
- Keys are strings. Values: string, number, bool, object, array, null.  
- Go turns structs ↔ JSON with `encoding/json` (and Gin helpers).  
- Wrong JSON from a client → `400` later. Today we mostly **send** JSON.  
- Health keys must match COURSE.md exactly: `status` and `message`.

**Steps:**
1. Show the health payload on the projector.  
2. Say: change a key and the contract fails.  
3. Later you will pretty-print this same body in Postman.

---

## Slide 7 — Live demo: `net/http` Hello

**On screen:** 30 minutes, no Gin.

```go
package main
import ("fmt"; "net/http")
func main() {
    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "hello from stdlib")
    })
    http.ListenAndServe(":8080", nil)
}
```

**Explain simply:**
- `HandleFunc` registers a path and a function.  
- `ListenAndServe` waits on port 8080.  
- The browser or `curl` is the client.  
- Gin is a nicer router on top of this idea.

**Steps (type live — throwaway file or branch):**
1. Create a small file outside SMS, or a scratch branch.  
2. Type the snippet. Run `go run` on that file.  
3. In another terminal:

```bash
curl http://localhost:8080/hello
```

4. Students watch `hello from stdlib`.  
5. Stop the process (Ctrl+C) so port 8080 is free for Gin later.  
6. Say: “You just saw the real HTTP server. Next we put a friendlier router on it.”

**Do not** skip this demo. Students must see `ListenAndServe` before `gin.Default()`.

---

## Slide 8 — Gin

**On screen:** A router + helpers on top of `net/http`.

**Explain simply:**
- Course rule: **stdlib first, Gin for SMS**.  
- You must be able to say what Gin wraps: routing, JSON, middleware later.  
- Add the dependency from `backend/`:

```bash
go get github.com/gin-gonic/gin
go mod tidy
```

**Steps:**
1. `cd backend` on the projector (Windows/WSL: stay in Ubuntu).  
2. Run `go get` live. Open `go.mod` and point at the new `require`.  
3. Run `go mod tidy`.  
4. Tell them: “Missing Gin later almost always means this step was skipped, or they ran `go get` from the wrong folder.”

---

## Slide 9 — Router, context, JSON response

**On screen:** `gin.Default()`, `GET /health`, `c.JSON`.

```go
r := gin.Default()
r.GET("/health", func(c *gin.Context) {
    c.JSON(200, gin.H{
        "status":  "ok",
        "message": "Backend is running",
    })
})
r.Run(":8080")
```

**Explain simply:**
- `gin.Default()` builds the engine and useful defaults.  
- `r.GET` means: when a client asks GET on this path, call this function.  
- `gin.Context` is the per-request bag: params, body, response writers.  
- `gin.H` is `map[string]any` — fine for health. Prefer structs as APIs grow.

**Steps:**
1. Read the snippet line by line.  
2. When you show the polished version, use `http.StatusOK` in place of magic `200`.  
3. Ask: “Who holds the request bag?” → `gin.Context`.

---

## Slide 10 — Structs · minimal

**On screen:** Just enough for JSON tags.

```go
type HealthResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
}

c.JSON(http.StatusOK, HealthResponse{
    Status:  "ok",
    Message: "Backend is running",
})
```

**Explain simply:**
- Exported fields (capital letters) are what JSON can see.  
- The tag renames the wire name (`Status` → `"status"`).  
- Deep structs are week 7 — copy this pattern today.

**Steps:**
1. Show one struct only. Skip embedding and methods.  
2. Point at the capital `S` in `Status` and the tag `json:"status"`.  
3. Say: “`gin.H` is fine today. This struct is the pattern you will reuse.”

---

## Slide 11 — SMS milestone

**On screen:** `GET /health` — the contract.

```text
GET http://localhost:8080/health

200 OK
{
  "status": "ok",
  "message": "Backend is running"
}
```

**Explain simply:**
- Keep the JSON keys exact.  
- Also add `GET /api/hello` with a small JSON message (practice).  
- Listen on **:8080**.  
- Health can live in `main` today; an `internal/routes` package is fine if they are ready.

**Steps:**
1. Write the contract on the board and leave it up.  
2. Say: “This is the target. Same keys, same port.”  
3. Point at hello as the practice route.

---

## Slide 12 — Live demo: Wire health into `cmd/server`

**On screen:** Replace the `sms starting` print.

```go
package main
import (
    "net/http"
    "github.com/gin-gonic/gin"
)
func main() {
    r := gin.Default()
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status": "ok", "message": "Backend is running",
        })
    })
    r.Run(":8080")
}
```

**Explain simply:**  
The print goes away. `main` builds a Gin engine, registers `/health`, and listens on `:8080`. Leave the process running so curl and Postman can hit it.

**Steps:**
1. Open `cmd/server/main.go`. Remove the print.  
2. Type the Gin health handler.  
3. From `backend/`:

```bash
go run ./cmd/server
```

4. Leave the process running for curl and Postman.  
5. Hit `curl -i http://localhost:8080/health`. Show **200** and the exact JSON.

Starter to copy if needed: `docs/week-05-day-01/starter/backend/cmd/server/main.go`.

---

## Slide 13 — `GET /api/hello`

**On screen:** Second route.

```go
r.GET("/api/hello", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "message": "hello from SMS",
    })
})
```

**Explain simply:**
- Groups come later; a full path is fine for day 1.  
- Stretch homework: hard-coded `GET /api/students` JSON array — still no DB.

**Steps:**
1. Add the hello route beside health. Restart the server.  
2. `curl -s http://localhost:8080/api/hello`.  
3. Say: stronger students can later add the hard-coded students array as stretch. The room gate is health + hello.

---

## Slide 14 — Status codes

**On screen:** Pick the number that matches the story.

| Code | Story |
| --- | --- |
| 200 | Success with a body (health, hello) |
| 201 | Created — next weeks for POST student |
| 400 | Client sent junk. Your validation said no |
| 404 / 500 | Missing resource / you crashed or failed internally |

**Explain simply:**  
Today is mostly 200. We plant 400 for the next slide.

**Steps:**
1. Point at 200: “This is today’s number.”  
2. Point at 400: “We will see the idea in one minute.”  
3. Ask: “Health missing on a typo path?” → 404.

---

## Slide 15 — Validation · light

**On screen:** Reject bad input with 400.

```go
// idea for later POSTs — not required on /health
if name == "" {
    c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
    return
}
```

**Explain simply:**
- Health has no body — still teach the pattern once.  
- Consistent error JSON helps Postman and the future frontend.  
- Return a status and a message. Keep the handler running.

**Steps:**
1. Keep this to about one minute. Full validation waits for weeks 7 and 9.  
2. Read the snippet. Say: “Later POST student will use this idea.”  
3. Move on. Nobody needs to implement 400 on `/health`.

---

## Slide 16 — Live demo: curl

**On screen:** Prove it from the terminal.

```bash
curl -i http://localhost:8080/health
curl -s http://localhost:8080/api/hello | jq .
```

**Explain simply:**
- `-i` shows the status line and headers.  
- If the port is busy, someone else’s server is still running — stop it or change port temporarily.  
- `jq` is optional pretty-print.

**Steps:**
1. Students type `curl -i` themselves. Watch them.  
2. Confirm the first line is `HTTP/1.1 200 OK`.  
3. Confirm the body keys.  
4. If `connection refused`: the server is down. Start it.  
5. If `address already in use`: find and stop the old process (`lsof -i :8080`).

---

## Slide 17 — Postman

**On screen:** The GUI you will live in.

**Explain simply:**
- New request → method GET → URL `http://localhost:8080/health` → Send.  
- Expect **200** and the JSON body. Screenshot for homework.  
- Start a collection: `SMS` → folder Week 5 → requests Health, Hello.  
- Save the collection; you will add Students in week 7.

**Steps:**
1. Walk the room installing Postman (or Insomnia).  
2. Project one request: GET, `http://localhost:8080/health`, Send.  
3. Show 200 + pretty JSON.  
4. Help them save collection `SMS` / folder `Week 5`.  
5. WSL: Windows Postman to a Linux server on `localhost` usually works. If it fails, try `127.0.0.1`. Use `http://`, never `https://`.

---

## Slide 18 — CORS · mention only

**On screen:** Browsers are pickier than Postman.

**Say (one slide, then move on):**
- Postman and `curl` are not browsers. They ignore CORS.  
- The React app on `:5173` will need CORS later (week 15).  
- Know the word exists. CORS code waits until that week.

**Steps:**
1. Read the three bullets.  
2. Say: “If Postman works, you passed today’s client test. Browsers come in week 15.”  
3. Advance. Treat this as a pace valve.

---

## Slide 19 — Project shape

**On screen:** Where does this code live?

**Explain simply:**
- **Minimum today:** routes in `cmd/server/main.go` so it runs.  
- **Better:** `internal/routes` registers `/health`; `main` only builds the engine and `Run`.  
- Handlers package can wait until the week-6 refactor. Perfect layers are optional today.

```bash
go run ./cmd/server
# listen :8080
```

**Steps:**
1. Accept a messy `main` if health works.  
2. Praise anyone who extracts routes.  
3. Say: week 6 moves handler bodies out of `main`. Keep health green first.

---

## Slide 20 — Lab gate

**On screen:** Done when all of this is true.

**Say (simple):**  
The lab is done when Gin is in `go.mod`, health and hello return JSON on `:8080`, curl and Postman show 200, and the work is committed.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] I saw a stdlib `net/http` hello (class demo or my own)  
- [ ] Gin is in `go.mod`  
- [ ] `GET /health` returns status/message JSON  
- [ ] `GET /api/hello` returns JSON  
- [ ] `curl -i` shows 200  
- [ ] Postman collection started; Health request 200  
- [ ] Changes committed / PR started  

**Steps:**
1. Put the gate on the board.  
2. Hand out lab sheets. Remaining class time = lab.  
3. Typical fires: wrong port, forgot `go get`, Postman using `https`, WSL `0.0.0.0` vs `localhost` confusion.  
4. Sign off only after you **see** 200 + URL.

---

## Slide 21 — Homework

**On screen:** PR + Postman proof.

**Explain:**
- PR: health + hello working on `:8080`.  
- README: how to run + example `curl`.  
- Attach / commit a Postman 200 screenshot (or export collection).  
- **Stretch:** `GET /api/students` returns a hard-coded JSON array (no DB).

README proof they should copy:

```bash
cd backend
go run ./cmd/server
curl -i http://localhost:8080/health
```

**Steps:**
1. Read `homework.md` due date aloud.  
2. Screenshot path: PR description or `docs/postman-health.png`.  
3. Repeat: JWT and Postgres are out of scope this week.

---

## Slide 22 — Next session

**On screen:** Week 6 — functions and methods inside SMS.

**Explain simply:**
- Extract handlers from `main` into a handlers package.  
- `defer`, multiple returns — deepen, still in your API.  
- Bring a green health endpoint.

**Steps:**
1. Say: student CRUD waits.  
2. Ask them to keep week-5 health green before week 6.  
3. Optional pre-class: Postman collection ready.

---

## Slide 23 — Words to keep

**On screen:** Handler · Status code · JSON · Gin.

**Say (simple):**  
These four words should come out clean next week. Handler is the function. Status code is the number. JSON is the body. Gin is the router on top of `net/http`.

**Oral quiz (keep it light):**
- **Handler** — “What does the router call?” → a function for a method+path  
- **Status code** — “What does 200 mean?” → success / OK  
- **JSON** — “What body shape do APIs speak?” → keys and values as text  
- **Gin** — “What does Gin wrap?” → routing and helpers over `net/http`

**Steps:**
1. Ask two volunteers two of the four words.  
2. Correct gently. Leave the cards on screen for 20 seconds.

---

## Slide 24 — Safety

**On screen:** Still true on an API week.

**Say (simple):**  
An API week still keeps secrets out of git, keeps binaries out of git, and keeps port 8080 clear. Postman is the client for today.

**Four rules:**
1. No secrets in git. `.env` stays ignored.  
2. Do not commit the binary from `go build`.  
3. Port 8080 conflict: find and stop the old process.  
4. Postman is enough today. React is week 15.

**Steps:**
1. Read the four rules.  
2. Spot-check one `git status` for a binary or `.env`.  
3. Remind WSL students to stay in Ubuntu for `go run`.

---

## Slide 25 — Questions

**On screen:** Questions → then stdlib demo → Gin health → curl/Postman lab.

**Say (simple):**  
Take questions, then the room works the lab: stdlib Hello if anyone missed it, Gin health, curl, Postman.

**Steps:**
1. Anyone still missing the stdlib demo: show them the throwaway Hello.  
2. Everyone: Gin in `go.mod`, health + hello on `:8080`.  
3. Prove with `curl -i` and Postman 200.  
4. Start the PR. Stretch after the gate is green.  
5. After Q&A, walk the room. Pair someone stuck with someone done.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
# Confirm week-4 skeleton still runs on projector
cd backend && go run ./cmd/server   # expect sms starting, then stop

# Stdlib throwaway (stop it before Gin)
# go run hello.go
curl http://localhost:8080/hello

# Gin
cd backend
go get github.com/gin-gonic/gin
go mod tidy
go run ./cmd/server

curl -i http://localhost:8080/health
curl -s http://localhost:8080/api/hello
```

Health handler reset:

```go
r.GET("/health", func(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Backend is running",
	})
})
```

**Files to open (max two):**
1. `cmd/server/main.go` (routes today)  
2. Postman collection `SMS` / Week 5 / Health

**Typical failures:**

| Symptom | Fix |
| --- | --- |
| `connection refused` | server not running / wrong port |
| port already in use | kill old process |
| package gin not found | `go get` + tidy from `backend/` |
| empty body | wrong path or method |
| JSON keys differ | match `status` / `message` exactly |
| Postman red | use `http://localhost:8080/health` |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week-4 skeleton still ran (`sms starting`)  
2. [ ] I saw stdlib `net/http` hello  
3. [ ] Gin is in `go.mod`  
4. [ ] `GET /health` returns exact JSON (`status` / `message`)  
5. [ ] `GET /api/hello` returns JSON  
6. [ ] `curl -i` shows 200  
7. [ ] Postman collection `SMS` started; Health 200 screenshot  
8. [ ] Committed / PR started  

---

## Appendix C — Q&A

**Q: Must we use Gin after seeing stdlib?**  
A: Yes for SMS. Stdlib is so you can say what Gin wraps. The product uses Gin from today onward.

**Q: Can health live in `main`?**  
A: Yes today. Week 6 extracts handlers. A routes package is welcome if you already have one.

**Q: Must health JSON use a struct?**  
A: `gin.H` with the exact keys is enough to pass. The struct + tags slide is the pattern for later.

**Q: Postman works; the browser complains about CORS.**  
A: Expected. CORS is a browser rule. We mention the word today and write CORS code in week 15.

**Q: Do we need Postgres or JWT this week?**  
A: Keep the API at health + hello. Login and the database come later.

**Q: WSL: Postman on Windows cannot connect.**  
A: Try `http://127.0.0.1:8080/health`. Confirm the server listens on `:8080` from Ubuntu.

**Q: Port 8080 is busy.**  
A: Stop the old `go run` or stdlib Hello. `lsof -i :8080` finds it.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Stdlib `net/http` Hello (slide 7) | Deep JSON trivia |
| Live Gin health + exact JSON | Struct deep-dive; `gin.H` is enough |
| `curl -i` + one Postman 200 | Hello route stretch students only |
| Lab gate on the board | CORS talk beyond the word |

Never skip: **stdlib HTTP** + **a 200 on `/health` in Postman**.

---

*Teaching aid for Week 5 Day 1 presentation — use beside the slides.*
