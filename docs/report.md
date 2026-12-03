# Project Report - St. Joseph's High School Website

Course project, 2nd year 2nd semester
Authors: Mehrab Hasan & Mayaz

---

## 1. Introduction

We made a website for St. Joseph's High School, Khulna. The school started in 1940 and is one of the old
schools of Khulna city, but we could not find an official website for it. Most information about the
school is spread across Wikipedia, news articles and Facebook posts.

Our website has public pages for visitors and three separate logins:

- **Admin** - manages the website content (teachers, notices, events, alumni, gallery, school info, admissions)
- **Teacher** - manages student records and marks
- **Student** - sees their own details and results

## 2. Problem Statement

- Notices are usually posted on paper or Facebook, so students miss them.
- Guardians have to visit the school just to ask about admission.
- Students cannot check their results or previous results online.
- Teachers keep marks in registers or separate Excel files.

## 3. Objectives

1. Show correct information about the school in one place.
2. Make a digital notice board.
3. Take admission inquiries online.
4. Let teachers enter marks and let students see their results.
5. Learn how a frontend, a backend and a database work together.

## 4. Technologies Used

| Part | Technology | Why we used it |
|---|---|---|
| Frontend | HTML, CSS, JavaScript | Required for the course; no framework so it is easy to follow |
| Backend | Go (standard `net/http` package) | Fast, simple, and we can build a REST API without a framework |
| Database | PostgreSQL | Relational database with foreign keys and constraints |
| Password hashing | bcrypt (`golang.org/x/crypto/bcrypt`) | Passwords are never saved as plain text |
| DB driver | pgx | PostgreSQL driver for Go |
| Deployment | Docker Compose | Starts the database and the server with one command |

## 5. How the Parts Talk to Each Other

```
Browser (HTML + CSS + JS)
      |
      |  fetch("/api/teachers")   ->  JSON
      v
Go server (backend/main.go)
      |
      |  SQL query with $1, $2 ...
      v
PostgreSQL database
```

Example - when someone opens the Teachers page:

1. The browser loads `teachers.html`, `style.css` and `js/app.js`.
2. JavaScript calls `api("GET", "/api/teachers?search=rahim")`.
3. In Go, `main.go` sends this request to the `getTeachers` function in `public.go`.
4. `getTeachers` runs `SELECT ... FROM teachers WHERE name ILIKE $1`.
5. PostgreSQL returns the rows, Go turns them into JSON and sends them back.
6. JavaScript makes the teacher cards from that JSON.

The Go server also serves the HTML/CSS/JS files, so everything runs on one address (localhost:8080).

## 6. Pages

| Page | What it shows |
|---|---|
| Home (`index.html`) | Hero section, quick links, introduction, headmaster's message, school in numbers with a chart, latest notices, recent events, teachers, sports & activity highlights, student achievements, alumni, facilities, contact, footer with visitor counter |
| About | Introduction, motto, history, important years, mission, vision, philosophy, campus, facilities, achievements, notable alumni, photo gallery |
| Teachers | Teacher cards, search by name, filter by subject, details popup |
| Administration | Organisation structure, headmaster and assistant, office staff, managing committee |
| Sports | Sports events with photos and dates, filter by category, sports facilities, sports achievements |
| Activities | Debate, science fair, cultural, national days, tours, filter by category, achievements |
| Admission | Admission info, who can apply, process, documents, dates, FAQ, contact, online inquiry form |
| Notices | Search, category filter, important notices on top, click to read details, PDF download |
| Login | One page with Student / Teacher / Admin tabs |
| Admin / Teacher / Student panels | `admin.html`, `teacher.html`, `student.html` |

## 7. Database Design

The tables are in `database/schema.sql`. The test data is in `database/seed.sql`.

```mermaid
erDiagram
    students ||--o{ results : "has"
    exams ||--o{ results : "has"
    students ||--o{ achievements : "has"
    students {
        int id PK
        text student_code UK
        text name
        int class
        text section
        int roll
        int session
        text father_name
        text mother_name
        text address
        text blood_group
        text comments
    }
    exams {
        int id PK
        text name
        int year
        bool published
    }
    results {
        int id PK
        int student_id FK
        int exam_id FK
        text subject
        int class
        int marks
    }
    achievements {
        int id PK
        int student_id FK
        text title
        text category
        int year
    }
    subjects {
        int id PK
        int class
        text name
    }
    teachers {
        int id PK
        text name
        text designation
        text subject
        text username UK
        text password_hash
    }
```

