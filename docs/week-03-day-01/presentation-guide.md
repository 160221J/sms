# Week 3, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-03-day-01.html` (29 slides)  
**Theme:** Control flow, slices, maps, first functions, table-driven tests.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** print/PDF.

**Suggested timing (3–3.5 h)**

| Block | Clock | Slides | Focus |
| --- | --- | --- | --- |
| Open | 0:00–0:15 | 1–2 | Homework check (`FullName` + exercises) |
| Frame | 0:15–0:25 | 3–4 | Outcomes + SE framing |
| Control flow | 0:25–0:55 | 5–8 | `if`, short statement, `switch` |
| Loops | 0:55–1:20 | 9–12 | `for`, `range`, break/continue + live `control.go` |
| Slices | 1:20–2:00 | 13–17 | Arrays/slices, `append`, backing gotcha (live) |
| Maps | 2:00–2:25 | 18–21 | Maps, comma-ok, freq (live) |
| Functions + tests | 2:25–2:40 | 22–24 | Survival kit + paper test tables |
| Labs | 2:40–end | 25–29 | Lab 1, Lab 2, gate, next week, Q&A |

**One sentence for the day:** Write the test table first, then `if` / `for` / slices / maps — and always remember that two slices can share one backing array.

**Class flow (big steps for the day)**

1. Prove Week 2 still works (`go test` on `FullName`, including trim).  
2. Walk `if`, short statement, `switch`, then every shape of `for` / `range`.  
3. Type the short control-flow demo with the class.  
4. Teach slices: `len` / `cap` / `make` / `append`, then **live** the backing-array gotcha.  
5. Teach maps + comma-ok; type the frequency counter.  
6. Give just enough functions to write helpers and `(value, error)`.  
7. Force a paper test table, then Lab 1 (`Contains`, `Unique`) and Lab 2 (`Freq`).  
8. Gate: worksheet + paper table + green `go test` + GitHub URL. No SMS code today.

---

## Slide 1 — Title

**On screen:** Week 3, Day 1 — Control flow, slices, maps, and just enough functions.

**Say (simple):**  
Welcome. Last week you proved types and zero values. Today you get the tools you will later use to filter students: decisions, loops, lists, and dictionaries. There is **no SMS code** today. The product starts in week 4. This is a dense day — **two labs**, not one.

**Steps for you:**
1. Open the deck fullscreen. Press **N** so you can glance at speaker notes.  
2. Write on the board: **Test table → code → go test**. Leave it up all day.  
3. Also write the packing list from the instructor checklist: braces, `for`, slice header, `s = append(s, x)`, `make` map, comma-ok.  
4. Confirm your own `~/epic-go/week03` demos already run before class.

**Do:** First 10–15 minutes are homework check, not a lecture. Have the Week 2 leftover list (who still had red `FullName` tests) beside you.

---

## Slide 2 — Since last week

**On screen:** Types were the foundation. Prove it.

**Explain simply:**
- Week 2 homework: `go test` on `FullName` is green, **including trim cases**. If that is red, fix it first.  
- Cold-call two facts: zero value of `string` is `""`. `len("café")` is **5** because `len` counts bytes.  
- `gofmt` is still required. Unformatted PRs are returned.  
- Today is dense. We do **two labs**: control + slices first, then maps.

**Ask:** “Show me `go test` passing on `FullName`.”  
If someone is red, do not start slices on a broken Week 2 module.

**Steps:**
1. Spot-check **three** repos on the projector (30–60 seconds each).  
2. If about half the room failed `go test`, spend **up to 10 minutes** fixing `go.mod` or `TrimSpace` — then move.  
3. Tell the room: broken Week 2 tests are today’s first fire.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 3 works, you can…

**Contract with the class (read aloud):**
1. Write `if`, `switch`, and every shape of `for` / `range`.  
2. Tell an array from a slice; use `make`, `append`, `len`, `cap`.  
3. Explain the **backing-array gotcha** after `append`.  
4. Read and write maps with the comma-ok check.  
5. Write a function that returns `(value, error)` as a pattern you copy.  
6. Ship `Contains`, `Unique`, and a frequency counter with green `go test`.

