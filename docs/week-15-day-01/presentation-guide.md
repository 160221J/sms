# Week 15, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-15-day-01.html` (26 slides)  
**Theme:** Auth, frontend wiring — JWT HS256, Bearer middleware, CORS for localhost:5173, React/Vite login.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Bridge, outcomes, application flow |
| Core ideas | 5–12 | JWT, login, middleware, CORS, React, debug, milestone, lab |
| Live + lab | 13–17 | 401→200, React token, CORS, pitfalls, gate |
| Close | 18–26 | Homework, next week, vocabulary, limits, status map, Q&A |

**One sentence for the day:** Browser → Vite → Gin → JWT → repository → Postgres — today we decide who may call the API and wire React login for real.

**Class flow (big steps for the day)**

1. Confirm student CRUD still hits Postgres (week 14).  
2. Draw the full request path and leave it on the board.  
3. Show JWT issue/validate (HS256 + `JWT_SECRET`).  
4. Protect student routes with Bearer middleware; leave register/login public.  
5. Enable CORS for `http://localhost:5173`.  
6. Live: curl List without token (401) then with Bearer (200).  
7. Live: React login → `localStorage.token` → axios Bearer header.  
8. Lab: Postman E2E **and** React E2E; teach the debug map (401 vs 404 vs 500 vs CORS vs wrong `VITE_API_URL`).

---

## Slide 1 — Title

**On screen:** Week 15, Day 1 — Auth, frontend wiring, project completion — JWT, Bearer, CORS, React.

**Say (simple):**  
Students are already in Postgres. Today we decide **who** may call the API, and we wire the provided React app for real login — not a fake token.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board: **JWT → Bearer → CORS → React**.  
3. Tell them the goal is: register → login → Bearer `GET /api/students` in **both** Postman and React.

**Do:** Confirm Postgres is up and the `sms` schema is migrated on the projector machine before class starts.

---

## Slide 2 — Since last week

**On screen:** Postgres holds students. Now who may call the API?

**Explain simply:**
- Week 14: student CRUD hits Postgres with `$1` placeholders. That stays.  
- Today we **unlock auth**: JWT (HS256), Bearer middleware, protect student routes.  
- Then we wire the provided Vite React app against **their** API.

**Ask:** “Is `GET /api/students` public right now?”  
If yes — we’ll lock it today. If someone already locked it, great; use them as the demo machine.

**Steps:**
1. Spot-check one volunteer: List still returns students (even if public).  
2. Tell the room: after today, that same call without a token must be **401**.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 15 works, you can…

**Contract with the class (read aloud):**
1. Issue and validate a JWT with HS256.  
2. Protect student routes; leave `POST /api/register` and `POST /api/login` public.  
3. Enable CORS for `http://localhost:5173`.  
4. Login from React and call `GET /api/students` with a Bearer token.  
5. Debug **401 vs 404 vs 500 vs CORS vs wrong `VITE_API_URL`**.

**Say:** Passing today is a working auth path + knowing why Postman can succeed when the browser fails. `Students.jsx` may stay a stub — stretch only.

---

## Slide 4 — Software engineering frame / application flow

**On screen:** Browser → Vite → Gin → JWT middleware → repository → Postgres.

**Explain:**
- This is the whole story for the rest of the course. Draw it once and leave it up.  
- Passwords: **bcrypt hashes** in the DB. Never log the raw password.  
- JWT: the client-held session credential (signed claims). Not a password.  
- Homework tonight: README runbook (Postgres + backend + frontend) + one real bug fix from lab.

**Board line:** *Browser → Vite → Gin → JWT → repo → Postgres.*

**Steps:**
1. Draw the flow left-to-right on the board.  
2. Point: “Middleware sits **before** the handler — bad token never reaches SQL.”  
3. Explicitly say: “Never log passwords. Ever.”

---

## Slide 5 — JWT (HS256)

**On screen:** HS256 as in `internal/utils/jwt.go` — claims + `SignedString`.

**Explain simply:**
- A JWT is three parts: header · payload (claims) · signature.  
- We use **HS256** — same secret signs and verifies.  
- Claims we care about: `user_id`, `username`, `exp` (expiry).  
- Secret comes from env: `JWT_SECRET`. Never commit a real one.

**Before / after (say it):**

