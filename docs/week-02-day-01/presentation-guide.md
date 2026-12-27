# Week 2, Day 1 — Presentation guide (all slides)

**Deck:** `docs/slides/week-02-day-01.html` (26 slides)  
**Theme:** Types, zero values, strings/runes, first `go test`. No SMS code. No slices. No `if` / `for`.

**How to present:** Fullscreen (**F**) · arrows · **N** notes · **P** presenter view.

**Suggested timing (3–3.5 h)**

| Block | Slides | Focus |
| --- | --- | --- |
| Open | 1–4 | Homework check, outcomes, types as design |
| Declare | 5–8 | `var`, `:=`, `=`, `const`, light `iota` |
| Types + zeros | 9–12 | Types, zero values, conversions, live `zeros.go` |
| Operators | 13–15 | Arithmetic, comparison, bitwise (pace valve) |
| Text | 16–19 | `fmt`, `strings`, bytes vs runes, live UTF-8 |
| CLI + test | 20–23 | `time`, names, flags, first `go test` |
| Close | 24–26 | Lab gate, week 3, Q&A |

**One sentence for the day:** Learn how Go holds values — zero values, explicit conversions, bytes vs runes — then run the first `go test` on `FullName`.

**Class flow (big steps for the day)**

1. Fix leftover installs. Check `go version` is 1.25.x. Spot-check Week 1 homework.  
2. Teach `var`, `:=`, and `=` as three different jobs.  
3. Draw the zero-value table and leave it on the board.  
4. Show that Go refuses mixed numeric types until you convert.  
5. Type `zeros.go` live. Students fill worksheet section A–B.  
6. Print `fmt` verbs. Use `strings.TrimSpace`.  
7. Measure `len` vs `utf8.RuneCountInString` on `café` and `සිංහල`.  
8. Flags CLI, then red → green `go test` on `FullName`. Collect GitHub URLs.

---

## Slide 1 — Title

**On screen:** Week 2, Day 1 — Variables, types, zero values, operators, and strings.

**Say (simple):**  
Welcome back. First we check that last week’s toolchain still works and that homework is in. Then we learn the data you will later put on a student record. Still no SMS code. Still no slices.

**Steps for you:**
1. Open the deck fullscreen.  
2. Write on the board (leave up all day):

```text
Declare:   var name type = value
           name := value          (inside func only)
           name = value           (already exists)

Zero:      int 0   string ""   bool false   pointer nil

Convert:   float64(year)

len        = bytes
runes      = utf8.RuneCountInString
```

3. Have `~/epic-go/week02` ready on your machine: `zeros.go`, `greet.go`, `names` with green `go test`.

**Do:** Printed worksheet + lab sheet, one each per student. Folder for the class:

```bash
mkdir -p ~/epic-go/week02/names
cd ~/epic-go/week02
```

---

## Slide 2 — We start only if the toolchain works

**On screen:** `go version` is 1.25.x. Homework was `why-go.md` + version proof.

**Explain simply:**
- If `go version` is not 1.25.x, we fix that before anyone types new code.  
- Homework is in the same GitHub repo as `hello.go`.  
- Unformatted Go is still returned. `gofmt` is still on.

**Ask two people:**
1. “What is the difference between programming and software engineering?”  
2. “Why Go for SMS?”

**Steps:**
1. Spot-check three repos on the projector if time.  
2. Cold-call two students. Then move.  
3. Spend install time only if someone is actually broken. Use the week 1 install sheet. Do not start types on apt Go.

---

## Slide 3 — Outcomes

**On screen:** If Day 1 of week 2 works, you can…

**Contract with the class (read aloud):**
1. Declare values with `var`, `:=`, and `const`.  
2. Name the zero value of `int`, `string`, `bool`, and a pointer.  
3. Convert types **explicitly**. You write the conversion.  
4. Use `fmt` and `strings`; tell bytes from runes.  
5. Run `go test` on `FullName` — first test of the course.

**Say:** Lab is a worksheet + a tiny CLI. Homework is 10 exercises plus the test. `go mod init` is one command today. The meaning is week 4.