**Say:** Prefer finishing both labs over rushing maps in 20 minutes. Functions today are a **survival kit** for week 5. Deep function theory is week 6.

**Steps:**
1. Read the six outcomes slowly.  
2. Point at outcome 3 and say: “This is the idea you take home. Same weight as zero values last week.”  
3. Tell them the lab gate is on the last lab slide — they do not leave without it.

---

## Slide 4 — Software engineering frame

**On screen:** Control flow is how requirements become behaviour.

**Explain:**
- A requirement says “reject empty email” or “filter by course.” That is an `if`, a loop, and a collection. It is not a framework.  
- SMS later: list students, keep those whose course matches, count by course.  
- Today’s katas become those utilities. Write tests on paper **first**.  
- Still no HTTP. Still no database. This is language that ships product.

**Board line:** *A table of cases, then code.*

**Steps:**
1. Draw `Contains` on the board with **three rows** before they open the editor:

```text
list           want    result
["SE","CS"]    "SE"    true
["SE","CS"]    "IT"    false
[]             "SE"    false
```

2. Say: “This is design. It is not bureaucracy.”  
3. Tell them they will fill a fuller table on the worksheet in the lab.

---

## Slide 5 — `if`

**On screen:** Conditions are boolean — nothing else.

**Explain simply:**
- Go writes `if score >= 50 {` — **no parentheses** around the condition.  
- **Braces are required**, even for one line.  
- There is no `if score`. An `int` is not a `bool`. You must compare.

**Board (leave up):** `if cond { }` — braces required; `cond` is `bool`.

**Ask:** “Coming from C or JavaScript: what will you try to write?” → `if (x)` or `if score {`.

**Steps:**
1. Type the pass / resit / fail example from the slide.  
2. Delete the `{` on purpose and show the compile error.  
3. Write `if score {` with `score := 72` and show `non-boolean condition`.  
4. Leave “braces required” on the board.

---

## Slide 6 — Short statement

**On screen:** Declare, then decide. The name lives only inside the `if`.

**Explain:**
- `if n := len(name); n == 0 {` runs the short statement first.  
- `n` is **not** visible after the `if` / `else` block.  
- You will see this endlessly from week 5: `if err := …; err != nil`. Learn the **shape** now. You do not need error theory today.

**Steps:**
1. Type the `len(name)` example live.  
2. After the `if`, try `fmt.Println(n)` — compile error. Say: “That is on purpose. The name stays local.”  
3. Write on the board: `if err := …; err != nil` and say “plant this; week 5 uses it.”  
4. Do **not** open a talk on `error`. One shape is enough.

---

## Slide 7 — `switch`

**On screen:** Many equal cases, one place.

**Explain simply:**
- `switch day` compares one value to several cases.  
- Cases can list several values with commas: `case "Sat", "Sun":`.  
- Go does **not** fall through. Each case ends. `fallthrough` exists; you almost never want it.  
- If there is no matching case and no `default`, **nothing happens**. That is fine.

**Ask:** “In C or Java, what happens if you forget `break`?” → it falls through. Go does not.

**Steps:**
1. Type the day example: weekend / weekday / unknown.  
2. Run with `"Sat"`, then `"Mon"`, then `"Funday"`.  
3. Delete `default` and run `"Funday"` again — silent. Say: “No match is allowed.”  
4. Mention `fallthrough` once, then move on. Do not demo it unless asked.

---

## Slide 8 — Tagless `switch`

**On screen:** A clean `if` / `else if` chain.

**Explain:**
- `switch {` with **no expression**. Each `case` is a boolean condition.  
- First true case wins. Then the switch ends (still no fallthrough).  
- Prefer this over a tall `else if` tower when each branch is a clear rule.  
- Homework `Grade(score)` uses this shape.

