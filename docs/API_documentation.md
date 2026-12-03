# REST API Documentation

Base URL: `http://localhost:8080/api` · All bodies are JSON (`Content-Type: application/json`) unless noted.

**Errors** always look like:

```json
{ "error": "Please correct the highlighted fields.", "fields": { "guardian_phone": "Enter a valid Bangladeshi mobile number..." } }
```

| Status | Meaning |
|---|---|
| 200 / 201 / 204 | OK / created / deleted (no body) |
| 400 | malformed request, invalid id, invalid filter, bad foreign key |
| 401 | not logged in or session expired |
| 403 | logged in but not allowed (role) or missing CSRF header |
| 404 | not found (also for unpublished/inactive items on public endpoints) |
| 409 | unique value already exists |
| 415 | upload type not allowed |
| 422 | validation failed (`fields` lists each problem) |
| 429 | rate limit hit |

**List responses** share one shape: `{ "items": [...], "total": 42, "page": 1, "limit": 20 }`.
Common query parameters: `page`, `limit` (max 200), `q` (text search).

---

## Public endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/health` | `{status, database, time}` — 503 if PostgreSQL is down |
| GET | `/school` | School information (name, history, milestones, admission text …) |
| GET | `/visitors` | `{total_visits, unique_visitors, today, last_30_days}` |
| POST | `/visitors/track` | Body `{"path":"/"}` (optional). Counts a visit only if no live session cookie; sets `sj_vid` (1 year) + `sj_vs` (30 min) cookies. Returns stats + `counted` |
| GET | `/notices` | Published notices with `publish_at <= now`. Filters: `q`, `category`, `pinned=true|false`. Sorted pinned first, newest first |
| GET | `/notices/{id}` | One published notice (404 if draft/scheduled) |
| GET | `/teachers` | Active teachers. Filters: `q` (name/subject/designation), `subject`, `designation`, `is_featured`, `is_demo` |
| GET | `/teachers/{id}` | Teacher profile |
| GET | `/administration` | Filters: `category` (`head`, `assistant_head`, `officer`, `office_staff`, `committee`) |
| GET | `/activities` | Filters: `q`, `category`, `is_featured` |
| GET | `/activities/{id}` | Activity + `gallery` array |
| GET | `/sports` | Filters: `q`, `sport`, `is_featured` |
| GET | `/sports/{id}` | Sports event + `gallery` array |
| GET | `/achievements` | Filters: `category` (`academic`, `olympiad`, `sports`, `co_curricular`), `sports_event_id`, `activity_id` |
| GET | `/facilities` | Facilities |
| GET | `/gallery` | Filters: `category`, `activity_id`, `sports_event_id` |
| GET | `/stats` | Aggregate numbers only: students per class (current session), teachers, alumni |
| GET | `/alumni` | Alumni. Filters: `is_featured`, `is_demo` |
| POST | `/admissions` | Submit an admission inquiry (rate-limited: 10/hour per IP, 5/hour stored per IP) |

### POST /admissions

```json
{
  "applicant_name": "Rahim Uddin",
  "class_applying": "Class 6",
  "guardian_name": "Karim Uddin",
  "guardian_phone": "01712345678",
  "email": "karim@example.com",
  "previous_institution": "ABC Primary School",
  "message": "Optional"
}
```
→ `201 {"reference_no": "SJ-2026-4F2A9C", "message": "Thank you..."}`

Rules: names 3–120 chars; phone must be a Bangladeshi mobile (`01[3-9]XXXXXXXX`, optional `+88`); email optional but valid; message ≤ 2000.

---

## Admin authentication

| Method | Path | Description |
|---|---|---|
| POST | `/admin/login` | `{"username","password"}` → sets HttpOnly `sj_admin` cookie. Rate-limited 10 / 15 min / IP |
| POST | `/admin/logout` | Deletes the session row and clears the cookie |
| GET | `/admin/me` | Current admin |
| PUT | `/admin/me/password` | `{"current_password","new_password"}` — revokes all sessions |

All `/admin/*` routes below require the session cookie. **Every non-GET admin request must also send `X-Requested-With: fetch`** (CSRF protection; `js/api.js` does this automatically).

## Admin endpoints

| Method | Path | Role | Description |
|---|---|---|---|
| GET | `/admin/dashboard` | any | Counts, visitor stats, 14-day visits, 5 recent applications |
| GET | `/admin/schema` | any | Field definitions used to build dashboard forms |
| PUT | `/admin/school` | any | Replace school information (all fields) |
| POST | `/admin/uploads` | any | `multipart/form-data`: `file`, optional `kind=image|pdf` → `{url, name, content_type, size}`. JPEG/PNG/GIF/WebP/PDF only, detected from file bytes; max `MAX_UPLOAD_MB` |
| GET/POST | `/admin/{resource}` | any | List (includes inactive) / create |
| GET/PUT/DELETE | `/admin/{resource}/{id}` | any | Read / replace / delete |
| GET/POST | `/admin/notices` | any | List all (drafts, scheduled) / create |
| GET/PUT/DELETE | `/admin/notices/{id}` | any | Read / replace / delete |
| PATCH | `/admin/notices/{id}/pin` | any | `{"is_pinned": true}` |
| GET | `/admin/admissions` | any | Filters: `status`, `q` (name, phone, reference) |
| GET | `/admin/admissions/{id}` | any | One application |
| PATCH | `/admin/admissions/{id}` | any | `{"status":"accepted","admin_note":"..."}` — records reviewer + time |
| DELETE | `/admin/admissions/{id}` | superadmin | Delete application |
| GET/POST | `/admin/admins` | superadmin | List / create (`username`, `full_name`, `password`, `role`) |
| PATCH | `/admin/admins/{id}` | superadmin | `{"is_active": false}` |
| DELETE | `/admin/admins/{id}` | superadmin | Delete (not yourself) |

