# St. Joseph's High School, Khulna · Student Management System

A school website with a built-in **Student Management System**, made for CSE Project 250.

- **Frontend:** HTML, CSS, JavaScript (no framework)
- **Backend:** Go (standard library `net/http`)
- **Database:** SQLite (one file, created automatically, nothing to install)

> Student project, not the official school website. All students, parents, teachers, marks,
> phone numbers and emails are made-up demo data.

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

> **After `git pull`, restart the server** (Ctrl+C, then `go run .` again). Go does not reload new
> code by itself, so new features such as the student login won't work until you restart it.
>
> If an old copy is still running in the background, the new one starts on the next free port
> (8081, 8082 ...). The terminal shows the address to open. To stop the old copy, restart the
> computer, or on Windows run `taskkill /F /IM sjhs.exe`.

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
- **Community chat:** anyone can post a message that everyone can read, and the admin replies under it. Messages with rude words are blocked (see below)
  (from the dashboard, or right on the home page while logged in as admin)
- **Message the admin:** a private message with your email. When the admin replies, the reply is emailed to you
- **Dark theme** on every page (button at the top of the home page, saved in the browser)

**Student portal** (`login.html` → `student.html`)
- Every student logs in with their roll number. The first password is the roll number too
- Shows the student's own details (parents, blood group, date of birth, phone, address)
- **Class routine:** the weekly timetable of their class and section (Sunday to Thursday, 6 periods and tiffin),
  with today's classes and teachers shown on top
- Marksheets of every previous exam with grade, GPA and class position, plus a GPA progress bar
- Change password (at least 6 characters), print the marksheet

**Student Management System for teachers** (`login.html` → `dashboard.html`)
- Overview: number of students, average GPA, pass rate, GPA chart per class, grade distribution and blood groups
- Students: filter by class and section, search by name, roll, parent name or blood group
- Student profile: father's and mother's name, blood group, date of birth, phone, address,
  and the marksheet, grade, GPA and class position of each previous exam
- Add, edit and delete students, edit marks (grades update while you type), print a marksheet
- Post and delete notices, and read admission enquiries and contact messages sent from the home page
- Reply to contact messages (the reply is emailed to the sender), and reply to or delete chat messages

## Email replies (optional)

Replies to "Message the admin" are sent by email through any SMTP server. Add these to `.env`
(see `.env.example`). For Gmail, turn on 2-step verification and make an **app password**:

```
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=yourname@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=yourname@gmail.com
```

Without these, replies are still saved and shown in the dashboard, they just aren't emailed.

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

## Blocked words in the chat

A chat message (or name) that uses any of these words is not posted, and the sender sees "Your message was not sent because it uses a word that is not allowed". Whole words only, any letter case, so "war" is blocked but "award" and "forward" are fine.

- **English:** war, wars, fat, fatty, fatso, pig, pigs, piggy, stupid, stupids, idiot, idiots, fool, fools, dumb, moron, rascal, rascals, raskle, raskel, rascle, donkey, ugly, loser, shut up, shutup, hate, kill
- **Bangla in English letters:** bolod, bolad, boldo, gadha, gaadha, gadhar, pagol, paagol, chagol, chagal, shuor, shuyor, shuwor, suor, kutta, kuttar, haramjada, haramzada, haramjadi, beyadob, beadob, fokinni, fokir
- **Bangla:** বলদ, গাধা, পাগল, ছাগল, শুয়োর, শুওর, কুত্তা, হারামজাদা, হারামজাদি, বেয়াদব, মোটা, যুদ্ধ

To add or remove a word, edit the list in `backend/badwords.go`.

## Pictures

- `frontend/images/school.jpg`: the school photo behind the home page, the About section and the login page
- `frontend/images/logo.jpg`: the school logo in the header and footer
- `frontend/images/favicon.png`: the small logo in the browser tab
- `frontend/images/gallery/`: photos from the school's own events and campus for the home page gallery. To add or change one, save it here and edit the captions in the Gallery part of `frontend/index.html`

To change a picture, replace the file and keep the same name.

## Folders

```
frontend/               the website
  index.html            home page
  login.html            login page (student tab and teacher tab)
  student.html          student portal
  dashboard.html        Student Management System
  css/home.css          classic look of the home page (index.html)
  css/style.css         colours, fonts and layout for the login, dashboard and student pages
  css/dashboard.css     extra styles for the dashboard
  css/student.css       extra styles for the student portal
  css/classic.css       maroon + gold home page look for the login, student and dashboard pages, class routine
  js/common.js          shared code: API calls, grades, marksheet, popups
  js/theme.js           light / dark theme button (every page)
  js/home.js            home page
  js/dashboard.js       management system
  js/student.js         student portal
  images/               school logo and photo, gallery/ photos
backend/                the Go server
  main.go               starts the server and lists every route
  database.go           opens SQLite and runs the .sql files
  results.go            grades, GPA, pass/fail and class position
  handlers.go           all the API handlers
  auth.go               admin login (hashed password + session cookie)
  student_auth.go       student login, student portal data, change password
  helpers.go            JSON helpers, .env reader, grade table
  chat.go               public chat and admin replies
  badwords.go           words that are blocked in the chat
  mail.go               sends reply emails (SMTP)
  routine.go            weekly class routine for each class and section
database/
  schema.sql            all the tables
  seed.sql              demo data: 80 students, marks, teachers, notices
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
| `messages` | contact form messages and the admin's reply |
| `chat` | public chat messages on the home page and the admin's reply |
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
| GET / POST | `/api/chat` | anyone (read the chat, post a message) |
| POST | `/api/login`, `/api/logout` · GET `/api/me` | anyone |
| POST | `/api/student/login`, `/api/student/logout` | anyone |
| GET | `/api/student/me` | logged-in student (only their own data) |
| POST | `/api/student/password` | logged-in student |
| GET | `/api/dashboard`, `/api/exams`, `/api/inbox` | admin |
| GET / POST | `/api/students?class=&section=&q=` | admin |
| GET / PUT / DELETE | `/api/students/{roll}` | admin |
| PUT | `/api/students/{roll}/marks` | admin |
| POST / DELETE | `/api/notices`, `/api/notices/{id}` | admin |
| POST | `/api/messages/{id}/reply` | admin (saves the reply and emails it) |
| POST / DELETE | `/api/chat/{id}/reply`, `/api/chat/{id}` | admin |

**Passwords** are never saved as plain text: the server saves a salted PBKDF2-SHA256 hash.
After login the browser gets a random session token in a cookie (8 hours).
