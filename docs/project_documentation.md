# Project Documentation — St. Joseph's High School, Khulna Website

*2nd-year CSE academic project · HTML/CSS/Vanilla JS + Go + PostgreSQL*

---

## 1. Project introduction

A database-driven website for St. Joseph's High School, Ahsan Ahmad Road, Khulna (founded 1940). Visitors can read about the school, browse teachers and administration, follow sports and co-curricular activities, read the notice board and submit admission inquiries. Administrators manage everything through a secure dashboard. All dynamic content lives in PostgreSQL and is served by a REST API written in Go.

> This is a student project and is not the official school website. Unverifiable information (teachers, students, events) is filled with demo data flagged `is_demo` and shown with a "Demo" badge.

## 2. Problem statement

Many schools publish notices on paper or on social media only, where they are easy to miss and hard to search. Admission information is scattered, inquiries arrive by phone, and there is no single public record of the school's history, staff and achievements. The school needs a site that staff without programming skills can keep up to date.

## 3. Objectives

1. Publish accurate information about the school in one place.
2. Give the office a searchable digital notice board with PDF attachments, pinning and scheduling.
3. Accept online admission inquiries and track their review status.
4. Let administrators manage all content (CRUD) without editing code.
5. Demonstrate a clean three-tier architecture with REST APIs, authentication and a normalised relational database.

## 4. Functional requirements

| ID | Requirement |
|---|---|
| FR1 | Show homepage with hero, welcome, headteacher message, notices, events, featured teachers, highlights, achievements, facilities, contact and visitor counter |
| FR2 | Visitor counter stored in PostgreSQL, counted per 30-minute session, not per refresh |
| FR3 | Teacher directory with search by name and filters by subject/designation, plus profile view |
| FR4 | Sports and co-curricular pages with category filters, event details and photo galleries |
| FR5 | Admission page with content from the database and a validated inquiry form |
| FR6 | Notice board with search, category filter, pagination, detail page, PDF attachment, pinned & important notices, scheduled publishing |
| FR7 | About page with history, milestones, mission/vision, facilities, achievements, gallery |
| FR8 | Administration page with grouped staff and an org chart |
| FR9 | Admin login/logout; dashboard with statistics |
| FR10 | CRUD for teachers, administration, notices, sports, activities, achievements, facilities, gallery, school information |
| FR11 | Review admission applications and update their status |
| FR12 | Upload images and PDFs |
| FR13 | Superadmin manages other admin accounts; editors cannot |
| FR14 | Three login types (student, teacher, admin) from one login page, each with its own session cookie |
| FR15 | Teachers create/edit/delete student records (name, class, section, roll, session, parents, address, blood group, comments, photo) |
| FR16 | Teachers enter subject-wise marks in a grid or upload them as CSV; download a CSV template; publish/unpublish exams |
| FR17 | Students view their profile, published subject-wise results, GPA, position, previous results and achievements, with charts |
| FR18 | Admin manages teacher login accounts and alumni; homepage shows alumni and school statistics |

## 5. Non-functional requirements

- **Security:** bcrypt passwords, HttpOnly/SameSite sessions, CSRF header, parameterized SQL, upload type sniffing, CSP and security headers, rate limiting.
- **Performance:** connection pooling, indexes on filter/sort columns, server-side pagination.
- **Usability & accessibility:** responsive (desktop → phone), keyboard-navigable, skip link, ARIA labels, visible focus, readable contrast.
- **Maintainability:** layered Go backend; content tables share one validated generic repository; migrations versioned in SQL files.
- **Portability:** one `docker compose up` starts PostgreSQL and the app.
- **Honesty:** no fabricated facts presented as real; demo data is labelled.

## 6. System architecture