The other tables do not need relations: `school_info`, `admins`, `staff`, `notices`, `events`,
`alumni`, `gallery`, `admissions`, `visits`, `sessions`.

### Table list

| Table | What it stores |
|---|---|
| school_info | One row with name, address, history, mission, headmaster's message etc. |
| admins | Admin username and password hash |
| teachers | Teacher info + login username and password hash |
| staff | Headmaster, office staff, managing committee |
| students | Student details + login password hash |
| subjects | Subjects of each class |
| exams | Exam name, year, and if the result is published |
| results | Marks of one student in one subject in one exam |
| achievements | Prizes of students |
| notices | Notice board |
| events | Sports events and co-curricular activities (`type` column tells which) |
| alumni | Former students |
| gallery | Photos for the About page |
| admissions | Admission inquiry forms |
| visits | One row per visit (visitor counter) |
| sessions | Who is logged in |

### Some decisions we made

- **Results keep the class.** A student in Class 7 now was in Class 6 last year. Each result row
  saves the class at that time, so old results still show "Class 6".
- **UNIQUE (student_id, exam_id, subject)** - a student cannot have two marks for the same subject in
  the same exam. When a teacher saves again, we update the old mark (`ON CONFLICT ... DO UPDATE`).
- **UNIQUE (session, class, section, roll)** - two students cannot have the same roll in one section.
- **ON DELETE CASCADE** - if a student is deleted, their results and achievements are deleted too.
- **CHECK (marks BETWEEN 0 AND 100)** - the database itself refuses wrong marks.
- Sports and activities are in one `events` table because they have the same columns.

### Test data

- 160 students: 20 in every class from 3 to 10 (Section A: roll 1-10, Section B: roll 1-10)
- 4 exams: Half-Yearly 2025, Annual 2025, Half-Yearly 2026 (published) and Annual 2026 (not published,
  so teachers can try entering marks)
- 3,300 result rows with random marks
- 10 teachers, 7 staff, 6 notices, 9 events, 7 alumni, 8 gallery photos

## 8. Backend (Go)

All Go files are in one package (`package main`) inside `backend/`:

| File | What is inside |
|---|---|
| main.go | Starts the server and lists every URL (route) |
| database.go | Connects to PostgreSQL, creates tables on first run, creates the admin |
| auth.go | Login, logout, sessions, `only()` function that protects pages, change password |
| public.go | APIs for the public pages, admission form, visitor counter |
| admin.go | Admin APIs (add / edit / delete), school info, admissions, file upload |
| teacher.go | Student records, exams, marks entry, CSV upload |
| student.go | Student profile and results (GPA, grade, position) |
| helpers.go | Small helper functions (JSON, grade calculation, .env file) |

### Main API list

| Method | URL | Who | What it does |
|---|---|---|---|
| GET | /api/school | everyone | School information |
| GET | /api/teachers?search=&subject= | everyone | Teacher list |
| GET | /api/notices?search=&category= | everyone | Notices |
| GET | /api/events?type=sports | everyone | Sports or activities |
| GET | /api/staff, /api/alumni, /api/gallery, /api/achievements | everyone | Lists for public pages |
| GET | /api/stats | everyone | Numbers for the homepage chart |
| POST | /api/admissions | everyone | Admission form |
| POST | /api/visit | everyone | Visitor counter |
| POST | /api/login | everyone | Login (role = admin / teacher / student) |
| POST | /api/logout | logged in | Logout |
| PUT | /api/password | logged in | Change own password |
| GET/POST/PUT/DELETE | /api/admin/{table} | admin | Teachers, staff, notices, events, alumni, gallery |
| GET/PUT/DELETE | /api/admin/admissions | admin | Applications |
| PUT | /api/admin/school | admin | Edit school info |
| GET/POST/PUT/DELETE | /api/teacher/students | teacher | Student records |
| GET/POST | /api/teacher/marks | teacher | Mark sheet / save marks |
| POST | /api/teacher/marks/upload | teacher | Upload marks from CSV |
| GET/POST/PUT | /api/teacher/exams | teacher | Exams and publishing |
| GET | /api/student/profile, /api/student/results | student | Own details and results |
| POST | /api/upload | admin, teacher | Upload image or PDF |

### Grade system (Bangladesh)

| Marks | Grade | Point |
|---|---|---|
| 80-100 | A+ | 5.00 |
| 70-79 | A | 4.00 |
| 60-69 | A- | 3.50 |
| 50-59 | B | 3.00 |
| 40-49 | C | 2.00 |
| 33-39 | D | 1.00 |
| 0-32 | F | 0.00 |