**Steps:**
1. Read the five outcomes.  
2. Hand out the worksheet (`docs/week-02-day-01/worksheet.md`).

---

## Slide 4 — Types are a design decision

**On screen:** A type answers: what kind of value is this, and what is allowed?

**Explain:**
- SMS later: student age is an `int`, email is a `string`, enrolled is a `bool`.  
- Wrong type compiles only if you force it. That is useful. Use it.  
- Names: `camelCase` inside a package, `MixedCaps` to export. Comments explain **why**.

**Ask:** “What type is a phone number?” → `string`. We do not do arithmetic on it.

**Board line:** *Types are a slice of design.*

**Steps:**
1. Connect to last week’s SE loop: this is design, before the first line of a handler.  
2. Keep SMS as a tease. Do not open SMS code.

---

## Slide 5 — `var` — say the name, then the type

**On screen:**

```go
var campus string = "Epic Learn"
var seats int
var open bool = true

var (
    first string
    last  string
)
```

**Explain simply:**
- Works at package level and inside functions.  
- If you omit the value, you still have a value: the **zero value**.  
- `var seats int` is `0`, not “empty”.

**Say:** Type this with them. Point at `seats`. The next slides make zero values the main idea.

**Steps:**
1. Type the lines in a scratch `main`.  
2. Print `seats` so they see `0`.  
3. Note: package-level `var` is allowed. Most student code today is inside `main`.

---

## Slide 6 — `:=` — short, only inside a function

**On screen:**

```go
func main() {
    name := "Ada"
    year := 1815
    ok := true
    fmt.Println(name, year, ok)
}
```

**Explain:**
- Declare **and** assign. Go infers the type from the right-hand side.  
- Illegal at package level.  
- Illegal if every name on the left already exists. Reuse needs `=`.  
- Inside `func`, this is the usual form. At least one name on the left must be new.

**Common errors to show:**
1. `:=` at package level → `syntax error: non-declaration statement outside function body`. Fix: `var`.  
2. `name := "Ada"` then `name := "Grace"` → `no new variables on left side of :=`. Fix: `name = "Grace"`.

**Steps:**
1. Type the happy path.  
2. Break it both ways. Read the compiler error aloud.  
3. Fix with `var` and with `=`.

---

## Slide 7 — `var` vs `:=`

**On screen:** Four cards — Use `var` · Use `:=` · Use `=` · Do not mix for style points.

**Explain each card:**

| Card | Plain English |
| --- | --- |
| Use `var` | Package level. Or you want the zero value and will assign later. Or you want the type written down because the value is not obvious |
| Use `:=` | Inside a function, first time you need the name, the value is right there. This is most of the course |
| Use `=` | The name already exists. You are changing it, not inventing it |
| Pick one per line | `gofmt` will not save a confusing declaration |

**Board line (leave it up):** `var` · `:=` · `=`

**Say:** Students confuse `:=` with `=` all term. Keep the three operators on the board.

**Steps:**
1. Point at each card.  
2. Quick oral check: “`seats` already exists and I want 31. Which operator?” → `=`.

---

## Slide 8 — `const`, and a light look at `iota`

**On screen:**

```go
const institute = "Epic Learn"
const maxSeats = 30

const (
    statusActive = iota  // 0
    statusIdle           // 1
    statusArchived       // 2
)
```

**Explain simply:**
- A `const` is known at compile time. You cannot assign a variable into it, and you cannot assign a new value later.  
- `iota` counts up in a `const` block. Remember the idea. Do not build an enum library today.

**Say:** `iota` is light. Show the block. We will see it again if we need status codes. Skip bit shifts with `iota`.

**Steps:**
1. Declare `const institute = "Epic Learn"`.  
2. Try `institute = "Other"`. Paste or read the compiler error — useful for homework exercise 4.  
3. Print the three `iota` values: 0, 1, 2.

---

## Slide 9 — Start with four, then two aliases

**On screen:** `int`, `float64`, `bool`, `string`, `byte`, `rune`.

**Explain:**