```text
Before (week 9 feel): fake string "token-123"
After:  signed JWT with exp, validated on every protected request
```

**Steps:**
1. Open `docs/week-15-day-01/starter/backend/internal/utils/jwt.go` on the projector.  
2. Point at `GenerateToken` and `ValidateToken` — two sides of the same coin.  
3. Show `.env.example`: `JWT_SECRET=dev-only-change-me`.  
4. Ask: “What happens if two classmates use different secrets?” → tokens from one server fail on the other (401).

---

## Slide 6 — Login public

**On screen:** Register / login stay public — `POST /api/register`, `POST /api/login`.

**Explain:**
- Register → **201** (user created; password hashed with bcrypt).  
- Login → compare hash with `bcrypt.CompareHashAndPassword`, then `GenerateToken` → `{ token, user }`.  
- Same vague error for bad username **or** bad password — don’t leak which failed.  
- These two routes stay **outside** the protected group.

**Steps:**
1. Open `cmd/server/main.go` — show public `POST /api/register` and `POST /api/login`.  
2. Contrast with the protected `/api` group that uses middleware.  
3. One sentence: “You must be able to get a token without already having a token.”

---

## Slide 7 — Bearer middleware

**On screen:** Bearer gate on student routes — `Authorization: Bearer <token>`.

**Explain simply:**
- Client sends: `Authorization: Bearer <jwt>`.  
- `AuthMiddleware` parses the header → `ValidateToken` → `c.Set("user_id", …)` / `username`.  
- Missing or invalid token → **401**, not 500.  
- Student routes live under the protected group: `protected.Use(middleware.AuthMiddleware())`.

**Live cue:** List without token → 401. (You’ll do the full curl on slide 13.)

**Steps:**
1. Open `docs/week-15-day-01/starter/backend/internal/middleware/auth_middleware.go`.  
2. Trace: header → split `Bearer` → validate → set context → `c.Next()`.  
3. Show the protected group in `main.go`.  
4. Say: “Handlers read `user_id` from context — they do not re-parse the JWT.”

---

## Slide 8 — CORS

**On screen:** Browser rules for `localhost:5173`.

**Explain:**
- Vite runs at `http://localhost:5173`. API at `http://localhost:8080`. Different origin → browser enforces CORS.  
- Gin must allow that origin **and** the `Authorization` header.  
- **Postman ignores CORS.** Browsers don’t. This is the #1 “API works for me / broken for me” fight today.

**Config shape (on screen / say):**

```go
AllowOrigins: []string{"http://localhost:5173"},
AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
```

**Steps:**
1. Point at CORS setup in `cmd/server/main.go`.  
2. Ask: “Why does Postman succeed when Chrome fails?” → Postman is not a browser.  
3. Tell them you’ll break CORS live later (slide 15) if time allows.

---

## Slide 9 — Frontend

**On screen:** Provided React app (Vite) — repo `frontend/`.

**Explain simply:**
- Do **not** rewrite the frontend. Use the repo app.  
- Set `VITE_API_URL=http://localhost:8080` (from `.env.example`).  
- `src/api/axios.js` interceptor reads `localStorage.token` and attaches `Authorization: Bearer …`.  
- Login / Register / Dashboard work; Students page may remain a stub.

**Steps for students (give them this recipe):**
1. From repo root:

```bash
cd frontend
cp .env.example .env   # VITE_API_URL=http://localhost:8080
npm install && npm run dev
```

2. Register → Login.  
3. DevTools → Application → `localStorage` → `token`.  
4. Network tab → authenticated call → Request Headers show Bearer.

**Say:** Wrong `VITE_API_URL` (or a trailing slash that doubles paths) looks like “React is broken” when the API is fine.

---

## Slide 10 — Debug map

**On screen:** 401 · 404 · 500 · CORS · wrong URL.

**Explain each with a fix — write this on the board and leave it:**

| Symptom | Likely cause | What to check |
| --- | --- | --- |
| **401** | Missing / expired / invalid token | `Authorization` header; same `JWT_SECRET`; token not truncated |
| **404** | Wrong path or id | URL path; route registered; student id exists |
| **500** | Server / DB bug | Backend logs (`slog`); Postgres up; migrations |
| **CORS** | Origin not allowed | Browser console only; Postman still green |
| **Wrong `VITE_API_URL`** | Frontend hits wrong host/port | `.env`; restart Vite after change; no trailing slash traps |

