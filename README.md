# Project_250 — St. Joseph's High School, Khulna Website

Project for 2-2. School management system.

**Authors:** Mehrab Hasan & Mayaz

A full-stack, database-driven school website built as a 2nd-year CSE project.

| Layer | Technology |
|---|---|
| Frontend | HTML5, CSS3, Vanilla JavaScript (Fetch API) |
| Backend | Go 1.22+ standard library (`net/http` ServeMux), REST API |
| Database | PostgreSQL 16 (driver: `pgx` via `database/sql`) |
| Passwords | bcrypt (`golang.org/x/crypto/bcrypt`) |
| Deployment | Docker & Docker Compose |

> **Disclaimer:** this is a student academic project, not the official website of the school. Facts that could be verified online are cited in `research/sources.md`. Teachers, students, staff and events that could not be verified are **demo data** (`is_demo = true`), shown on the site with a "Demo" badge, and can be replaced from the admin dashboard.

## Features

- **8 public sections:** Home, About Us, Teachers, Administration, Sports, Co-curricular, Admission, Notice Board (+ notice detail page)
- **Visitor counter** stored in PostgreSQL; one visit per 30-minute browser session (refreshes are not counted); persists across restarts
- **Teacher directory** with server-side search and subject/designation filters, profile view
- **Notice board:** categories, search, pagination, PDF attachments, pinned & important notices, drafts and **scheduled publishing**
- **Admission portal:** admin-editable information + validated inquiry form with reference number
- **Sports & co-curricular** events with photo galleries and linked student achievements
- **Admin dashboard:** statistics, 14-day visit chart, full CRUD for all content, image/PDF upload, application review workflow, school-information editor, admin users with roles (superadmin / editor), password change
- **Three login types** on one page (`/login.html`):
  - **Student** — own profile, subject-wise results, GPA trend chart, previous results, position in section, achievements, change password
  - **Teacher** — student records (add/edit/delete, photo, blood group, parents, address, comments), marks entry grid, **CSV upload/download of marks**, publish exams, class performance charts, achievements
  - **Admin** — website content, teachers, teacher logins, alumni, notices, admissions, admin users
- **Student database:** 160 test students (20 per class, Classes 3–10, sections A/B), 2 sessions of enrollments, 4 exams, 3,300 subject-wise results with grades/GPA computed by PostgreSQL
- **Alumni section** on the homepage, animated statistics and SVG charts
- **Security:** bcrypt, HttpOnly + SameSite session cookies, CSRF header, parameterized SQL, rate limiting, upload sniffing, CSP & security headers

## Project structure

```
school-website/
├── backend/            Go API server
│   ├── main.go         entry point (config → DB → migrations → routes → server)
│   ├── config/         environment configuration
│   ├── database/       connection pool + migration runner
│   ├── models/         structs + field whitelist for content tables
│   ├── repositories/   all SQL (parameterized)
│   ├── services/       validation, auth, business logic
│   ├── handlers/       HTTP handlers (JSON in/out, uploads)
│   ├── middleware/     logging, recovery, security headers, CORS, rate limit, auth
│   ├── routes/         URL routing + static file serving
│   └── utils/          helpers
├── frontend/           HTML pages, login.html, css/, js/, assets/, admin/, teacher/, student/
├── database/
│   ├── migrations/     001 schema · 002 verified school info · 003 students, results, portals, alumni
│   └── seed/           001 demo content · 002 160 demo students with results
├── research/           school_data.md, sources.md, missing_information.md
├── docs/               ER diagram, API docs, project documentation, GitHub guide
├── tests/api_test.sh   86 automated end-to-end API checks
├── Dockerfile, docker-compose.yml, .env.example
```

## Getting started

### Option A — Docker (recommended)

Requirements: [Docker Desktop](https://www.docker.com/products/docker-desktop/).

```bash
cp .env.example .env          # then edit POSTGRES_PASSWORD and ADMIN_PASSWORD
docker compose up --build
```

Open http://localhost:8080 and click **Login** (top right) — http://localhost:8080/login.html

| Login type | Username / ID | Password |
|---|---|---|
| Student | any student ID, e.g. `S202607A05` (= session 2026, Class **07**, Section **A**, Roll **05**) | `student123` |
| Teacher | `teacher1` … `teacher10` | `teacher123` |
| Admin | `admin` | `ADMIN_PASSWORD` from your `.env` |

Demo passwords are only set for demo records and only when `SEED_DEMO_DATA=true`; change them (or set `DEMO_*_PASSWORD`) before real use.

Stop with `Ctrl+C`; data is kept in Docker volumes. Reset everything: `docker compose down -v`.

### Option B — Run manually

Requirements: Go 1.22+ and PostgreSQL 14+.

```bash
# 1. create the database
psql -U postgres -c "CREATE USER school WITH PASSWORD 'school_password';"
psql -U postgres -c "CREATE DATABASE school_db OWNER school;"

# 2. configure
cp .env.example .env    # set DATABASE_URL and ADMIN_PASSWORD

# 3. run (from the backend folder)
cd backend
go mod tidy             # downloads pgx and x/crypto, creates go.sum (first time only)
go run .
```

The server applies the SQL migrations automatically, loads demo data if `SEED_DEMO_DATA=true`, creates the first superadmin, and serves the site at http://localhost:8080.

### Run the tests

With the server running:

```bash
ADMIN_PASSWORD=your_admin_password bash tests/api_test.sh http://localhost:8080
```

## Replacing demo data

1. Log in to the dashboard → **Overview** shows how many demo records remain.
2. In each section choose **Demo only** in the filter, then edit records with verified information (and untick *Demo record*) or delete them.
3. Update **School information** (logo, motto, phone, email, Facebook page, headteacher, admission details).
4. Upload real photographs only with the school's permission.

To start without any demo data, set `SEED_DEMO_DATA=false` before the first run.

## Uploading marks from Excel / Google Sheets

1. Teacher portal → **Enter / upload marks** → choose exam, class and section → **Download CSV**.
2. Fill the `marks` column (leave empty to remove a mark) and save as **CSV**.
3. Drop the file on the upload box. All rows are validated first and saved in one transaction — if any row is wrong, nothing is saved and the problems are listed.
4. **Exams & publishing** → *Publish results* makes them visible to students.

## Documentation

- [Project documentation](docs/project_documentation.md) — requirements, architecture, use cases, security, testing report, phase reports
- [ER diagram](docs/ER_diagram.md)
- [API documentation](docs/API_documentation.md)
- [How to push to GitHub](docs/GITHUB_GUIDE.md)
- [Research data](research/school_data.md) · [Sources](research/sources.md) · [Missing information](research/missing_information.md)