| Type | Plain English |
| --- | --- |
| `int` | Whole numbers. Default integer. 64-bit in this lab |
| `float64` | Decimals. Prefer this over `float32` unless a library forces you |
| `bool` | `true` or `false`. Nothing else |
| `string` | Text in double quotes. Immutable. UTF-8 under the hood |
| `byte` | Alias for `uint8`. One byte of data |
| `rune` | Alias for `int32`. One Unicode code point. Written `'අ'` |

**Say:** Skip `int8` / `uint64` tables unless someone asks. SMS fields: names and email are `string`. Phone is `string`. Date of birth will be `time` later.

**Steps:**
1. Read the six cards.  
2. Write `'A'` vs `"A"` once: rune vs string.

---

## Slide 10 — Zero values — Go never leaves junk

**On screen:**

```go
var n int          // 0
var s string       // ""
var ok bool        // false
var p *int         // nil
var names []string // nil  (week 3 — just notice it)
```

**Explain simply:**
- C and some older languages give you garbage. Go gives you a known value.  
- That is why `if s == ""` is a real check later, not a crash.  
- Pointers and slices are a preview only. Do not teach `*` or `append` today.

**This is the week-2 idea they must take home.**

**Steps:**
1. Draw the table on the board.  
2. Students will fill worksheet section A: zero value of `int`, `float64`, `string`, `bool`, `*int`.  
3. Answers to have ready: `0`, `0`, `""`, `false`, `nil`.

---

## Slide 11 — No implicit numeric conversion

**On screen:**

```go
var year int = 2026
var precise float64 = float64(year)

var score float64 = 3.9
var whole int = int(score) // 3

// year + 0.5           // does not compile
// int64(year) + year   // does not compile
```

**Explain:**
- `int` and `int64` are different types. So are `int` and `float64`.  
- You write the conversion. The compiler will not guess.  
- Truncation is your problem: `int(3.9)` is `3`.

**Say:** This prevents later bugs like mixing IDs and counts.

**Steps (live):**
1. Type `year + 0.5`. Read `mismatched types int and float64` (or similar) aloud.  
2. Fix with `float64(year) + 0.5`.  
3. Print `int(3.9)` so they see `3`.  
4. Worksheet section B: OK/FAIL on mixed add, conversion, `int(3.9)`, `int64 = int`, double `:=`, and `=`.

---

## Slide 12 — Type this with me

**On screen:** Live demo — `zeros.go`.

**File:** `~/epic-go/week02/zeros.go`

```go
package main

import "fmt"

func main() {
	var seats int
	var label string
	var open bool
	fmt.Printf("zeroes: %d %q %t\n", seats, label, open)
	celsius := 33
	fmt.Println(float64(celsius)*9/5 + 32)
}
```

**Explain:**
- `%d` int · `%q` quoted string · `%t` bool.  
- Expected zeros line: `zeroes: 0 "" false`  
- 33°C → Fahrenheit: `91.4`  
- Reference after they type: `docs/week-02-day-01/starter/zeros.go`

**Steps:**
1. Type with the class. Do not paste first.  
2. `gofmt -w zeros.go` then `go run zeros.go`.  
3. Change the conversion away: `celsius + 0.5` or treat `celsius` as if it were already `float64` in mixed add. Let it fail.  
4. Put `float64(celsius)` back.  
5. This is the start of the lab worksheet.

```bash
gofmt -w zeros.go
go run zeros.go
```

---

## Slide 13 — Arithmetic and assignment

**On screen:**

```go
a, b := 10, 3
sum := a + b     // 13
mod := a % b     // 1
a += 2           // 12
a++              // 13  (statement, not an expression)
```

**Explain:**
- `+` on strings concatenates: `"Ada" + " " + "Lovelace"`.  
- `++` is a statement of its own. There is no `a++ + b`.  
- Integer division: `10 / 3` is `3`. Use `float64` if you want `3.33`.

**Say:** Students from Python will be surprised by `10 / 3`. `a++` cannot go inside `fmt.Println`.

**Steps:**
1. Print `10 / 3` and `float64(10) / 3`.  
2. Show `a++` on its own line. Then try `fmt.Println(a++)` and read the error.  
3. Worksheet section C: `10 / 3` → `3`, `10 % 3` → `1`.

---