`{resource}` is one of: `teachers`, `administration`, `activities`, `sports`, `achievements`, `facilities`, `gallery`.
Their fields are listed in `backend/models/resources.go` (and returned by `/admin/schema`).

### Example: create a teacher

```bash
curl -b cookies.txt -H "X-Requested-With: fetch" -H "Content-Type: application/json" \
  -X POST http://localhost:8080/api/admin/teachers \
  -d '{"full_name":"Mrs. A. Rahman","designation":"Assistant Teacher","subject":"English","is_active":true}'
```

### Example: notice with a scheduled publish time

```json
{
  "title": "Annual Examination Routine",
  "category": "examination",
  "description": "Details…",
  "attachment_url": "/uploads/2026/12/3f9c….pdf",
  "attachment_name": "routine.pdf",
  "is_pinned": true,
  "is_important": true,
  "status": "published",
  "publish_at": "2026-12-20T09:00"
}
```
`publish_at` accepts RFC 3339 or `YYYY-MM-DDTHH:MM` (interpreted as Bangladesh time, UTC+6). Empty = now.

---

## Student portal (`sj_student` cookie)

The student id always comes from the session — a student can never request another student's data.

| Method | Path | Description |
|---|---|---|
| POST | `/student/login` | `{"student_code":"S202607A05","password":"…"}` (code is case-insensitive). Rate-limited |
| POST | `/student/logout` | End session |
| GET | `/student/me` | `{student, achievements, session}` — profile, class/section/roll, parents, address, blood group, comments |
| GET | `/student/results` | Published exams only, newest first. Each: total, GPA, letter grade, section position/size, and `subjects[]` with marks, grade, grade point, class average & highest |
| PUT | `/student/me/password` | `{"current_password","new_password"}` |

## Teacher portal (`sj_teacher` cookie, `X-Requested-With: fetch` on changes)

| Method | Path | Description |
|---|---|---|
| POST | `/teacher/login` · `/teacher/logout` | `{"username","password"}` |
| GET | `/teacher/me` · PUT `/teacher/me/password` | Account |
| GET | `/teacher/meta` | Current session, exams, subjects per class, sections, blood groups, exam terms |
| GET | `/teacher/overview?exam_id=` | Per-class average GPA, pass rate, GPA-5 count; students per class |
| GET | `/teacher/students?class=&section=&q=&session=&page=` | Student list with latest GPA |
| POST | `/teacher/students` | Create student + enrollment (see fields below); returns generated `student_code` |
| GET | `/teacher/students/{id}` | `{student, results (incl. unpublished), achievements}` |
| PUT | `/teacher/students/{id}` | Update details + enrollment for `session_year` (upsert) |
| DELETE | `/teacher/students/{id}` | Deletes student, enrollments, results (cascade), sessions |
| PUT | `/teacher/students/{id}/password` | `{"password"}` — set/reset login password |
| POST | `/teacher/achievements` · DELETE `/teacher/achievements/{id}` | `{"student_id","title","category","year","description"}` |
| POST | `/teacher/exams` | `{"session_year","term","name","exam_date"}` |
| PATCH | `/teacher/exams/{id}` | `{"is_published": true}` |
| GET | `/teacher/marksheet?exam_id=&class=&section=` | Students × subjects grid with existing marks |
| PUT | `/teacher/results` | `{"exam_id", "entries":[{"student_id","subject_id","marks"}]}` — `marks: null` removes. All-or-nothing transaction |
| POST | `/teacher/results/import` | multipart: `file` (CSV `student_code,subject_code,marks`), `exam_id` |
| GET | `/teacher/results/template?exam_id=&class=&section=` | Download CSV with current marks |
| POST | `/teacher/uploads` | Upload a student photo (same rules as admin uploads) |

Student fields: `full_name`*, `class_level`* (1–12), `section`* (A–D), `roll`* (1–300), `session_year`, `gender`, `date_of_birth`, `father_name`, `mother_name`, `guardian_phone`, `address`, `blood_group` (A+ … O-), `photo_url`, `comments`, `is_active`, `password` (create only).

Grades (Bangladesh scale, computed by PostgreSQL generated columns): 80+ A+ (5.0), 70 A (4.0), 60 A- (3.5), 50 B (3.0), 40 C (2.0), 33 D (1.0), below 33 F (0). GPA = average grade point; any F → GPA 0.00.

## Admin: teacher logins

| Method | Path | Description |
|---|---|---|
| GET/POST | `/admin/teacher-accounts` | List / create `{"teacher_id","username","password"}` |
| PATCH | `/admin/teacher-accounts/{id}` | `{"is_active": false}` and/or `{"password": "…"}` (reset signs the teacher out) |
| DELETE | `/admin/teacher-accounts/{id}` | Remove login (teacher profile stays) |

`alumni` is also available through the generic admin content endpoints (`/admin/alumni`).