**Postman vs browser:**
- Postman green + browser red → CORS or `VITE_API_URL`, not JWT logic.  
- Both red with 401 → token / middleware / secret.  
- Both red with 500 → fix the server first.

**Steps:**
1. Put the five-row map on the board.  
2. Quiz: “React fails, curl with Bearer works — which two rows?” → CORS and/or `VITE_API_URL`.

---

## Slide 11 — SMS milestone

**On screen:** Feature-complete backend + login UI.

**Explain:**
1. Protected student CRUD matches the WIP shape (list/create/etc. behind Bearer).  
2. Frontend login works against **their** API (not a mock).  
3. Stretch: flesh out `Students.jsx` — optional, not the gate.

**Say:** A stub Students page is OK if login → dashboard (or any authenticated call) proves the token path.

---

## Slide 12 — Lab overview

**On screen:** E2E: register → login → GET students (Postman **and** React).

**Path:** `docs/week-15-day-01/starter/auth-lab/README.md`

**Explain:**
- Both paths are required for the gate — not “either/or.”  
- Postman proves the API. React proves CORS + interceptor + env.

**Steps for students:**
1. Open the auth-lab README.  
2. Run the curl/Postman block end-to-end.  
3. Then run the React block.  
4. Be ready to explain one failure from the debug map if something breaks.

---

## Slide 13 — Live demo: 401 then 200

**On screen:** Protect List live — curl without token, then with Bearer.

**You do this for real** — students watch statuses.

**Steps (follow exactly):**
1. Start the starter backend (or a volunteer’s) with `JWT_SECRET` set:

```bash
cd docs/week-15-day-01/starter/backend
# set .env (DB_* + JWT_SECRET), migrate if needed
go run ./cmd/server
```

2. Register + login; copy the token (or use auth-lab curls).  
3. Show 401:

```bash
curl -si localhost:8080/api/students | head -5
# expect HTTP/1.1 401
```

4. Show 200:

```bash
TOKEN='paste-here'
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/students
```

5. Say: “Same URL. Only the header changed. That is middleware.”

**Do this before React** so they see the API contract cleanly.

---

## Slide 14 — Live demo: React login

**On screen:** Token in localStorage → interceptor.

**Steps:**
1. Ensure backend is still running and CORS allows `:5173`.  
2. Start frontend:

```bash
cd frontend
echo 'VITE_API_URL=http://localhost:8080' > .env
npm install && npm run dev
```

3. Register → Login in the browser.  
4. DevTools → **Application** → Local Storage → show `token`.  
5. DevTools → **Network** → trigger an authenticated call (dashboard / students) → Request Headers → `Authorization: Bearer …`.  
6. One sentence: “Axios interceptor did that — you should not paste the token into every call by hand.”

Keep this under 5 minutes.

---

## Slide 15 — Live demo: CORS fail (optional)

**On screen:** Remove origin → browser red; Postman green.

**Say:** Optional but powerful — do it if energy is high.

**Steps:**
1. Temporarily break `AllowOrigins` (empty list or wrong origin) in `main.go`; restart API.  
2. Reload React → console shows a CORS error; Network may show failed/opaque.  
3. Hit the same List URL in Postman/curl with Bearer → still **200**.  
4. Fix `AllowOrigins` back to `http://localhost:5173`; restart; reload React → green.  
5. Say: “Never debug JWT when the console is screaming CORS.”

If short on time, skip this slide and point back at the debug map.

---

## Slide 16 — Pitfalls

**On screen:** Common week-15 bugs.

**Explain each with a fix:**

| Pitfall | Fix |
| --- | --- |
| `Bearer` misspelled / missing space | Exact: `Authorization: Bearer <token>` (one space) |
| Empty or changing `JWT_SECRET` between runs | Set once in `.env`; restart; don’t regenerate randomly mid-demo |
| Student routes left public | Confirm `api.Use(AuthMiddleware())` wraps student routes |
| `VITE_API_URL` trailing slash doubling paths | Prefer `http://localhost:8080` with no trailing `/` |
| Logging passwords in slog | Log username / user id only — never the password field |

**Ask:** “What’s your first check when React fails but Postman works?” → CORS / `VITE_API_URL`.