## Slide 14 — Comparison and logic

**On screen:**

```go
name := "Ada"
fmt.Println(name == "Ada")   // true
fmt.Println(name != "ada")   // true — case matters
enrolled, paid := true, false
fmt.Println(enrolled && paid) // false
fmt.Println(enrolled || paid) // true
fmt.Println(!paid)            // true
```

**Explain:**
- Strings compare lexicographically, byte by byte. Good enough for homework. Locale sorting is later.  
- We will put these inside `if` next week. Today, print the `bool`.

**Say:** There is no conversion from `int` to `bool`. `if 1` is a Java/C habit. In Go, `bool` is only `true` or `false`.

**Steps:**
1. Run the prints.  
2. Worksheet: `"Ada" == "ada"` → `false`. `true && false` → `false`.  
3. Do not start `if` / `for`.

---

## Slide 15 — Bitwise — know they exist

**On screen:**

```go
fmt.Println(1<<3)   // 8   shift
fmt.Println(6 & 3)  // 2   and
fmt.Println(6 | 3)  // 7   or
fmt.Println(6 ^ 3)  // 5   xor
```

**Explain:**
- You will not need these for SMS fields.  
- They show up in flags, permissions, and some interview questions.  
- If the lab is slow, skip the live typing here. The handout has the table.

**Say:** Pace valve. If conversion + zeros ate time, show the slide and move to `fmt`. Do not invent a bit-twiddling exercise.

**Steps:**
1. One print of `1<<3` if time allows.  
2. Move on. Never skip zero values or `go test` later.

---

## Slide 16 — Print so another human can read it

**On screen:**

```go
fmt.Println("plain", 42)
fmt.Printf("name=%s age=%d ok=%t type=%T\n", "Ada", 36, true, 36)
s := fmt.Sprintf("Hello, %s", "Epic Learn")
fmt.Println(s)
```

**Explain verbs:**
- `%s` string · `%d` int · `%f` float · `%t` bool · `%v` default · `%T` type · `%q` quoted string.  
- `Println` adds spaces and a newline. `Printf` does not guess — you write the verbs.

**Say:** `Sprintf` is one way `FullName` could be written. We will use `+` or `strings` so the test is obvious.

**Steps:**
1. Run the three prints.  
2. Have them print `%T` of an inferred `:=` value, e.g. `year := 1815` → `int`.  
3. Homework exercise 7 asks when to pick `%v`, `%T`, and `%q`.

---

## Slide 17 — The package you will import every week

**On screen:** `strings` — `TrimSpace`, `ToUpper`, `Contains`, `Split`, `Join`.

```go
import "strings"

s := "  Ada Lovelace  "
fmt.Println(strings.TrimSpace(s))
fmt.Println(strings.ToUpper("sms"))
fmt.Println(strings.Contains(s, "Ada"))
fmt.Println(strings.Split("a,b,c", ","))
fmt.Println(strings.Join([]string{"Ada", "Lovelace"}, " "))
```

**Explain:**
- `Split` / `Join` use a slice. Copy the line. Slices as a topic are week 3.  
- `FullName` homework: trim, then join with one space.

**Say:** This function wants a list of strings. We will learn the type next week. `TrimSpace` is the teaching point for `FullName`.

**Steps:**
1. Run `TrimSpace`, `ToUpper`, `Contains` on `"  sms  "` for the room (homework exercise 8).  
2. Do not explain slices.

---

## Slide 18 — `len` counts bytes, not letters

**On screen:**

```go
import "unicode/utf8"

fmt.Println(len("cafe"))                         // 4
fmt.Println(len("café"))                         // 5
fmt.Println(utf8.RuneCountInString("café"))      // 4
fmt.Println(len("සිංහල"))                        // 15
fmt.Println(utf8.RuneCountInString("සිංහල"))     // 5
```

**Explain simply:**
- A Go `string` is a read-only sequence of bytes, usually UTF-8.  
- A `rune` is a Unicode code point. The letter `é` is one rune and two bytes.  
- `සි` is two runes: `ස` + the vowel sign `ි`. Students may count six letters; Unicode has five code points. Measure, do not guess.

