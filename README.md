# St. Joseph's High School, Khulna · Student Management System

A school website with a built-in **Student Management System**, made for CSE Project 250.

- **Frontend:** HTML, CSS, JavaScript (no framework)
- **Backend:** Go (standard library `net/http`)
- **Database:** SQLite (one file, created automatically, nothing to install)

> Student project, not the official school website. All students, parents, teachers, marks,
> phone numbers and emails are made-up demo data.

![Home page](screenshots/1-home.jpg)

| Student list | Student profile and marksheet |
|---|---|
| ![Students](screenshots/5-students.jpg) | ![Profile](screenshots/6-student-profile.jpg) |

| Student login | Student portal |
|---|---|
| ![Student login](screenshots/8-student-login.jpg) | ![Student portal](screenshots/9-student-portal.jpg) |

More screenshots are in the [`screenshots/`](screenshots) folder.

## How to run

You only need **Go 1.24 or newer** ([download](https://go.dev/dl/)).

```bash
cd backend
go run .
```

Then open **http://localhost:8080** in your browser.

The first time it runs, the server creates `backend/data/school.db`, makes the tables from
`database/schema.sql` and loads the demo data from `database/seed.sql`.
To start again with fresh demo data, stop the server, delete the `backend/data` folder and run it again.

**Logins** (click **Login** at the top right of the home page):

| Who | ID | Password |
|---|---|---|
| Student | roll number, e.g. `090201` | the same roll number, e.g. `090201` (students can change it after logging in) |
| Teacher / admin | `admin` | `admin123` |

With Docker instead: `docker compose up --build`, then open http://localhost:8080

> Open the site through the Go server (http://localhost:8080). If you open `index.html` with
> Live Server or by double-clicking it, the pages load but no data appears, because the data
> comes from the Go backend.

## What's on the website

**Home page** (`index.html`)
- Hero with the school picture in the background, latest notices and live numbers
- **About Us**, **Academics** (classes 3–10, subjects, grading system), **Teachers**,
  **Admission** (steps, dates and an enquiry form), **Notice** board (with category filter) and **Contact** (form)
- **Check result:** type a roll number (for example `090103`) to see the marksheets of previous exams
- **Visitor counter** in the footer (each browser is counted once a day)

**Student portal** (`login.html` → `student.html`)
- Every student logs in with their roll number. The first password is the roll number too
- Shows the student's own details (parents, blood group, date of birth, phone, address)
- Marksheets of every previous exam with grade, GPA and class position, plus a GPA progress bar
- Change password (at least 6 characters), print the marksheet

**Student Management System for teachers** (`login.html` → `dashboard.html`)
- Overview: number of students, average GPA, pass rate, GPA chart per class, grade distribution and blood groups
- Students: filter by class and section, search by name, roll, parent name or blood group
- Student profile: father's and mother's name, blood group, date of birth, phone, address,
  and the marksheet, grade, GPA and class position of each previous exam
- Add, edit and delete students, edit marks (grades update while you type), print a marksheet
- Post and delete notices, and read admission enquiries and contact messages sent from the home page

## Demo data

- **80 students:** 10 in every class from 3 to 10 (5 in section 01, 5 in section 02)
- Each student has a name, class, roll, father's name, mother's name, blood group, date of birth, religion, phone and address
- **Two previous exams** with full marksheets: First Term Examination (April 2026) and Half-Yearly Examination (June 2026)
- 8 teachers and 6 notices

### Roll number format

The roll number is **class code + section code + roll in the section**:

| Roll number | Class | Section | Roll |
|---|---|---|---|
| `030104` | 03 | 01 | 04 |
| `090203` | 09 | 02 | 03 |
| `100105` | 10 | 01 | 05 |

### Subjects (100 marks each)

| Classes | Subjects |
|---|---|
| 3 – 5 | Bangla, English, Mathematics, Science, Bangladesh & Global Studies, Religion & Moral Education |
| 6 – 8 | the same as above, plus ICT |
| 9 – 10 | Bangla, English, Mathematics, Physics, Chemistry, Biology, ICT, Religion & Moral Education |

### Grading (Bangladesh system)

| Marks | 80–100 | 70–79 | 60–69 | 50–59 | 40–49 | 33–39 | 0–32 |
|---|---|---|---|---|---|---|---|
| Grade | A+ | A | A- | B | C | D | F |
| Point | 5.00 | 4.00 | 3.50 | 3.00 | 2.00 | 1.00 | 0.00 |

GPA is the average of the subject points. One F in any subject makes the GPA 0.00.
Class position is ranked by GPA, then by total marks.

## The school photo

The background now shows a drawn picture of a school building
(`frontend/images/school-illustration.svg`). To use a real photo, save it as
**`frontend/images/school.jpg`**. The home page, the About section and the login page pick it up
automatically, with no code changes. A wide photo (at least 1920 × 1080) looks best.

## Folders

```
frontend/               the website
  index.html            home page
  login.html            login page (student tab and teacher tab)
  student.html          student portal
  dashboard.html        Student Management System
  css/style.css         colours, fonts and layout for all pages
  css/dashboard.css     extra styles for the dashboard
  css/student.css       extra styles for the student portal
  js/common.js          shared code: API calls, grades, marksheet, popups
  js/home.js            home page
  js/dashboard.js       management system
  js/student.js         student portal
  images/               crest (logo), school picture
backend/                the Go server
  main.go               starts the server and lists every route
  database.go           opens SQLite and runs the .sql files
  results.go            grades, GPA, pass/fail and class position
  handlers.go           all the API handlers
  auth.go               admin login (hashed password + session cookie)
  student_auth.go       student login, student portal data, change password
  helpers.go            JSON helpers, .env reader, grade table
database/
  schema.sql            all the tables
  seed.sql              demo data: 80 students, marks, teachers, notices
screenshots/            pictures of the website
```

## Database tables

| Table | What it stores |
|---|---|
| `students` | roll, name, class, section, class roll, gender, date of birth, religion, father, mother, blood group, phone, address, password hash |
| `exams` | exam name and when it was held |
| `marks` | marks of one student in one subject of one exam |
| `teachers` | name, designation, subject, qualification |
| `notices` | title, details, category, date, important or not |
| `admissions` | admission enquiries from the home page |
| `messages` | contact form messages |
| `sessions` | logged-in admins |
| `student_sessions` | logged-in students |
| `settings` | visitor count and the admin password hash |

## API

| Method | URL | Who |
|---|---|---|
| GET | `/api/overview` | anyone |
| POST | `/api/visitors` | anyone (counts the visit, returns the total) |
| GET | `/api/teachers`, `/api/notices` | anyone |
| GET | `/api/results/{roll}` | anyone (marks only, no private details) |
| POST | `/api/admissions`, `/api/messages` | anyone |
| POST | `/api/login`, `/api/logout` · GET `/api/me` | anyone |
| POST | `/api/student/login`, `/api/student/logout` | anyone |
| GET | `/api/student/me` | logged-in student (only their own data) |
| POST | `/api/student/password` | logged-in student |
| GET | `/api/dashboard`, `/api/exams`, `/api/inbox` | admin |
| GET / POST | `/api/students?class=&section=&q=` | admin |
| GET / PUT / DELETE | `/api/students/{roll}` | admin |
| PUT | `/api/students/{roll}/marks` | admin |
| POST / DELETE | `/api/notices`, `/api/notices/{id}` | admin |

**Passwords** are never saved as plain text: the server saves a salted PBKDF2-SHA256 hash.
After login the browser gets a random session token in a cookie (8 hours).
