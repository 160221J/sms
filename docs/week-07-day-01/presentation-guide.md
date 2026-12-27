# Week 7, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-07-day-01.html` (26 slides)  
**Theme:** Structs, JSON tags, in-memory students — create and list in class; update/delete as homework.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge from week 6, outcomes, JSON as a contract |
| Core ideas | 5–12 | Structs, tags, methods, embedding light, interfaces, `io.Reader`, map store, three routes |
| Live demo | 13–18 | Model, POST, GET list/id, Postman, 400, 404 |
| Lab + close | 19–26 | Gate, homework, next week, vocabulary, layout, limits, safety, Q&A |

**One sentence for the day:** Give students a shared JSON shape, store them in a map in memory, and return honest 201 / 200 / 400 / 404 — still no database, still no JWT.

**Class flow (big steps for the day)**

1. Spot-check week 6: health + hello still 200; `internal/handlers` exists.  
2. Teach structs and JSON tags until the wire names are `first_name`, not `FirstName`.  
3. Show a tiny interface (`error`) and why `ShouldBindJSON` can read an HTTP body.  
4. Put students in `map[int]Student` (or a slice) with a `nextID`.  
5. Live-demo POST, GET list, GET :id, bad JSON → 400, missing id → 404.  
6. Lab: students ship create + list (+ get by id) in Postman.  
7. Homework: PUT + DELETE. Week 8 moves the map out of the handler.

---

## Slide 1 — Title

**On screen:** Week 7, Day 1 — Structs, JSON tags, and in-memory students — create and list via Postman.

**Say (simple):**  
Week 6 gave you handlers. Today those handlers store **real student records**. The records live in memory for now. We create and list in class. Update and delete are homework.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **Struct → JSON tags → map store → POST/GET**.  
3. Say: “No JWT. No Postgres. Product grows in memory first.”

**Do:** Confirm a starter (or your week-6 sample) still serves `GET /health` on `:8080` before class.

---

## Slide 2 — Since last week

**On screen:** Handlers extracted. Now give them data shapes.

**Explain simply:**
- Health + hello still 200. `internal/handlers` is real.  
- Methods vs functions, and why handlers used a pointer receiver, come back as a cold-call.  
- Today we add **structs** and an **in-memory student store**.  
- Still no database. Still no JWT.

**Ask:** “What is a method, and why did `StudentHandler` use `*StudentHandler`?”  
If someone is stuck on week-6 layout, fix that in the **first 10 minutes only**, then move on.

**Steps:**
1. Hit `GET /health` on one volunteer laptop (30 seconds).  
2. List leftovers on the board: missing handlers folder, hello not 200.  
3. Tell the room: today’s new work starts after that short repair window.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 7 works, you can…

**Contract with the class (read aloud):**
1. Define a struct with exported fields and composite literals.  
2. Round-trip JSON with tags like `` `json:"first_name"` ``.  
3. Explain a tiny interface (`error`) and “accept interfaces, return structs.”  
4. Store students in a `map[int]Student` (or a slice).  
5. Ship `POST /api/students`, `GET /api/students`, `GET /api/students/:id`.

**Say:** Lab today is **create + list**. Get-by-id is on the gate. PUT and DELETE are homework, not a reason to skip 400 on bad JSON.

**Steps:**
1. Read the five outcomes aloud.  
2. Circle “create + list” as today’s lab, and “400” as a never-skip.  
3. Tell them homework is PUT + DELETE after the gate is green.

---

## Slide 4 — Software engineering frame

**On screen:** A model is a shared language.

**Explain:**
- JSON field names are a **contract** with Postman, and later with the React client.  
- Tags keep Go names (`FirstName`) and wire names (`first_name`) both readable.  
- SMS fields: first/last name, email, phone, course, date of birth.  
- Same shapes go to Postgres in week 14. Change the wire names now and you pay twice later.  
- Invalid JSON → **400**, not a panic.

**Board line:** *Tags are the API contract.*

**Steps:**
1. Point at `docs/week-07-day-01/starter/backend/internal/models/student.go` (or the course repo model).  
2. Say: “If Postman sends `FirstName` and your tag is `first_name`, the field arrives empty. That is a contract bug, not a Postman mystery.”

---

## Slide 5 — Structs

**On screen:** Named fields, one type.