```mermaid
flowchart LR
    B["Browser<br/>HTML + CSS + Vanilla JS"] -- "fetch() JSON over HTTP" --> G
    subgraph G["Go server (net/http)"]
      direction TB
      MW["Middleware<br/>logging · recover · security headers · CORS · rate limit · auth"] --> R["Routes (ServeMux)"]
      R --> H["Handlers"] --> S["Services<br/>validation · business rules"] --> RP["Repositories<br/>parameterized SQL"]
      R --> ST["Static file server<br/>/ and /uploads"]
    end
    RP -- "database/sql + pgx<br/>connection pool" --> P[("PostgreSQL 16")]
    ST --> FS[("frontend/ & uploads/")]
```

Layer responsibilities:

| Layer | Folder | Responsibility |
|---|---|---|
| Config | `backend/config` | Environment variables / `.env` |
| Database | `backend/database` | Pool, retry, migrations runner |
| Models | `backend/models` | Structs and the field whitelist for content tables |
| Repositories | `backend/repositories` | All SQL, nothing else |
| Services | `backend/services` | Validation, auth, scheduling, visitor logic |
| Handlers | `backend/handlers` | Decode request → call service → JSON response |
| Middleware | `backend/middleware` | Cross-cutting concerns |
| Routes | `backend/routes` | URL → handler map, static files |

## 7. Use-case diagram

```mermaid
flowchart LR
    V(("Visitor /<br/>Guardian"))
    ST(("Student"))
    T(("Teacher"))
    E(("Editor"))
    SA(("Superadmin"))
    subgraph Website
      UC1[View pages & school info]
      UC2[Search teachers / notices]
      UC3[View events & galleries]
      UC4[Submit admission inquiry]
      UC5[Be counted as visitor]
    end
    subgraph Dashboard
      UC6[Log in / log out]
      UC7[Manage content CRUD]
      UC8[Publish / pin / schedule notices]
      UC9[Upload images & PDFs]
      UC10[Review applications]
      UC11[Edit school information]
      UC12[Manage admin users]
      UC13[Delete applications]
    end
    subgraph Portals
      UC14[View own profile & results]
      UC15[Manage student records]
      UC16[Enter / upload marks]
      UC17[Publish exam results]
      UC18[Manage teacher logins & alumni]
    end
    V --> UC1 & UC2 & UC3 & UC4 & UC5
    ST --> UC14
    T --> UC15 & UC16 & UC17
    SA --> UC18
    E --> UC6 & UC7 & UC8 & UC9 & UC10 & UC11
    SA --> UC6 & UC7 & UC8 & UC9 & UC10 & UC11 & UC12 & UC13
```

## 8. ER diagram

See [`ER_diagram.md`](ER_diagram.md).

## 9. Database schema

Defined in `database/migrations/001_init_schema.sql` (12 tables + `schema_migrations`):
`admins`, `admin_sessions`, `school_information`, `teachers`, `administration`, `notices`, `activities`, `sports_events`, `achievements`, `facilities`, `gallery`, `admission_applications`, `visitors`.

Key design points:
- Every table has a surrogate primary key, `created_at` and `updated_at` (kept current by a shared trigger).
- Unique constraints: `admins.username`, `admin_sessions.token_hash`, `admission_applications.reference_no`, `gallery.image_url` (no duplicate images), `facilities.title`, `visitors.session_key`.
- CHECK constraints enforce enums, year ranges, the single-row school table and "a gallery photo belongs to at most one event".
- Indexes match the queries: notice listing `(status, publish_at DESC)`, filters on category/sport/subject, `LOWER(full_name)`, visitor `created_at`.
- Migrations are applied by the Go server at start-up, each inside a transaction, and recorded in `schema_migrations` so they never run twice. Demo data lives separately in `database/seed/` and only loads when `SEED_DEMO_DATA=true`.

## 10. API documentation

See [`API_documentation.md`](API_documentation.md).

## 11. Frontend / backend integration