**Sri Lankan classroom.** Type `සිංහල` live. Do this before SMS names.

**Say:** Do not treat `word[0]` as a letter.

**Steps:**
1. Print the five numbers on the slide.  
2. Worksheet section D: `"cafe"` 4/4, `"café"` 5/4, `"සිංහල"` 15/5.  
3. One sentence from students: why is `len("café")` not 4?

---

## Slide 19 — Print what `len` actually measured

**On screen:** Live demo — UTF-8 file with `range`.

**File:** `~/epic-go/week02/runes.go`

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	word := "සිංහල"
	fmt.Printf("bytes=%d runes=%d %q\n",
		len(word), utf8.RuneCountInString(word), word)
	for i, r := range word {
		fmt.Printf("%d %c %U\n", i, r, r)
	}
}
```

**Explain:**
- `range` over a string yields runes and a **byte** index. Week 3 will revisit `range`.  
- Today: look at the numbers. The index jumps by more than 1. That is UTF-8.  
- Also type `café` once so they see `é` as two bytes.

**Say:** You may show this `for` without teaching `for` as a topic. “This loop walks the string.” Do not teach indexing `word[0]` as a letter.

**Steps:**
1. Type with the class. Reference: `docs/week-02-day-01/starter/runes.go`.  
2. `gofmt -w runes.go` then `go run runes.go`.  
3. Point at the first line: `bytes=15 runes=5`.  
4. Point at index jumps (0, then a jump of 3, and so on).

---

## Slide 20 — Dates exist. We need them for SMS later.

**On screen:**

```go
import "time"

now := time.Now()
fmt.Println(now.Format("2006-01-02"))
fmt.Println(now.Weekday())

dob, err := time.Parse("2006-01-02", "2001-05-17")
fmt.Println(dob, err)
```

**Explain:**
- The layout is the **reference date** `Mon Jan 2 15:04:05 MST 2006` — not `YYYY-MM-DD`.  
- Write `2006-01-02` when you want year-month-day. Memorise that pattern.  
- One sentence for the magic numbers: 1 2 3 4 5 6 7 → month 1, day 2, hour 3, minute 4, second 5, year 6, zone 7.  
- `err` is a preview. If parse fails it is not `nil`. Next week we still will not master errors.

**Say:** Do not teach the whole `time` package. One format, one parse.

**Steps:**
1. Run `Format` and `Weekday`.  
2. Parse `"2001-05-17"` with layout `2006-01-02`.  
3. If someone types `YYYY-MM-DD`, show `time: parsing time … cannot parse` and fix the layout.

---

## Slide 21 — Names and comments

**On screen:** camelCase · MixedCaps to export · Comments say why · gofmt still wins.

**Explain:**
- `firstName`, `seatCount`. Go identifiers use camelCase, not `first_name`.  
- `FullName` is visible from a test in another file of the same package, and later from other packages. `fullName` is not exported.  
- Do not write `// increment i`. Write why this number is 30, or why we trim spaces.  
- Alignment, tabs, spacing — `gofmt` wins. Review looks at names and behaviour.

**Say:** `FullName` is capitalised because the homework test calls it that, and because week 1’s export rule comes back. Same-package tests can call unexported names — mention that only if someone asks.

**Steps:**
1. Point back to week 1: `Println` vs `println`.  
2. Tell them the test file will call `FullName`.

---

## Slide 22 — Flags today, HTTP in week 5

**On screen:** Live demo — tiny CLI.

**File:** `~/epic-go/week02/greet.go`

```go
package main

import (
	"flag"
	"fmt"
)

func main() {
	first := flag.String("first", "", "first name")
	last := flag.String("last", "", "last name")
	flag.Parse()
	fmt.Println(*first, *last)
}
```

```bash
go run greet.go -first Ada -last Lovelace
```

**Explain:**
- `flag.String` returns `*string` (a pointer). Write `*` to read the value. Theory is week 8.  
- Say: “the star means the value in that box.” Do not explain pointers.  
- Then put `FullName` in the middle. In class, `return first + " " + last` is enough. Homework adds `TrimSpace` and empty-part rules.  
- Reference after they type the lab version: `docs/week-02-day-01/starter/greet.go`.