**Steps:**
1. Type the A / B / C / F example with `score := 72` → prints `C`.  
2. Change score to `80`, then `40`, so they see the order of cases matters.  
3. Say: “Homework uses this for grades. Validation rules later will look like this.”  
4. One live example is enough. Do not linger.

---

## Slide 9 — `for`

**On screen:** Go has one loop keyword.

**Explain simply:**
- C-style: `for i := 0; i < 5; i++`.  
- While-style: `for n > 0 { … n-- }`.  
- Forever: `for { … break }`.  
- The words `while` and `do` **do not exist**. `for` covers every shape.

**Board (leave up):** `for { }` — only loop keyword.

**Steps:**
1. Write all three shapes on the board.  
2. Run the C-style loop so they see 0 through 4.  
3. Run the while-style countdown.  
4. Tease forever + `break`: “This is how a server stays up. We will not digress today.”  
5. If someone writes `while`, smile and rewrite it as `for`.

---

## Slide 10 — `range`

**On screen:** Walk a collection without inventing an index.

**Explain:**
- `for i, c := range courses` gives index and value.  
- `for _, c := range courses` ignores the index. `_` means “I know there is a value; I am not using it.”  
- `for i := range courses` gives indices only.  
- An unused `i` is a **compile error**. `_` is required if you skip a value.  
- On a `string`, `range` yields **runes** (week 2 already showed this with සිංහල).

**Board (leave up):** `range` — `i, v := range xs`.

**Steps:**
1. Type the three `range` shapes on `[]string{"SE", "CS", "IT"}`.  
2. Leave `i` unused on purpose — show `i declared and not used`. Fix with `_`.  
3. Connect: “You already ranged a Sinhala string. Same keyword, runes not bytes.”  
4. Keep this short. The live `control.go` demo will range `"Go"`.

---

## Slide 11 — `break` / `continue`

**On screen:** Leave early, or skip this turn.

**Explain simply:**
- `continue` → skip the rest of this turn; go to the next iteration.  
- `break` → leave the **innermost** loop.  
- Labels exist for nested loops. Students do **not** need them today.

**Steps:**
1. Type the even-skip / `i > 7` break example.  
2. Predict with the room, then run. Expected prints: `1`, `3`, `5`, `7`.  
3. Say: “`continue` skips evens. `break` stops when `i` is past 7.”  
4. Do **not** teach labeled `break` unless someone nests loops badly in the lab.

---

## Slide 12 — Live demo: control flow

**On screen:** Type this with me. `switch` on a grade, then `range` over `"Go"`.

**Say:** Students type along. File: `~/epic-go/week03/control.go`. Then we move to slices. Do not linger.

**Steps:**
1. Create the folder if needed:

```bash
mkdir -p ~/epic-go/week03
cd ~/epic-go/week03
```

2. Type (or open) `control.go`:

```go
package main

import "fmt"

func main() {
	grade := "B"
	switch grade {
	case "A", "B":
		fmt.Println("good")
	default:
		fmt.Println("work")
	}
	for i, r := range "Go" {
		fmt.Printf("%d %c\n", i, r)
	}
}
```

3. Run:

```bash
gofmt -w control.go
go run control.go
```

4. Expected: `good`, then `0 G` and `1 o`.  
5. Change `grade` to `"C"` so they see the `default` branch.  
6. Reference after they type it: `docs/week-03-day-01/starter/control.go`. Do **not** paste the starter first.

---

## Slide 13 — Arrays vs slices

**On screen:** Fixed size vs the list you will actually use.

**Explain:**
- An **array** has a fixed length in its type: `[3]int`. `[3]int` and `[4]int` are **different types**.  
- A **slice** is a view: pointer + length + capacity. The type is `[]int` — no number in the brackets.  
- Almost all Go code uses slices. Arrays show up in hashes and rare APIs.  
- Slice literal: `courses := []string{"SE"}`. Grow-later: `make([]string, 0, 8)`.