GPA = average of the grade points. If a student fails (F) in any subject, the GPA is 0.
This is done in the `grade()` and `gpa()` functions in `helpers.go`.

**Position** = number of students in the same class and section who got more total marks, plus 1.

## 9. How Login Works

1. The login form sends role, username and password to `POST /api/login`.
2. Go finds the user in the correct table (`admins`, `teachers` or `students`).
3. bcrypt checks the password against the saved hash.
4. If it is correct, Go makes a random token, saves it in the `sessions` table and sends it to the
   browser as a cookie.
5. For every protected request, the `only("teacher", ...)` function reads the cookie, finds the session
   and checks the role. If the role is wrong it returns 401.

A student's id always comes from their session, not from the URL, so a student can never open another
student's result.

## 10. Security

| Problem | What we did |
|---|---|
| Stolen passwords | Passwords are saved as bcrypt hashes |
| SQL injection | Every value goes into the query as `$1, $2...`. In the admin panel, table and column names come from a fixed list in `admin.go` |
| Someone using another person's login | Random session token in an HttpOnly cookie (JavaScript cannot read it), expires after 12 hours |
| Cross-site requests | Cookie uses `SameSite=Strict` |
| Wrong data | Form is checked in JavaScript and again in Go; database has CHECK and UNIQUE rules |
| Harmful HTML in text | The `safe()` function in `app.js` escapes text before showing it |
| Bad uploads | Only JPG, PNG and PDF, max 5 MB, file type is checked from the file content |

## 11. Visitor Counter

When any public page opens, `app.js` calls `POST /api/visit`. Go checks for a cookie named `visited`.
If there is no cookie, it adds a row to the `visits` table and sets the cookie for 30 minutes. So
refreshing the page does not increase the count. The total is `SELECT COUNT(*) FROM visits`, so it is
saved even if the server restarts.

## 12. Uploading Marks from Excel

1. Make a sheet with three columns: `student_code`, `subject`, `marks`.
2. Save it as CSV. Example:
   ```
   student_code,subject,marks
   S202607A05,Bangla,78
   S202607A05,English,65
   ```
3. Teacher panel → Enter Marks → choose the exam → Upload CSV.

All rows are saved inside one database transaction. If one row is wrong, nothing is saved and the
teacher sees which line has the problem.

## 13. Testing

We tested by hand in Chrome (desktop and mobile size) and with curl:

| Test | Result |
|---|---|
| All 8 public pages load with data from the database | OK |
| Teacher search and subject filter | OK |
| Notice search, category filter, important notices on top | OK |
| Admission form: wrong phone number is refused, correct form is saved | OK |
| Visitor counter: refresh does not count, new browser counts | OK |
| Login for all three roles, wrong password refused | OK |
| Student cannot open teacher or admin APIs (401) | OK |
| Admin: add / edit / delete teacher, notice, event, alumni, gallery | OK |
| Admin: change admission status, edit school info, upload image/PDF | OK |
| Teacher: add / edit / delete student, duplicate roll refused | OK |
| Teacher: enter marks, marks over 100 refused, CSV upload | OK |
| Teacher: publish / unpublish exam, student sees result only after publishing | OK |
| Student: profile, results, previous results, GPA chart, achievements | OK |

## 14. School Information Sources

We used only public information. Things we could not confirm are marked "Not confirmed yet" or
"test data" and the admin can change them.

| Information | Source |
|---|---|
| Name, address, opening date 6 Jan 1940, history 1936-1946, facilities, notable alumni | Wikipedia - "Saint Joseph's High School, Khulna" |
| 75th anniversary in December 2015 | AsiaNews article (19 Dec 2015) |
| Listed as a Catholic school on Ahsan Ahmed Road | UCA News Catholic directory, Diocese of Khulna |

Not found online: official logo, motto, phone number, email, official Facebook page, current teacher
list. The logo and pictures on the site are simple drawings we made, not real photos of the school.

## 15. Problems We Faced

- Finding correct information - many search results were about St. Joseph School in Dhaka.
- The founder's name is different in two sources, so we wrote "Catholic missionaries".
- Showing previous results correctly after a student moves to a new class (solved by saving the class
  in every result row).
- Making the marks entry fast for teachers (solved with the mark sheet grid and CSV upload).

## 16. Future Improvements

- Bangla language version
- SMS to guardians when results are published
- Class routine and attendance
- Printable mark sheet in PDF
- Online fee payment