**If they forget `*`:** the program prints a pointer like `0xc000…`.

**Steps:**
1. Type the flags version. Run the command above.  
2. Show the pointer print once if time, then add `*`.  
3. Lab: students make it print a single full name.

---

## Slide 23 — `go test` on a pure function

**On screen:** Live demo — first test of the course.

**Folder:** `~/epic-go/week02/names`

```go
// names.go          package names
func FullName(first, last string) string {
    return first + " " + last
}

// names_test.go     package names
func TestFullName(t *testing.T) {
    got := FullName("Ada", "Lovelace")
    if got != "Ada Lovelace" { t.Fatalf("got %q", got) }
}
```

**One new command so the test can run:**

```bash
cd ~/epic-go/week02/names
go mod init epiclearn/week02
go test
```

**Explain:**
- `go mod init` is a ritual today. Meaning: week 4. If `go.mod` already exists, do not run it again.  
- Both files use `package names`. The test function name starts with `Test`.  
- Fail `FullName` first (return only `first`). Then `go test`. Students must see **red → green**.  
- Green is the gate. Improve `FullName` with `TrimSpace` for homework.  
- Starter homework version (after they type the class version): `starter/names/names.go` and `names_test.go`.

**Steps:**
1. Type the files. Do not paste a test framework.  
2. `go mod init epiclearn/week02`. Show `go.mod` with `module epiclearn/week02` and `go 1.25`.  
3. Make `FullName` return only `first`. Run `go test` — red.  
4. Return `first + " " + last`. Run `go test` — green (`PASS`).  
5. If they see `cannot find main module`, they skipped `go mod init` or they are in the wrong folder.

---

## Slide 24 — Done when all of this is true

**On screen:** Lab gate.

**Say (simple):**  
You leave when the worksheet is filled, `zeros.go` and `greet` run, `go test` is green, and I have your GitHub URL.

**Gate checklist (also on `docs/week-02-day-01/lab-sheet.html`):**
- [ ] Worksheet: every zero-value and conversion cell filled  
- [ ] `zeros.go` prints zeros and a correct Celsius → Fahrenheit  
- [ ] `greet.go -first … -last …` prints a single full name  
- [ ] `go test` in the `names` folder is green for `FullName("Ada","Lovelace")`  
- [ ] Commit and push to GitHub. Show me the URL before you leave  

**Steps:**
1. Put the gate on the board.  
2. Pair done with stuck.  
3. Typical: `:=` at package level, missing `*`, `go test` without `go.mod`, arguing about `len("café")`.  
4. Tick your URL sheet (`instructor-checklist.md`). Homework is on the handout — there is no homework slide.

**.gitignore** for this folder (starter): `zeros`, `greet`, `runes`, `*.exe`. Keep binaries off GitHub.

---

## Slide 25 — Week 3 — control flow, slices, maps

**On screen:** Next session.

**Say:**
- `if`, `switch`, `for`, `range`.  
- Arrays vs slices; `append` and the backing-array gotcha.  
- Maps and the comma-ok check.  
- Bring a green `go test` and the ten exercises.

**Homework (`homework.md`):**
- Exercises 1–9 in `exercises.md` (run, then one or two sentences plus output).  
- Exercise 10: `FullName` with `TrimSpace`, one space, empty last → first only, empty first → last only. Tests include trim cases. `go test` must be green.

**Steps:**
1. Tell them the due date.  
2. Do not start slices today even if the lab finishes early. Extra time: more UTF-8 examples or a second test case on `FullName`. Week 3 is dense.

---

## Slide 26 — Questions

**On screen:** Questions.

**Say (simple):**  
Ask now. Then fill the worksheet and finish the lab. I need your GitHub URL and a green `go test` before you leave.

**Steps:**
1. Take questions.  
2. Then start the worksheet. Stay standing.  
3. End by collecting GitHub URLs and ticking the lab sheet.  
4. Nobody leaves without a filled worksheet, `greet` printing a full name, and green `go test` on `FullName`.

---

## Appendix A — Demo cheat sheet (instructor)