---

## Slide 17 — Lab gate

**On screen:** Done when all of this is true.

**Gate checklist (also on lab sheet / auth-lab README):**
- [ ] Register + login return a real JWT  
- [ ] Student routes require Bearer (401 without)  
- [ ] CORS allows Vite origin  
- [ ] React login → authenticated API call works  
- [ ] Can explain 401 vs CORS vs wrong `VITE_API_URL`

**Steps:**
1. Put the gate on the board.  
2. Remaining class time = silent build + room walk.  
3. Instructor walk priority: routes left public, empty `JWT_SECRET`, wrong `VITE_API_URL`.

---

## Slide 18 — Homework

**On screen:** Runbook + one real bug fix.

**Explain:**
1. README: how to run Postgres, backend, and frontend.  
2. Document env **names**: `DB_*`, `JWT_SECRET`, `VITE_API_URL` — no real secret values in git.  
3. Fix at least one bug found in lab; note it in the PR description.

**Say:** This runbook becomes part of next week’s portfolio story. Write it so a classmate can start cold.

**Steps for students:**
1. Copy commands that actually worked on their machine.  
2. Include example curls from `starter/auth-lab/README.md`.  
3. One bullet: “Bug I fixed: …”

---

## Slide 19 — Next: Week 16

**On screen:** Week 16 — review, Go design, demo.

**Explain:**
- Code review, refactor, short design pass.  
- Final demo 8–10 minutes.  
- Bring a working **login → list** path — that is the entry ticket.

**Say:** If auth is broken next week, demos wait. Finish the gate today.

---

## Slide 20 — Words to keep

**On screen:** JWT · Bearer · CORS · 401.

**Oral quiz (keep it light):**
- **JWT** — “Signed claims; where does the client store the token in our app?” → `localStorage`  
- **Bearer** — “Which header?” → `Authorization: Bearer …`  
- **CORS** — “Who enforces it?” → the browser (not Postman)  
- **401** — “Unauthenticated — do you fix SQL or the token?” → the token / middleware

---

## Slide 21 — Layout reminder

**On screen:** Where lab code lives.

```text
docs/week-15-day-01/starter/backend/
  internal/utils/jwt.go
  internal/middleware/auth_middleware.go
  cmd/server/main.go          # CORS + protected group
  .env.example                # JWT_SECRET + DB_*

docs/week-15-day-01/starter/auth-lab/README.md

frontend/                     # repo React app (Vite)
  .env / .env.example         # VITE_API_URL
  src/api/axios.js            # Bearer interceptor
  src/pages/Login.jsx
```

**Say:** Their SMS work lives in their fork. Starter backend + auth-lab are teaching aids — copy patterns into their project.

**Steps:** Open the folder tree once on the projector so nobody asks “where is jwt.go?” later.

---

## Slide 22 — Honest limits

**On screen:** What this week is not.

**Say clearly:**
- Not refresh tokens / OAuth providers.  
- Not a perfect Students UI (stub OK).  
- Not Docker Compose (week 16 stretch).  
- Not security theater — but **never** log passwords.

Keep the spiral honest: one working Bearer path beats five half-finished auth features.

---

## Slide 23 — Safety

**On screen:** Still true.

**Three rules:**
1. Example secrets only in git; real `JWT_SECRET` stays local (`.env`, gitignored).  
2. bcrypt hashes; never log raw passwords.  
3. `gofmt`; no binaries in git.

**Ask:** “If I open your PR, will I find a real JWT secret?” If yes → fix before merge.

---

## Slide 24 — Review bar (instructor sign-off)

**On screen:** Instructor merges when…

1. Student routes protected; register/login public.  
2. Login returns JWT; List works with Bearer.  
3. CORS allows Vite; React login path works.  
4. README runbook present.

**Say:** This is the week-15 bar — oral explanation of 401 vs CORS vs wrong URL counts.

---

## Slide 25 — Status codes quick map

**On screen:** Quick map for the lab.

```text
401  no/invalid Bearer
403  authenticated but not allowed (rare today)
404  missing resource
500  server/DB failure — read logs
CORS browser-only failure (Postman OK)
```

**Explain simply:**
- Teach **401** hard today.  
- **403** is “I know who you are, but no” — we barely use it this week.  
- **CORS** is not an HTTP status from your handler — it’s the browser blocking the response.