1. The Go server serves the `frontend/` folder as static files **and** the API under `/api`, so the browser talks to one origin (no CORS needed).
2. Each page loads `api.js` (fetch wrapper), `main.js` (header/footer/helpers), `visitor.js` (counter) and its own page script.
3. Page scripts call the API, e.g. `API.get("/teachers", {subject: "Physics"})` → `GET /api/teachers?subject=Physics`.
4. The handler parses query parameters, the repository runs `SELECT … WHERE subject = $1 …`, rows are encoded as JSON.
5. JavaScript builds HTML from the JSON. Every value is passed through `SJ.esc()` (HTML-escaping) and URLs through `SJ.safeUrl()` before insertion, preventing XSS.
6. The admin dashboard reads `/api/admin/schema` and generates forms from the same field definitions the backend uses to validate — one source of truth.

### How HTML, CSS, JavaScript, Go and PostgreSQL communicate

```mermaid
sequenceDiagram
    participant U as User
    participant H as HTML/CSS (browser)
    participant J as JavaScript
    participant G as Go API
    participant P as PostgreSQL
    U->>H: opens notices.html
    H->>J: loads notices.js
    J->>G: GET /api/notices?category=examination
    G->>P: SELECT … WHERE status='published' AND publish_at<=NOW() AND category=$1
    P-->>G: rows
    G-->>J: 200 JSON {items, total}
    J->>H: renders <li> elements styled by style.css
    U->>J: submits admission form
    J->>J: client-side validation
    J->>G: POST /api/admissions (JSON)
    G->>G: server-side validation
    G->>P: INSERT … VALUES ($1,$2,…)
    G-->>J: 201 {reference_no}
```

- **HTML** gives structure (sections, forms, empty containers with ids).
- **CSS** gives the look (`style.css`), layouts for each screen size (`responsive.css`), and the dashboard theme (`admin.css`).
- **JavaScript** only handles interaction and talks to the API — it never touches the database.
- **Go** owns all business rules, validation, authentication and SQL.
- **PostgreSQL** is the single source of truth for every piece of dynamic content.

## 12. Security implementation

| Threat | Mitigation | Where |
|---|---|---|
| Students seeing others' data | Student endpoints take the student id from the session only, never from the URL; teacher/admin APIs reject student cookies | `RequireStudent` |
| Role confusion | Separate cookies and middleware per role (`sj_admin`, `sj_teacher`, `sj_student`); tested that each role gets 401 on the others' APIs | `middleware` |
| Password theft | bcrypt (cost 12); plaintext never stored or logged | `services/auth_service.go` |
| Session theft | 256-bit random token; only its SHA-256 stored; cookie `HttpOnly`, `SameSite=Strict`, `Secure` (prod); 12 h expiry; hourly cleanup; logout deletes row; password change revokes all | `auth_service.go`, `handlers/admin.go` |
| CSRF | SameSite=Strict + mandatory `X-Requested-With` header on state-changing admin requests | `middleware.RequireAdmin` |
| SQL injection | Every value is a `$n` parameter; table/column names come from a static whitelist; LIKE wildcards escaped | `repositories/*` |
| Brute force / spam | Login 10 per 15 min per IP; admission 10/h per IP + 5/h stored; honeypot field | `middleware.RateLimiter`, `services` |
| XSS | Output escaping in JS; CSP `script-src 'self'`; URL scheme whitelist (`javascript:` rejected server-side and client-side) | `main.js`, `middleware`, `utils.IsSafeURL` |
| Malicious uploads | Type detected from bytes, SVG/HTML refused, random names, size limit, sandbox CSP on `/uploads`, no directory listing | `handlers/upload.go`, `routes.go` |
| Privilege escalation | Roles `superadmin` / `editor`; user management & application deletion superadmin-only; cannot delete/disable yourself | `RequireSuperAdmin` |
| Information leakage | Generic 500 messages; detailed errors only in server log; `Cache-Control: no-store` on API; IPs stored only as hashes | `utils.WriteError` |
| Clickjacking | `X-Frame-Options: DENY`, `frame-ancestors 'none'` | `SecurityHeaders` |

## 13. Testing report

Environment: Go 1.24, PostgreSQL 16, Chrome (headless) at 1366 px and 390 px widths.