```bash
# Before class
go version   # must be go1.25.x
# Your ~/epic-go/week02 already works: zeros.go, greet.go, names + go test

mkdir -p ~/epic-go/week02/names
cd ~/epic-go/week02

# Live: zeros
gofmt -w zeros.go
go run zeros.go
# Expected: zeroes: 0 "" false
#           91.4

# Live: UTF-8
go run runes.go
# Expected first line includes: bytes=15 runes=5

# Live: CLI
go run greet.go -first Ada -last Lovelace

# Live: first test
cd ~/epic-go/week02/names
go mod init epiclearn/week02   # once; skip if go.mod exists
go test                        # show FAIL, then PASS
```

**Files to open:**
1. `zeros.go` — zero values + `float64`  
2. `runes.go` — `len` vs runes  
3. `greet.go` — flags + `*`  
4. `names/names.go` + `names_test.go`

**Kit:** `docs/week-02-day-01/worksheet.md` · `lab-sheet.html` · `troubleshooting.md` · `starter/`

**Do not today:** `if` / `for` / `switch` as a topic, slices as a topic, maps, methods, pointer theory, modules theory, REST, SMS repo.

---

## Appendix B — Student day checklist (print / share)

1. [ ] `go version` is still go1.25.x  
2. [ ] Worksheet sections A–D filled (zeros, conversions, operators, runes)  
3. [ ] `go run zeros.go` prints zeros and a Fahrenheit value  
4. [ ] `go run greet.go -first Ada -last Lovelace` prints a full name (not a pointer)  
5. [ ] `names/` has `go.mod`, `names.go`, `names_test.go`  
6. [ ] `go test` in `names/` is green for `FullName("Ada","Lovelace")`  
7. [ ] GitHub has the week 2 files, **not** compiled binaries  
8. [ ] I showed the instructor the URL and `PASS`  

Homework before next class: nine short answers in `exercises.md` + `FullName` trim tests.

---

## Appendix C — Q&A

**Q: Why did `:=` fail at the top of the file?**  
A: `:=` works only inside a function. At package level use `var`.

**Q: I got `no new variables on left side of :=`.**  
A: The name already exists. Use `=`.

**Q: Why will Go not add `int` and `float64`?**  
A: They are different types. Convert one side: `float64(year) + 0.5`.

**Q: What is `int(3.9)`?**  
A: `3`. Conversion toward zero drops the fraction. That is your responsibility.

**Q: `len("café")` is 5. Are there five letters?**  
A: `len` counts bytes. `é` is two bytes. `utf8.RuneCountInString("café")` is 4.

**Q: How many runes in `සිංහල`?**  
A: Measure with `utf8.RuneCountInString`. The slide value is 5. The vowel sign `ි` is its own code point. `len` is 15.

**Q: The program printed `0xc000…`.**  
A: You printed the flag pointer. Use `*first` and `*last`.

**Q: `go test` says it cannot find the main module.**  
A: `cd` into `names` and run `go mod init epiclearn/week02` once, then `go test`.

**Q: Why `go mod init` if modules are week 4?**  
A: `go test` needs a `go.mod` in that folder. Today it is a ritual. Week 4 explains it.

**Q: `time.Parse` failed with `YYYY-MM-DD`.**  
A: The layout is `2006-01-02`.

**Q: Can we start `if` and slices today?**  
A: Week 3. Today types, strings, and the first test.

**Q: Where is homework?**  
A: `docs/week-02-day-01/homework.md` and the student handout.

---

## Appendix D — If time is short

| Keep | Cut |
| --- | --- |
| Zero-value table + live `zeros.go` | Bitwise live typing (slide 15) |
| Explicit conversion failure | Extra `iota` examples |
| Bytes vs runes with `සිංහල` | Long `time` package tour |
| Flags CLI with `*` | stdin stretch on the lab sheet |
| Red → green `go test` | Second UTF-8 `range` walkthrough |

Never skip: **zero values** and **`go test` red → green**.  
If conversion + UTF-8 eat time, cut bitwise.

---

*Teaching aid for Week 2 Day 1 presentation — use beside the slides, not instead of them.*