**Steps:** Point back at the board debug map from slide 10 — same ideas, status-code view.

---

## Slide 26 — Questions

**On screen:** Questions.

**Close with steps for the rest of class:**
1. Protect List first (401 without Bearer).  
2. Postman/curl E2E: register → login → Bearer list.  
3. React login: confirm `localStorage` + Network Bearer header.  
4. Write the runbook outline before leaving.

**Do:** Point everyone at `docs/week-15-day-01/starter/auth-lab/README.md` and start the room walk.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class — starter backend
cd docs/week-15-day-01/starter/backend
gofmt -l .
go test ./...
# copy .env.example → .env; set DB_* + JWT_SECRET=dev-only-change-me
# migrate if needed
go run ./cmd/server

# Register
curl -s -X POST localhost:8080/api/register \
  -H 'Content-Type: application/json' \
  -d '{"first_name":"Ada","last_name":"Lovelace","username":"ada","email":"ada@example.com","password":"secret123"}'

# Login — copy token
curl -s -X POST localhost:8080/api/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"ada","password":"secret123"}'

# Without token → 401
curl -si localhost:8080/api/students | head -5

# With Bearer → 200
TOKEN='paste-here'
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/students

# Frontend (repo root)
cd frontend
echo 'VITE_API_URL=http://localhost:8080' > .env
npm install && npm run dev
# Register → Login → DevTools localStorage.token + Network Bearer header
```

**Full checklist:** `docs/week-15-day-01/starter/auth-lab/README.md`

**Files to open (max three):**
1. `internal/utils/jwt.go` (Generate / Validate)  
2. `internal/middleware/auth_middleware.go` (Bearer → context)  
3. `frontend/src/api/axios.js` (interceptor)

---

## Appendix B — Student day checklist (print / share)

1. [ ] Postgres up; backend starts with `JWT_SECRET` set  
2. [ ] `POST /api/register` works  
3. [ ] `POST /api/login` returns a JWT  
4. [ ] `GET /api/students` without token → **401**  
5. [ ] Same request with `Authorization: Bearer …` → **200**  
6. [ ] CORS allows `http://localhost:5173`  
7. [ ] `frontend/.env` has `VITE_API_URL=http://localhost:8080`  
8. [ ] React login works; `localStorage.token` present  
9. [ ] Network tab shows Bearer on an API call  
10. [ ] I can explain 401 vs CORS vs wrong `VITE_API_URL`  
11. [ ] README runbook draft started (Postgres / backend / frontend / env names)  
12. [ ] One lab bug noted for the PR  

---

## Appendix C — Q&A

**Q: Why is Postman fine but React broken?**  
A: CORS and/or wrong `VITE_API_URL`. Postman is not a browser — it does not enforce CORS.

**Q: Where is the token stored?**  
A: `localStorage` in this app (teaching simplicity). Mention XSS risk briefly; don’t derail into cookie/httpOnly auth.

**Q: Must we finish `Students.jsx`?**  
A: No. Stub is fine if login → authenticated API call is proven.

**Q: Do register/login need a Bearer token?**  
A: No. They stay public so you can obtain a token.

**Q: What status should a missing token return?**  
A: **401**, not 500.

**Q: Our tokens work on one laptop and fail on another.**  
A: Different `JWT_SECRET` values. Align `.env` and restart both servers.

**Q: Trailing slash on `VITE_API_URL`?**  
A: Prefer no trailing slash (`http://localhost:8080`). A slash plus paths like `/api/...` can produce `//api/...` depending on how URLs are joined.

**Q: Can we use Copilot?**  
A: Yes — if you can explain every auth line you show (middleware, JWT, interceptor).

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Application flow board (slide 4) | Deep JWT crypto talk |
| Bearer middleware + 401→200 live curl (13) | Optional CORS-break demo (15) |
| Debug map on board (10) | Long oral quiz |
| Lab gate + Postman E2E | Stretch `Students.jsx` |
| React login smoke (14) if possible | Homework deep-dive (assign via handout) |

Never skip: **401 then Bearer 200** + **debug map (Postman vs browser)** + **lab gate on the board**.

---

*Teaching aid for Week 15 Day 1 presentation — use beside the slides, not instead of them.*