**Board (leave up):** `slice header: ptr  len  cap`.

**Steps:**
1. Draw three boxes on the board and label them **ptr**, **len**, **cap**.  
2. Write `var seats [3]int` and `courses := []string{"SE"}` side by side.  
3. Ask: “Which one can grow?” → the slice.  
4. Say: “From now on, when we say list, we mean slice.”

---

## Slide 14 — `len` / `cap` / `make`

**On screen:** How big is it, and how big can it grow without reallocating?

**Explain simply:**
- `make([]int, 2, 5)` → **len 2**, **cap 5**. The two slots are zero (`[0 0]`).  
- `len` — how many elements you can index.  
- `cap` — size of the backing array from the **start of this slice**.  
- `append` of `9` → len 3, cap still 5, value `[0 0 9]`. Room was left, so no new array.  
- Prefer `make` when you know you will append a lot.

**Steps:**
1. Type the `make` + `append` example from the slide. Run it.  
2. Point at `cap` staying 5: “We used reserved room. Next slides show why that matters.”  
3. Ask: “Can I do `s[4]` right now?” → no. Indexing uses `len`, not `cap`.  
4. This slide is setup for the gotcha. Do not skip it.

---

## Slide 15 — `append`

**On screen:** Always take the result.

**Explain:**
- `append` returns a **new slice header**. You must write `names = append(names, "Grace")`.  
- `append` may reuse the backing array **or** allocate a bigger one. Either way, keep the returned header.  
- `append(names, "x")` without assign throws the new header away. Length looks unchanged.  
- Appending to a `nil` slice is fine. Zero value of `[]string` is `nil`, and `append` works.

**Board (leave up):** `s = append(s, x)` — always assign.

**Ask:** “What is wrong with `append(names, "x")` on its own line?” → you discarded the new header.

**Steps:**
1. Type the Ada / Grace / Edsger / Ken example.  
2. Comment a line that does `append` without assign. Show that the slice did not grow.  
3. Show nil append:

```go
var xs []int
xs = append(xs, 1)
fmt.Println(xs)
```

4. Say: “This is a homework and interview trap. Always assign.”

---

## Slide 16 — The gotcha

**On screen:** Two slices can share a backing array.

**Explain simply:**
- `a := []int{10, 20, 30, 40}` then `b := a[:2]` — `b` has length 2, **same array** underneath, and `cap(b)` is still 4.  
- `b = append(b, 99)` has room, so it writes into the shared array. `a` often becomes `[10 20 99 40]`. Surprise.  
- If you need independence: copy. `c := append([]int(nil), a...)` or `copy` into a new slice.  
- This is the week-3 idea they must take home.

**Say:** Students will not believe this until they see `a` change. **Live it.** Draw the array boxes.

**Steps:**
1. Draw four cells: `10 | 20 | 30 | 40`. Draw `a` covering all four. Draw `b` covering the first two.  
2. Predict with the class: “After append 99, what is `a`?”  
3. Tell them we run it on the next slide. Do not skip.  
4. Write the copy recipe on the board: `append([]int(nil), a...)`.

---

## Slide 17 — Live demo: shared array

**On screen:** Watch the shared array. File: `~/epic-go/week03/slices.go`.

**Say:** Type this. Print `before` and `after`. Then we show a full-capacity case where `append` allocates and `a` stays the same. The worksheet covers both.

**Steps:**
1. Type `slices.go`:

```go
package main

import "fmt"

func main() {
	a := []int{10, 20, 30, 40}
	b := a[:2]
	fmt.Println("before", a, b, "cap(b)=", cap(b))
	b = append(b, 99)
	fmt.Println("after ", a, b)
}
```

2. Run `gofmt -w slices.go && go run slices.go`.  
3. Typical output: `cap(b)= 4`, then `a` is `[10 20 99 40]`. Point at the drawing.  
4. Then show the full-capacity case (type it under the first block or in a second `main` experiment):

