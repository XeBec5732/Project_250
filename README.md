# Project_250 - St. Joseph's High School, Khulna Website

Project for 2-2. School management system.

**Authors:** Mehrab Hasan & Mayaz

A website for St. Joseph's High School, Khulna with a notice board, teacher list, admission form,
sports and activities pages, and three logins (admin, teacher and student).

**Technologies:** HTML, CSS, JavaScript (frontend) · Go (backend) · PostgreSQL (database)

> This is a student project, not the official school website. Teachers, students and marks in the
> database are test data.

## Folders

```
backend/    Go server (all files are in one package)
frontend/   HTML pages, style.css, js/ and images/
database/   schema.sql (tables) and seed.sql (test data)
docs/       project report
```

## How to run

### With Docker (easiest)

```
docker compose up --build
```

Open http://localhost:8080

### Without Docker

1. Install Go and PostgreSQL.
2. Create a database:
   ```
   psql -U postgres -c "CREATE USER school WITH PASSWORD 'school';"
   psql -U postgres -c "CREATE DATABASE school_db OWNER school;"
   ```
3. Copy `.env.example` to `.env` (change the values if needed).
4. Start the server:
   ```
   cd backend
   go mod tidy
   go run .
   ```
5. Open http://localhost:8080

The first time it runs, the server creates all tables and loads the test data by itself.

## Test logins

| Login   | Username / ID                  | Password                         |
|---------|--------------------------------|----------------------------------|
| Student | S202607A05 (any student code)  | student123                       |
| Teacher | teacher1 ... teacher10         | teacher123                       |
| Admin   | admin                          | admin123 (or ADMIN_PASSWORD in .env) |

Student code format: `S` + session + class + section + roll. So `S202607A05` means session 2026,
Class 7, Section A, Roll 5.

## Features

- 8 pages: Home, About, Teachers, Administration, Sports, Activities, Admission, Notices
- Visitor counter saved in the database
- Admission inquiry form
- Admin panel: teachers, notices (with PDF), sports & activities (with photos), administration,
  alumni, gallery, admission applications, school information
- Teacher panel: add/edit students, enter marks or upload a CSV file, publish results, add achievements
- Student panel: profile, subject-wise result, GPA, position, previous results, achievements
- 160 test students (20 in each class from 3 to 10)

More details are in [docs/report.md](docs/report.md).
