# Project_250 · St. Joseph's High School, Khulna

A simple school website for the CSE 2nd year project.

**Pages:** Home · Teachers · Co-curricular · Notices · Student login (see results) · Admin login (manage everything)

**Technologies:** HTML, CSS, JavaScript (frontend) · Go (backend) · PostgreSQL (database)

> Student project, not the official school website. Teachers, students and marks are test data.

## Folders

```
index.html, teachers.html,     the website pages (frontend)
activities.html, notices.html,
login.html, student.html,
admin.html
css/style.css                  one stylesheet for all pages
js/main.js                     shared code: calls the API and fills the pages
js/student.js                  student result page
js/admin.js                    admin panel
js/demo.js                     demo mode (used only when the Go server is not running)
backend/                       Go server (one package, files split by job)
database/schema.sql            tables
database/seed.sql              test data
```

## Way 1: Open with VS Code Live Server (quick look)

1. Open this folder in VS Code.
2. Right-click `index.html` → **Open with Live Server**.

The whole website works, including both logins. Live Server cannot run Go, so the site runs in
**demo mode**: it uses the same test data as `seed.sql` and saves changes in your browser.
A small "Demo mode" label shows in the corner; click it to reset the demo data.

## Way 2: Run the real Go server + PostgreSQL

1. Install Go (1.24 or newer) and PostgreSQL.
2. Create the database:
   ```
   psql -U postgres -c "CREATE USER school WITH PASSWORD 'school';"
   psql -U postgres -c "CREATE DATABASE school_db OWNER school;"
   ```
3. Copy `.env.example` to `.env`.
4. Start the server:
   ```
   cd backend
   go mod tidy
   go run .
   ```
5. Open http://localhost:8080

The first time it runs, the server creates the tables and loads the test data by itself.

Or with Docker: `docker compose up --build`, then open http://localhost:8080

## Test logins

| Login   | ID / Username                 | Password   |
|---------|-------------------------------|------------|
| Student | 2026001 … 2026010             | student123 |
| Admin   | admin                         | admin123   |

## Features

- Home page with latest notices and co-curricular activities
- Teachers, Co-curricular and Notices pages (filter for important notices)
- Student login: marks, grades, GPA, pass/fail status and a print button
- Admin login: add or delete students, marks, teachers, notices and activities, plus a student search
- Custom 404 page, works on mobile, keyboard friendly

## How it works

1. The browser opens a page, for example `teachers.html`.
2. `main.js` calls the Go API: `GET /api/teachers`.
3. Go runs `SELECT ... FROM teachers` on PostgreSQL and sends the rows back as JSON.
4. JavaScript turns the JSON into cards on the page.

**Login:** the browser sends the ID and password to `POST /api/login`. Go checks the password
hash, makes a random token, saves it in the `sessions` table and in a cookie. Every student or
admin request checks that cookie first (`onlyFor` in `auth.go`).

**Passwords** are never saved as plain text. They are saved as `salt:hash` using PBKDF2-SHA256
(Go standard library).

**Results:** marks are saved per student, exam and subject. Go turns marks into grades with
the Bangladesh grading system (80+ = A+ 5.00 … below 33 = F) and calculates the GPA. If any
subject is F, the GPA is 0.00.

### Backend files

| File          | What it does                                             |
|---------------|----------------------------------------------------------|
| `main.go`     | starts the server, lists all routes, serves the pages    |
| `database.go` | connects to PostgreSQL, creates tables the first time    |
| `auth.go`     | passwords, login, logout, `onlyFor` (protects routes)    |
| `public.go`   | teachers, co-curricular activities, notices              |
| `student.go`  | the logged-in student's result and GPA                   |
| `admin.go`    | admin: add / delete students, marks, teachers, notices   |
| `helpers.go`  | JSON helpers, `.env` reader, grade calculation           |

### API

| Method | URL                               | Who     |
|--------|-----------------------------------|---------|
| GET    | `/api/teachers`                   | anyone  |
| GET    | `/api/activities`                 | anyone  |
| GET    | `/api/notices?limit=3`            | anyone  |
| POST   | `/api/login`, `/api/logout`       | anyone  |
| GET    | `/api/student/result`             | student |
| GET    | `/api/admin/stats`                | admin   |
| GET/POST | `/api/admin/students`           | admin   |
| GET/POST | `/api/admin/results?student=ID` | admin   |
| POST   | `/api/admin/teachers`, `/notices`, `/activities` | admin |
| DELETE | `/api/admin/{table}/{id}`         | admin   |

### Database tables

`admins`, `students`, `results`, `teachers`, `activities`, `notices`, `sessions`
(see `database/schema.sql`).