```go
a := []int{10, 20}
b := a[:2]          // cap(b) is 2 — full
b = append(b, 99)   // must allocate
fmt.Println(a, b)   // a unchanged: [10 20]
```

5. Ask one student: “Why did `a` change the first time?” Expected: “`b` still had capacity, so append reused the same array.”  
6. Worksheet section B is this program. Point them at it.  
7. Reference after typing: `docs/week-03-day-01/starter/slices.go`.

---

## Slide 18 — Maps

**On screen:** Lookup by key — the dictionary type.

**Explain:**
- Type is `map[Key]Value`. Example: `map[string]int`.  
- Keys must be comparable (`string`, `int`, …). Slices are **not** valid keys.  
- Literal: `map[string]int{"Ada": 36, "Grace": 85}`.  
- `ages["Ken"] = 70` inserts. `delete(ages, "Grace")` removes.  
- Zero value of a map is `nil`. **Reading** a nil map returns the zero value. **Writing** panics. `make` first, or use a literal.

**Board (leave up):** `m = make(map[K]V)`.

**Steps:**
1. Type the ages map, insert Ken, print Ada, delete Grace.  
2. Demo the nil write **once**:

```go
var m map[string]int
m["x"] = 1 // panic: assignment to entry in nil map
```

3. Fix it live: `m = make(map[string]int)`.  
4. Tease SMS: later a map might be `map[int]Student` or course → count.  
5. Worksheet C asks what a nil write does. Point at it.

---

## Slide 19 — Comma-ok

**On screen:** Missing key is not an error — check yourself.

**Explain simply:**
- `v, ok := ages["Ada"]` — `ok` is true if the key is present.  
- If you only write `v := ages["x"]`, a missing key gives the **zero value** (`0` for `int`). You cannot tell “missing” from “present with zero.”  
- `fmt.Println(ages["Missing"])` prints `0`. It does not crash.  
- Comma-ok is the idiom. Memorise it. You will use it in SMS and in every Go job.

**Board (leave up):** `v, ok := m[k]`.

**Say:** This is the map version of zero-value literacy. Drill it. **Never skip comma-ok.**

**Ask:** “The map stores scores. A student scored 0. How do you know the key exists?” → comma-ok.

**Steps:**
1. Type comma-ok for `"Ada"` (found) and `"Missing"` (not found).  
2. Print `ages["Missing"]` so they see `0`.  
3. Put a real `0` in the map for `"Sam"`. Show that a single-value read cannot tell Sam-scored-0 from Missing.  
4. Tell them homework `notes.md` question 3 is this exact idea.  
5. Worksheet C has the nil-write / missing-key cells. They fill those in lab.

---

## Slide 20 — Range over a map

**On screen:** Order is not promised.

**Explain:**
- `for name, age := range ages` walks keys and values.  
- `for name := range ages` walks keys only.  
- Iteration order is **randomised**. Never write a test that requires a fixed map print order.  
- Need sorted keys? Collect keys into a slice, `sort.Strings`, then look up.

**Steps:**
1. Range the ages map and print. Run **twice**. Order may differ.  
2. Say: “If your homework test does `fmt.Sprint(map)` and compares strings, it will flake.”  
3. Preview the test habit: assert each key with comma-ok (`if n, ok := got["a"]; !ok || n != 2`).  
4. Sorting keys is extra. Mention it; do not build a full sort demo unless time remains after labs.

---

## Slide 21 — Live demo: frequency counter

**On screen:** Frequency counter — lab 2 preview. File: `~/epic-go/week03/freq.go`.

**Explain:**
- `count := make(map[string]int)` then `for _, w := range words { count[w]++ }`.  
- Missing key **reads as 0**, so `++` works. Call this out. It is beautiful and surprising.  
- Then comma-ok: `n, ok := count["SE"]`.

**Steps:**
1. Type `freq.go` (students type along):

