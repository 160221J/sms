# Student Management System (SMS)

Demo / capstone project for the Epic Learn **Go Programming Master Course**.

- **Curriculum (16 weeks):** [COURSE.md](COURSE.md)
- **Project spec:** [docs/sms-project-spec.md](docs/sms-project-spec.md)
- **Week 1 teaching kit:** [docs/week-01-day-01/](docs/week-01-day-01/)
- **Week 2 teaching kit:** [docs/week-02-day-01/](docs/week-02-day-01/)
- **Week 3 teaching kit:** [docs/week-03-day-01/](docs/week-03-day-01/)
- **Week 4 teaching kit:** [docs/week-04-day-01/](docs/week-04-day-01/)
- **Week 5 teaching kit:** [docs/week-05-day-01/](docs/week-05-day-01/)
- **Week 6 teaching kit:** [docs/week-06-day-01/](docs/week-06-day-01/)
- **Week 7 teaching kit:** [docs/week-07-day-01/](docs/week-07-day-01/)
- **Week 8 teaching kit:** [docs/week-08-day-01/](docs/week-08-day-01/)
- **Week 9 teaching kit:** [docs/week-09-day-01/](docs/week-09-day-01/)
- **Week 10 teaching kit:** [docs/week-10-day-01/](docs/week-10-day-01/)
- **Week 11 teaching kit:** [docs/week-11-day-01/](docs/week-11-day-01/)
- **Week 12 teaching kit:** [docs/week-12-day-01/](docs/week-12-day-01/)
- **Week 13 teaching kit:** [docs/week-13-day-01/](docs/week-13-day-01/)
- **Week 14 teaching kit:** [docs/week-14-day-01/](docs/week-14-day-01/)
- **Week 15 teaching kit:** [docs/week-15-day-01/](docs/week-15-day-01/)
- **Week 16 teaching kit:** [docs/week-16-day-01/](docs/week-16-day-01/)
- **Slides index:** [docs/slides/](docs/slides/)
- **Postman collection (API):** [docs/postman/](docs/postman/)

## Run (week 15+)

PostgreSQL database `sms`, then:

```bash
psql -U postgres -d sms -f backend/migrations/001_init.sql
cp backend/.env.example backend/.env   # edit secrets locally; never commit .env
cd backend && go run ./cmd/server
```

```bash
cd frontend && npm install && npm run dev
```

API: `http://localhost:8080` · UI: `http://localhost:5173`