**Explain simply:**
- A struct is a named group of fields — one `Student` holds ID, names, email, course.  
- Capital first letter = **exported** (other packages, and JSON by default, can see it).  
- A composite literal sets the fields you care about; the rest get **zero values** (empty string, 0) — same idea as week 2.

**Live type this (do not paste a finished repo first):**

```go
type Student struct {
    ID        int
    FirstName string
    LastName  string
    Email     string
    Course    string
}

s := Student{FirstName: "Ada", LastName: "Lovelace", Course: "SE"}
fmt.Println(s.FirstName)
```

**Steps:**
1. Type the struct on the projector.  
2. Print `s.FirstName` and then `s.ID` — show that ID is `0` until we assign it.  
3. Ask: “Why is `FirstName` capitalized?” → exported.

---

## Slide 6 — JSON tags

**On screen:** Wire names that match the API.

**Explain simply:**
- Without tags, JSON keys follow Go names: `FirstName`.  
- The API wants `first_name`. The backtick tag is that rename.  
- Match this course’s tags. Database tags wait until week 14.

**Show both shapes:**

```go
type Student struct {
    ID        int    `json:"id"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
    Email     string `json:"email"`
    Course    string `json:"course"`
}
```

**Steps:**
1. Marshal the untagged struct once — show `"FirstName"` on screen.  
2. Add tags, marshal again — show `"first_name"`.  
3. Say: “Lab gate: tags match `first_name` style. Spot-check this before you leave.”

---

## Slide 7 — Methods on structs

**On screen:** Behaviour next to data.

**Explain:**
- A method is a function attached to a type: `(s Student) FullName()`.  
- A **value receiver** is fine for a read-only helper.  
- A store or handler that **mutates the map** uses a **pointer receiver** on the handler type — same preview as week 6.

**Say:** Keep week-6 `handlers.FullName` if you already have it. Adding `Student.FullName` is optional, not the lab.

**Steps:**
1. Show `func (s Student) FullName() string`.  
2. Point at the handler type: mutations stay on `*StudentHandler`.  
3. Do not start a pointer lecture — that is week 8.

---

## Slide 8 — Embedding · light

**On screen:** Composition, not inheritance.

**Explain simply:**
- Go has no class tree. You can **embed** a smaller struct so its fields show up on the outer type.  
- Example: `Timestamps` with `created_at` inside `Student`.  
- This is optional today. Do not force embedding in the lab.

**Board:** *Has-a / compose. Not extends.*

**Steps:**
1. Spend at most 3 minutes.  
2. If create/list is already late, read the slide and skip live code.  
3. Say: “You can finish the lab with a flat `Student` struct.”

---

## Slide 9 — Interfaces · light

**On screen:** Small surfaces. `error` is an interface.

**Explain:**
- An interface is a list of methods. Anything that has those methods “fits.”  
- `error` is the interface everyone already uses: `Error() string`.  
- **Accept interfaces, return structs** — depend on behaviour; hand back concrete values.  
- Today you may still return `[]Student`. Plant the proverb. The repository **interface** lands later (week 8 is a concrete repo; week 13 uses a store for tests).

**Ask:** “Have you already checked `if err != nil`?” → that `err` is an interface value.

**Steps:**
1. Write `type error interface { Error() string }` on the board.  
2. One sentence: “Do not over-abstract today. Concrete types are fine.”  
3. Move on.

---

## Slide 10 — io.Reader

**On screen:** The request body is a reader.

**Explain simply:**
- `io.Reader` = something you can read bytes from.  
- `io.Writer` = something you can write bytes to.  
- Gin’s `c.Request.Body` is a reader. `ShouldBindJSON` reads it into your struct.  
- That is why small interfaces matter: one decode path works for files, buffers, and HTTP bodies.

**Say:** You do **not** need to implement `Reader` today. You need the picture: the body is bytes, the struct is the shape, bind is the decode.

**Steps:**
1. Point at `ShouldBindJSON` in a handler (yours or week-6 leftover if any).  
2. Say: “If bind fails, we return 400 — we do not crash.”  
3. Keep this under two minutes.

---

## Slide 11 — In-memory store

**On screen:** `map[int]Student` is enough this week.

**Explain:**
- `students = map[int]models.Student{}` lives in the process. Restart wipes it. That is expected.  
- Create: assign `nextID`, store, increment.  
- List: range the map. **Order is not promised** — sort by id if tests or screenshots need order.  
- Get by id: comma-ok. Missing → 404.  
- A slice store is also OK if they prefer it.  
- `sync.Mutex` is an optional one-liner. Real lock teaching is week 12. A quiet single-user lab can skip a deep mutex talk.

**Steps:**
1. Draw the map on the board: `1 → Ada`, `2 → Grace`, `nextID = 3`.  
2. Say: “List order may shuffle. That is maps, not a bug.”  
3. Mention mutex in one sentence, then leave it.

---

## Slide 12 — SMS milestone

**On screen:** Three routes today.

**Explain:**

```text
POST /api/students          → 201 + created student
GET  /api/students          → 200 + array
GET  /api/students/:id      → 200 or 404