```go
package main

import "fmt"

func main() {
	words := []string{"SE", "CS", "SE", "IT", "SE"}
	count := make(map[string]int)
	for _, w := range words {
		count[w]++
	}
	fmt.Println(count)
	n, ok := count["SE"]
	fmt.Println(n, ok)
}
```

2. `gofmt -w freq.go && go run freq.go`.  
3. Point at the print: SE is 3, CS is 1, IT is 1. Order of the map print may vary.  
4. Point at `count[w]++`: “First time we see SE, the map gives 0, then ++ makes 1.”  
5. Show `n, ok` prints `3 true`.  
6. Say: “Lab 2 is this function plus tests.”  
7. Reference after typing: `docs/week-03-day-01/starter/freq.go`.

---

## Slide 22 — Functions survival kit

**On screen:** Enough to survive week 5 — not the full theory.

**Explain simply:**
- A function has a name, parameters, and results.  
- Multiple returns are normal: `(string, error)`.  
- `Contains` is a loop + `if` + early `return true`.  
- `FullName` returns `("", fmt.Errorf("first required"))` on empty first name, else the joined name and `nil`.  
- `return x, err` is a **pattern you copy**. Deep error theory is week 9. Methods, named results, and `defer` wait.

**Steps:**
1. Type `Contains` on the projector (or paste after they watch you write the loop).  
2. Type the short `FullName` shape with `(string, error)`. Connect to last week’s `FullName` tests.  
3. Say: “Week 6 deepens functions. Today you can write helpers and read handler-shaped returns.”  
4. Do **not** teach named results, `defer`, or methods.  
5. If `fmt.Errorf` needs an import, add `"fmt"` and move on.

---

## Slide 23 — Variadic and closures (light)

**On screen:** Know they exist. `Sum(nums ...int)` and a function value.

**Explain:**
- `...` means “any number of args.” Inside the function, `nums` is a slice. `Sum(1, 2, 3)` works.  
- A function can be assigned to a name: `double := func(n int) int { return n * 2 }`.  
- Closures close over outer variables — **light only**. Homework mentions variadic lightly.

**Pace valve:** If slices or maps ran long, **show the slide and skip live typing**.

**Steps:**
1. If time: type `Sum` and `double`. Run both.  
2. If short on time: read the two bullets and move to test tables.  
3. Do **not** build a closure that captures a loop variable. That is a later trap.  
4. Never cut the gotcha or comma-ok to make room for this slide.

---

## Slide 24 — Write the test table first

**On screen:** For `Contains`, fill this on paper first. That is design.

**Explain:**

| Input list | want | result |
| --- | --- | --- |
| `["SE","CS"]` | `"SE"` | true |
| `["SE","CS"]` | `"IT"` | false |
| `[]` | `"SE"` | false |
| `["SE","SE"]` | `"SE"` | true |

- Then implement. Then `go test`. Red → green is still the ritual.  
- Same habit later for every SMS handler edge case.

**Steps:**
1. Hand out the worksheet (`docs/week-03-day-01/worksheet.md`). Section D is this table.  
2. Make them fill the four rows **on paper** before they open the editor. Walk the room.  
3. Say: “If you code first, you will only test the happy path.”  
4. Optional: collect one photo of a filled table as evidence.  
5. Then open Lab 1.

---

## Slide 25 — Lab 1: `Contains` and `Unique`

**On screen:** Package `slicekit` with green tests.

**Explain:**
- `Contains(list []string, want string) bool`  
- `Unique(list []string) []string` — first occurrence wins, **order preserved**.  
- Paper test table first. Then code.  
- Folder:

```bash
mkdir -p ~/epic-go/week03/slicekit
cd ~/epic-go/week03/slicekit
go mod init epiclearn/week03
# slicekit.go + slicekit_test.go
go test
```

**Hint you give only after ~10 minutes of struggle:** `Unique` needs a `map[string]bool` seen set, then `append` to a result slice. Do not give the full answer on first request.