| Area | Test | Result |
|---|---|---|
| Database | All migrations + seed applied to an empty database; re-start applies nothing twice | Pass |
| API | `tests/api_test.sh` — 86 automated checks (auth for 3 roles, CRUD, validation, uploads, notices, admissions, roles, visitor counter, student records, marks grid + CSV import, publish/unpublish, cross-role access) | 86/86 pass |
| Seed data | 160 students (20 per class 3–10), 320 enrollments, 3,300 results, unique names | Pass |
| Visitor counter | Refresh with same cookies → not counted; new browser → counted; counts survive server restart | Pass |
| Security | No-cookie → 401; missing CSRF header → 403; editor → 403 on admin users; SVG upload → 415; `javascript:` URL → 422; SQL-injection-style search returns 200 with no effect | Pass |
| Frontend | All 9 public pages load with no JavaScript errors (desktop + mobile) | Pass |
| Admin UI | Log in, open every section, create teacher and notice through the forms | Pass |
| Portals | Student login → profile, charts, results; teacher login → overview charts, student view, marks saved from the grid | Pass |
| Responsive | Navigation collapses to a menu ≤ 960 px; grids collapse to one column ≤ 600 px | Pass |

Run the API tests yourself:

```bash
ADMIN_PASSWORD=your_admin_password bash tests/api_test.sh http://localhost:8080
```

Known limitations: GPA for an exam is calculated from the subjects entered so far (enter all subjects before publishing); rate limiting is in-memory (resets on restart, per instance); uploaded files are not deleted when their record is deleted; Google Fonts need internet (system fonts are used otherwise).

## 14. Installation instructions

See the [README](../README.md#getting-started) — Docker (recommended) or manual Go + PostgreSQL.

## 15. Future improvements

- Bangla/English language toggle.
- Email/SMS notification to guardians when an application status changes.
- Online result publication and class routines.
- Image resizing/thumbnails on upload, and cleanup of orphaned files.
- Full-text search (PostgreSQL `tsvector`) across notices.
- Audit log of admin actions.
- Two-factor authentication for administrators.
- CI pipeline (GitHub Actions) running `go vet`, the API test script and an HTML validator.

---

## Appendix — phase reports

| Phase | Completed | Main files | Problems / notes |
|---|---|---|---|
| 1 Research | Searched Wikipedia, AsiaNews, UCA News directory, teachers.gov.bd, Bangla sources | `research/school_data.md`, `sources.md` | Founder conflict (Paoletti vs Bianchi); many results are about St. Joseph Dhaka |
| 2 Missing info | Listed every unverified item and how to fill it | `research/missing_information.md` | No logo, motto, phone, email, official site or reusable photos found |
| 3 UI/UX | 8 pages + notice detail + admin; navy/red heritage palette, serif headings | `frontend/*.html`, `css/` | Original SVG illustrations used instead of unlicensed photos |
| 4 Database | 12 tables, FKs, checks, indexes, triggers; ER diagram | `database/migrations`, `docs/ER_diagram.md` | Single-row settings table chosen over key-value store |
| 5 Backend | Layered Go API, 70+ routes | `backend/` | Generic whitelisted repository avoids 7× duplicated CRUD code |
| 6–7 Frontend + integration | Fetch-based rendering, search/filter via API | `frontend/js/` | Shared renderers moved into `components.js` |
| 8 Admin | Schema-driven forms, uploads, notices, applications, users | `admin/`, `js/admin.js` | — |
| 9 Testing | 54 API checks + browser checks | `tests/api_test.sh` | Fixed hero sentence splitting at "St." and a mobile nav border |
| 11 Portals (v2) | Students, enrollments, subjects, exams, results, teacher accounts, alumni; 3 logins; charts; CSV marks | migration 003, seed 002, `handlers/portal.go`, `student/`, `teacher/`, `login.html` | Kept enrollments separate from students so previous results keep their class |
| 10 Docs & deploy | Docker, README, this document, GitHub guide | root files, `docs/` | `go.sum` is generated by `go mod tidy` on first build |