No JWT. No Postgres.
```

- Body uses `first_name`, `last_name`, `email`, `course`, …  
- Bad JSON or missing required fields → **400** with `{"error":"..."}`.

**Board the three routes** and leave them up through the lab.

**Steps:**
1. Write the table on the board.  
2. Add: `bad JSON → 400`.  
3. Say: “Homework adds PUT + DELETE. Lab ends when create + list + get/404 + 400 work.”

---

## Slide 13 — Live demo: models

**On screen:** Add `internal/models/student.go`.

**Say (simple):**  
The student is now a real type, not loose strings in a handler. Tags decide the JSON names Postman will send and receive.

**You do this for real.** Start from week-6 layout if possible; the kit is `docs/week-07-day-01/starter/backend/`.

**Steps:**
1. Create `internal/models/student.go` with package `models`.  
2. Type `Student` with tags: `id`, `first_name`, `last_name`, `email`, `phone`, `course`.  
3. Optional: a `CreateStudentRequest` without `id` (server assigns id).  
4. `go build ./...` so import path mistakes die now, not during Postman.

**Pace:** Skip `time.Time` for date of birth if you are slow. A string DOB (or no DOB) is fine for week 7.

---

## Slide 14 — Live demo: Create

**On screen:** `POST /api/students`.

**Explain:**
- Bind JSON into a struct.  
- Bind error → 400 `{"error":"invalid json"}`.  
- Assign id, store in the map, return **201** with the saved student.  
- `ShouldBindJSON(&req)` needs the **address** of the struct — forgetting `&req` panics.

**Steps:**
1. Show `Create` (starter or live-typed).  
2. Start the server: `go run ./cmd/server`.  
3. Postman POST with the Ada body. Show **201** and `"id": 1`.  
4. Send `{` only (broken JSON). Show **400**.  
5. If tags are missing, JSON shows `FirstName` — fix tags before moving on.

---

## Slide 15 — Live demo: List + get

**On screen:** `GET` collection and by id.

**Explain:**
- Register three routes: POST create, GET list, GET `:id`.  
- `c.Param("id")` is a **string**. Convert with `strconv.Atoi`.  
- Comma-ok on the map: missing key → 404.

**Steps:**
1. Create two students.  
2. `curl -s localhost:8080/api/students` — say out loud that order may vary.  
3. GET `/api/students/1` → 200.  
4. GET `/api/students/999` → 404.  
5. GET `/api/students/abc` → 400 (bad id type).

---

## Slide 16 — Postman

**On screen:** Collection grows.

**Explain:**
- New folder: **Week 7** — Create student, List students, Get by id.  
- Create: Body → raw → JSON. Header: `Content-Type: application/json`.  
- Save an example 201 response. Homework will add Update / Delete.

**Body to paste:**

```json
{
  "first_name": "Ada",
  "last_name": "Lovelace",
  "email": "ada@example.com",
  "phone": "0770000000",
  "course": "SE"
}
```

**Steps:**
1. Build the three requests on the projector.  
2. Walk the room for trailing commas and `form-data` instead of raw JSON.  
3. Tell them: “A pretty 201 screenshot is evidence, not a substitute for a working collection.”

---

## Slide 17 — Validation

**On screen:** Reject junk with 400.

**Explain:**
- `ShouldBindJSON` fails → 400.  
- Empty `first_name` / `email` → 400 with a clear `error` string (starter requires `first_name`, `email`, and `course`).  
- Do not panic. Do not return **500** for bad client input.  
- Gin `binding:"required"` is fine if you introduce a request struct.

**Steps:**
1. One live 400 is enough: broken JSON **or** empty `first_name`.  
2. Show the JSON body, not an HTML error page.  
3. Say: “500 means the server broke. 400 means the client sent junk.”

---

## Slide 18 — 404

**On screen:** Missing id is not a server crash.

**Explain:**
- Same comma-ok idea as week 3 maps.  
- Unknown id → `{"error":"student not found"}` with status 404.  
- Wrong id type (`/api/students/abc`) → 400, because that is bad input, not “not found.”

**Steps:**
1. Show the `ok` check in `GetByID`.  
2. Hit 999 and `abc` once each.  
3. Ask: “Why is missing student 404, not 500?” → the handler worked; the row is absent.

---

## Slide 19 — Lab gate

**On screen:** Done when all of this is true.

**Say:** You can leave when create, list, get/404, and 400 all work in Postman. Update and delete wait for homework.

**Gate checklist (also on `lab-sheet.html`):**
- [ ] `models.Student` with `first_name`-style JSON tags  
- [ ] Postman **POST** `/api/students` → 201  
- [ ] Postman **GET** list shows it  
- [ ] Get by id works; unknown id → 404  
- [ ] Broken JSON → 400  
- [ ] Health still green; commit / PR started  

**Steps:**
1. Put the gate on the board.  
2. Tell them: update/delete are **not** required to leave today.  
3. Walk: sign off only after you **see** create + list on their machine.

**Instructor walk:** Missing tags (`FirstName` in JSON), `Atoi` skipped, and a server restart that “lost” the student are the three usual fires.

---

## Slide 20 — Homework

**On screen:** Update + delete.

**Explain simply:** After class, finish the CRUD story: PUT replaces a student, DELETE removes one. Missing ids stay 404. Bad JSON stays 400.

**Give them this (full list in `homework.md`):**
1. `PUT /api/students/:id` — replace fields; missing → 404; bad JSON → 400.  
2. `DELETE /api/students/:id` — remove; missing → 404. 200 or 204 is fine — **document** which.  
3. Postman screenshots or collection export in the PR.  
4. Still no JWT / Postgres.

**Stretch:** reject empty `first_name` / `email`; return `full_name`; sort list by id.

**Steps:**
1. Write the due date on the board.  
2. Say: “Lab routes must stay green when you add PUT/DELETE.”  
3. Point at the starter: `Update` / `Delete` exist there as a reference **after** they try — do not paste the homework in class.

---

## Slide 21 — Next session

**On screen:** Week 8 — pointers, memory, repository layer.

**Explain:**
- Move the map into a `StudentRepository`.  
- Handlers call the repo — HTTP must not own storage forever.  
- Bring working create + list (and homework update/delete if done).

**Say:** Do **not** extract the repository today unless someone finishes early and asks. Week 7 storage can stay in the handler file.

**Steps:**
1. Pre-class ask: working week-7 API on `:8080`.  
2. Tell them to bring a notebook — week 8 homework includes a memory sketch.

---

## Slide 22 — Words to keep

**On screen:** Struct · JSON tag · Interface · In-memory.

**Oral quiz (keep it light):**
- **Struct** — “What groups FirstName and Email?” → a struct type  
- **JSON tag** — “Why does JSON say `first_name`?” → the tag  
- **Interface** — “Name one interface you already use.” → `error`  
- **In-memory** — “What happens on restart?” → students are gone  

**Say:** Next week we will reuse these four words when the map moves into a repository.

**Steps:**
1. Call on four different people.  
2. Correct gently if they mix “tag” with “field.”  
3. Move on — keep the quiz under two minutes.

---

## Slide 23 — Layout reminder

**On screen:** Where the new files live.

```text
backend/
  cmd/server/main.go
  internal/models/student.go
  internal/handlers/
    health.go
    hello.go
    student.go          # Create, List, GetByID (+ homework Update/Delete)
    name.go
```

**Say:** The map can live in the student handler file this week. `cmd/server` only wires routes.

**Steps:**
1. Open the starter tree on the projector for 30 seconds.  
2. Ask: “Where does `models.Student` live?” → `internal/models`.  
3. Ask: “Where do we register POST?” → `main.go`.

---

## Slide 24 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not durable — restart wipes students.  
- Not multi-user safe yet — races possible under load (week 12).  
- Not authenticated — anyone can POST (week 15).  
- That is intentional spiral teaching. A map store is a real first product step.

**Board line:** *Memory now. Postgres in week 14. Auth in week 15.*

**Steps:**
1. Read the four bullets.  
2. Say: “A toy store is still the right first product. Do not feel behind because data dies on restart.”  
3. Remind them week 8 only moves the map — it does not add a database.

---

## Slide 25 — Safety

**On screen:** Still true with POST bodies.

**Three rules:**
1. Never log passwords (none today — keep the habit).  
2. Do not commit real emails of classmates without consent — use `example.com`.  
3. `gofmt`; no binaries; `.env` still ignored.

**Explain simply:** POST bodies now carry emails and names. Treat them as classroom examples, not real personal data.

**Ask:** “Is `ada@example.com` OK in a screenshot?” → yes.

**Steps:**
1. Read the three rules.  
2. Ask the example.com question.  
3. Spot one README or commit for a real classmate email if you see one during lab.

---

## Slide 26 — Questions

**On screen:** Questions → then models → create → list → Postman lab.

**Say:** Answer a few questions, then start the lab. The rest of class is typing, not more slides.

**Steps:**
1. Add `models.Student` with tags.  
2. Implement POST create (201) and GET list.  
3. Add GET `:id` / 404 and bad JSON → 400.  
4. Prove it in Postman; start the PR.

**Do:** Leave the three routes and the lab gate on the board. Collect PR URLs on the instructor checklist.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
cd docs/week-07-day-01/starter/backend   # or your sample repo
gofmt -l .
go run ./cmd/server

# During demo
curl -s localhost:8080/health

curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com","phone":"0770000000","course":"SE"}'

curl -s localhost:8080/api/students
curl -s localhost:8080/api/students/1
curl -s localhost:8080/api/students/999    # 404
curl -s localhost:8080/api/students/abc    # 400

# Bad JSON → 400
curl -s -X POST localhost:8080/api/students \
  -H 'Content-Type: application/json' \
  -d '{'
```

**Files to open (max two):**
1. `internal/models/student.go` (tags)  
2. `internal/handlers/student.go` (Create / List / GetByID)

**Room fires:**
| What they see | Fix |
| --- | --- |
| JSON shows `FirstName` | Add `` `json:"first_name"` `` |
| 400 on every POST | Raw JSON + `Content-Type: application/json`; no trailing comma |
| Empty list after create | Same process? Server restarted? |
| 404 for a valid id | `strconv.Atoi(c.Param("id"))` |
| Panic on bind | `ShouldBindJSON(&req)` |

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week 6 health + hello still 200  
2. [ ] `models.Student` with `first_name` tags  
3. [ ] POST `/api/students` → 201  
4. [ ] GET list shows the new student  
5. [ ] GET `:id` works; unknown id → 404  
6. [ ] Broken JSON → 400  
7. [ ] Health still green; commit / PR started  
8. [ ] Homework noted: PUT + DELETE (after class)  

---

## Appendix C — Q&A

**Q: Do we need Postgres today?**  
A: No. The map is the store. Restart clears it — that is expected.

**Q: Must the list be in id order?**  
A: Map range does not promise order. Sorting by id is stretch / homework polish.

**Q: Slice or map?**  
A: Either is fine. Map by id makes get/update/delete easier.

**Q: Do we add a repository today?**  
A: No. That is week 8. Storage in the handler file is OK this week.

**Q: Is mutex required to pass?**  
A: No deep mutex talk today. Starter uses a mutex; week 12 teaches it. A simple map is enough for the lab.

**Q: Why 400 for `abc` and 404 for `999`?**  
A: `abc` is not an id (bad input). `999` is a well-formed id with no student.

**Q: Are PUT and DELETE required to leave lab?**  
A: No. They are homework. The lab gate is create, list, get/404, 400, health.

**Q: Can we use Copilot?**  
A: Yes — if you can explain every line you show.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Tags demo (`FirstName` vs `first_name`) | Embedding live code |
| POST + 400 on bad JSON | `io.Reader` deep talk |
| GET list + 404 | Generics / “interfaces of interfaces” |
| Lab gate on the board | Mutex internals |
| Models file layout | Date of birth as `time.Time` |

Never skip: **JSON tags** + **400 on bad JSON** + **create/list in Postman**.

---

*Teaching aid for Week 7 Day 1 presentation — use beside the slides, not instead of them.*