**Steps for students (read aloud):**
1. Fill worksheet D (`Contains` table).  
2. Create the `slicekit` module (commands above). Skip `go mod init` if `go.mod` already exists.  
3. Write `Contains` and a table-driven test. Fail it first if they want the ritual.  
4. Write `Unique`. Keep first-seen order. Empty/nil → length 0.  
5. `go test` until green.  
6. Call you when both tests pass — then start Lab 2.

**Instructor walk:** Typical bugs — forgot `package slicekit` on both files, compared wrong values, `Unique` that sorts or drops the first occurrence. Reference **after they try**: `docs/week-03-day-01/starter/slicekit/`.

---

## Slide 26 — Lab 2: frequency counter with tests

**On screen:** `Freq(words []string) map[string]int`.

**Explain:**
- Count how often each word appears. Same idea as the live `freq.go` demo.  
- Empty input → empty map (no nil-write panic). Use `make`.  
- In the test, assert counts with **comma-ok**. Do not compare map print order.  
- Both labs must be green before they leave.  
- If time is short, `Freq` can stay in the same `slicekit` package. Prefer a separate `TestFreq`.

**Steps for students:**
1. Add `Freq` to `slicekit` (or a neighbour package if you prefer — same module is fine).  
2. Write `TestFreq` that checks `"a"` and `"b"` with comma-ok, and `len(Freq(nil)) == 0`.  
3. `go test`. Fix until green.  
4. Homework will harden `Unique` and `Freq` and add more functions. Today’s gate is the three green tests.

**Instructor walk:** If a test does `fmt.Sprint(got) != "map[a:2 b:1]"`, stop them and rewrite with comma-ok.

---

## Slide 27 — Lab gate

**On screen:** Done when all of this is true.

**Explain simply:**  
Nobody leaves on “almost.” The worksheet, the paper `Contains` table, three green tests, a one-sentence gotcha explanation, and a GitHub URL are the pass line for today.

**Gate checklist (also on the lab sheet):**
- [ ] Worksheet: control-flow + slice gotcha + comma-ok cells filled  
- [ ] Paper test table for `Contains` completed **before** coding  
- [ ] `go test` green for `Contains`, `Unique`, and `Freq`  
- [ ] You can explain why `append` on a subslice changed the original  
- [ ] Commit and push. Show me the GitHub URL  

**Steps:**
1. Put the gate on the board. Hand out `lab-sheet.html` / PDF.  
2. Pair a finished student with a stuck one.  
3. Before you tick anyone off, ask: “Why did `a` change?” One sentence is enough.  
4. Collect the GitHub URL on the instructor checklist sheet.  
5. Typical remaining bugs: forgot to assign `append`, nil map write, map order in tests, `Unique` without order.

---

## Slide 28 — Next session

**On screen:** Week 4 — modules, packages, SMS kickoff.

**Explain:**
- `go mod init` with meaning. `internal/` as a boundary.  
- Project layout matching this repo’s backend.  
- First SMS milestone: empty module + folders + README.  
- Bring green week-3 tests. Product work starts.

**Say:** Do not start modules theory today. Tease only.

**Steps:**
1. One minute: “Next week the Student Management System clock starts. Today stays language.”  
2. Extra time after the gate: more `Unique` edge cases, or sort map keys.  
3. Homework is on the student handout (there is no homework slide): `notes.md` Q1–Q3 plus eight functions in `homework/`. Point them at `docs/week-03-day-01/homework.md`.  
4. Remind: GitHub repo, no zip files. `gofmt` clean. No binaries.

---

## Slide 29 — Questions

**On screen:** Questions.

**Say:** Take questions. Stay standing. Then start or continue Lab 1 immediately if anyone has not begun.

**Steps:**
1. Answer questions that unblock the labs. Park deep theory (“how does the map hash work?”) for later.  
2. Keep walking the room. Collect URLs and tick the lab sheet.  
3. Before anyone leaves, confirm worksheet + paper table + green `go test` + gotcha sentence.  
4. After class: message the homework due date; spot-check three repos.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Night before / before class
mkdir -p ~/epic-go/week03/slicekit
cd ~/epic-go/week03
# have control.go, slices.go, freq.go ready
# slicekit with green go test (your own copy)

