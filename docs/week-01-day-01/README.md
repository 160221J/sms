# Week 1, Day 1 — full kit

Everything needed to teach and sit Day 1. **No SMS code today.**

**Print these (PDFs):** [`pdf/`](pdf/) — every page has the Epic Learn logo header and the footer *Epic Learn Institute of Higher Education - Go Programming Master Course*.

| PDF | Use |
| --- | --- |
| [week-01-day-01-slides.pdf](pdf/week-01-day-01-slides.pdf) | Projector / student copy of the deck |
| [week-01-day-01-slides.pptx](pdf/week-01-day-01-slides.pptx) | Editable PowerPoint (text boxes + logo). Rebuild: `python3 docs/week-01-day-01/build_editable_pptx.py` |
| [student-handout.pdf](pdf/student-handout.pdf) | Give every student |
| [lab-sheet.pdf](pdf/lab-sheet.pdf) | Gate before they leave |
| [week-01-day-01-notes.pdf](pdf/week-01-day-01-notes.pdf) | Your script |
| [presentation-guide.pdf](pdf/presentation-guide.pdf) | Full presenter guide |
| [install.pdf](pdf/install.pdf) | Ubuntu / WSL / macOS |
| [troubleshooting.pdf](pdf/troubleshooting.pdf) | Walk the room |
| [homework.pdf](pdf/homework.pdf) · [why-go.template.pdf](pdf/why-go.template.pdf) | After class |
| [pre-class.pdf](pdf/pre-class.pdf) | Send 2–3 days before |
| [instructor-checklist.pdf](pdf/instructor-checklist.pdf) | Packing + URL sheet |
| [COURSE.pdf](pdf/COURSE.pdf) | Full 16-week curriculum |
| [sms-project-spec.pdf](pdf/sms-project-spec.pdf) | SMS capstone spec |

Regenerate on Ubuntu (PEP 668 — do **not** `pip install --user` into system Python):

```bash
sudo apt install python3-venv python3-full
# Google Chrome must be on PATH as google-chrome (for PDFs)
./docs/week-01-day-01/generate.sh
```

PowerPoint only (no Chrome): `./docs/week-01-day-01/generate.sh --pptx-only`

| Who | Open / print |
| --- | --- |
| Instructor presenting | [../slides/week-01-day-01.html](../slides/week-01-day-01.html) (F fullscreen, N notes, P PDF) |
| Instructor guide | [presentation-guide.md](presentation-guide.md) |
| Instructor script | [../slides/week-01-day-01-notes.md](../slides/week-01-day-01-notes.md) |
| Instructor packing + URL sheet | [instructor-checklist.md](instructor-checklist.md) |
| Night before | [pre-class.md](pre-class.md) |
| Students (print 2 pages) | [student-handout.html](student-handout.html) |
| Students lab gate | [lab-sheet.html](lab-sheet.html) |
| Install by OS | [install.md](install.md) |
| When something breaks | [troubleshooting.md](troubleshooting.md) |
| Homework | [homework.md](homework.md) · template [why-go.template.md](why-go.template.md) |
| Reference only (after they type it) | [starter/hello.go](starter/hello.go) · [starter/.gitignore](starter/.gitignore) |
| VS Code JSON | [vscode-settings.json](vscode-settings.json) |

**Gate:** nobody leaves without `go version` → 1.25.x and a GitHub URL that contains `hello.go`.

| --- | --- |
| Instructor presenting | [../slides/week-01-day-01.html](../slides/week-01-day-01.html) (F fullscreen, N notes, P PDF) |
| Instructor script | [../slides/week-01-day-01-notes.md](../slides/week-01-day-01-notes.md) |
| Instructor packing + URL sheet | [instructor-checklist.md](instructor-checklist.md) |
| Night before | [pre-class.md](pre-class.md) |
| Students (print 2 pages) | [student-handout.html](student-handout.html) |
| Students lab gate | [lab-sheet.html](lab-sheet.html) |
| Install by OS | [install.md](install.md) |
| When something breaks | [troubleshooting.md](troubleshooting.md) |
| Homework | [homework.md](homework.md) · template [why-go.template.md](why-go.template.md) |
| Reference only (after they type it) | [starter/hello.go](starter/hello.go) · [starter/.gitignore](starter/.gitignore) |
| VS Code JSON | [vscode-settings.json](vscode-settings.json) |

**Gate:** nobody leaves without `go version` → 1.25.x and a GitHub URL that contains `hello.go`.