# 1. Control
gofmt -w control.go
go run control.go

# 2. Slice gotcha
gofmt -w slices.go
go run slices.go
# then show full-cap append so a is unchanged

# 3. Frequency
gofmt -w freq.go
go run freq.go

# 4. Lab package (students)
cd ~/epic-go/week03/slicekit
go mod init epiclearn/week03   # once
go test
```

**Files to open (in order):**
1. `~/epic-go/week03/control.go`  
2. `~/epic-go/week03/slices.go`  
3. `~/epic-go/week03/freq.go`  
4. Student `slicekit/slicekit.go` + `slicekit_test.go`

**Board, all day:**

```text
if cond { }          braces required; cond is bool
for { }              only loop keyword
range                i, v := range xs

slice header:        ptr  len  cap
append:              s = append(s, x)
gotcha:              subslice may share backing array

map:                 m = make(map[K]V)
comma-ok:            v, ok := m[k]
```

**Fail `Contains` first** when you demo the test ritual, then make it green.

---

## Appendix B — Student day checklist (print / share)

1. [ ] Week 2 `FullName` tests still green  
2. [ ] Worksheet A–C filled (control, slice gotcha, comma-ok)  
3. [ ] Paper test table for `Contains` written before coding  
4. [ ] `Contains` tests green  
5. [ ] `Unique` tests green (first-seen order kept)  
6. [ ] `Freq` tests green (comma-ok; no map print-order assert)  
7. [ ] I can explain the backing-array gotcha in one sentence  
8. [ ] GitHub URL shown (week03 visible; no binaries)  

Homework after class: `notes.md` Q1–Q3 + eight functions in `homework/` (`Contains`, `Unique`, `Freq`, `Filter`, `Max`, `Reverse`, `Intersection`, `Grade`).

---

## Appendix C — Q&A

**Q: Do we start the SMS repo today?**  
A: No. Week 4 is the first SMS skeleton. Today is language + katas.

**Q: Why did `a` change when I only appended to `b`?**  
A: `b := a[:2]` still used `a`’s backing array, and `cap(b)` had room, so `append` wrote into that array.

**Q: How do I copy a slice so it is independent?**  
A: `c := append([]T(nil), a...)` or `copy` into a new slice with its own backing array.

**Q: Why did writing to my map panic?**  
A: The map was still `nil`. Do `m = make(map[string]int)` first (or use a literal).

**Q: My map test fails only sometimes.**  
A: You compared print order. Check each key with comma-ok.

**Q: `Unique` returns the right values but the test fails.**  
A: Order must be first-seen. Do not sort. Use a `seen` map and `append` in input order.

**Q: `go test` says it cannot find the main module.**  
A: In the `slicekit` folder, run `go mod init epiclearn/week03` once.

**Q: Can we use structs or HTTP in homework?**  
A: No. Week 3 tools only: control flow, slices, maps, functions, `go test`.

**Q: What if I am stuck more than 20 minutes on one function?**  
A: Move on, bring the failing test output next class, ask then.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Homework spot-check (slide 2) | Long type recap from week 2 |
| `if` braces + bool rule (slide 5) | Deep `fallthrough` demo |
| Live `control.go` (slide 12) | Variadic / closures live typing (slide 23) |
| Backing-array live demo (slides 16–17) | Sorting map keys |
| Comma-ok drill (slide 19) | Extra `switch` examples |
| Paper `Contains` table + Lab 1 | Stretch Unique edge cases |
| Lab 2 `Freq` with comma-ok tests | Second map-order demo |

Never skip: **backing-array demo** + **comma-ok** + **green `go test` on Contains / Unique / Freq**.

---

*Teaching aid for Week 3 Day 1 presentation — use beside the slides, not instead of them.*
