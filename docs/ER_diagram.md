# ER Diagram

GitHub renders the Mermaid diagram below automatically. (To export a PNG, paste it into https://mermaid.live.)

```mermaid
erDiagram
    admins ||--o{ admin_sessions : "has"
    admins |o--o{ notices : "created_by"
    admins |o--o{ activities : "created_by"
    admins |o--o{ sports_events : "created_by"
    admins |o--o{ admission_applications : "reviewed_by"
    admins |o--o| school_information : "updated_by"
    administration |o--o{ administration : "reports_to"
    activities |o--o{ gallery : "photos"
    sports_events |o--o{ gallery : "photos"
    activities |o--o{ achievements : "linked"
    students ||--o{ enrollments : "per session"
    enrollments ||--o{ results : "earns"
    exams ||--o{ results : "for"
    subjects ||--o{ results : "in"
    subjects ||--o{ class_subjects : "taught in"
    teachers ||--o| teacher_accounts : "login"
    teacher_accounts |o--o{ results : "entered_by"
    teacher_accounts |o--o{ portal_sessions : "has"
    students |o--o{ portal_sessions : "has"
    students |o--o{ achievements : "earned"
    sports_events |o--o{ achievements : "linked"

    admins {
        int id PK
        varchar username UK
        varchar full_name
        text password_hash "bcrypt"
        varchar role "superadmin | editor"
        bool is_active
        timestamptz last_login_at
    }
    admin_sessions {
        bigint id PK
        int admin_id FK
        char token_hash UK "SHA-256"
        timestamptz expires_at
    }
    school_information {
        smallint id PK "always 1"
        varchar name
        varchar motto
        smallint established_year
        text history
        text milestones
        text principal_message
        text admission_fields "intro, eligibility, procedure..."
        int updated_by FK
    }
    teachers {
        int id PK
        varchar full_name
        varchar designation
        varchar subject
        varchar qualification
        text bio
        varchar photo_url
        bool is_featured
        bool is_active
        bool is_demo
    }
    administration {
        int id PK
        varchar full_name
        varchar designation
        varchar category "head | assistant_head | officer | office_staff | committee"
        int reports_to_id FK
        bool is_demo
    }
    notices {
        int id PK
        varchar title
        varchar category
        text description
        varchar attachment_url "PDF"
        bool is_pinned
        bool is_important
        varchar status "draft | published"
        timestamptz publish_at "future = scheduled"
        int created_by FK
    }
    activities {
        int id PK
        varchar title
        varchar category
        date event_date
        varchar cover_image_url
        bool is_demo
    }
    sports_events {
        int id PK
        varchar title
        varchar sport
        date event_date
        varchar result
        bool is_demo
    }
    achievements {
        int id PK
        varchar title
        varchar student_name
        varchar category
        smallint year
        int sports_event_id FK
        int activity_id FK
        bool is_demo
    }
    facilities {
        int id PK
        varchar title UK
        text description
        bool is_verified
    }
    gallery {
        int id PK
        varchar image_url UK
        varchar category
        int activity_id FK
        int sports_event_id FK
        bool reuse_authorized
    }
    admission_applications {
        int id PK
        varchar reference_no UK
        varchar applicant_name
        varchar class_applying
        varchar guardian_name
        varchar guardian_phone
        varchar status
        int reviewed_by FK
        char ip_hash
    }
    students {
        int id PK
        varchar student_code UK "login ID"
        varchar full_name
        varchar father_name
        varchar mother_name
        varchar address
        varchar blood_group
        text comments
        text password_hash
    }
    enrollments {
        int id PK
        int student_id FK
        smallint session_year
        smallint class_level
        char section
        smallint roll
    }
    subjects {
        int id PK
        varchar code UK
        varchar name UK
    }
    class_subjects {
        smallint class_level PK
        int subject_id PK
        smallint full_marks
    }
    exams {
        int id PK
        smallint session_year
        varchar term
        bool is_published
    }
    results {
        int id PK
        int enrollment_id FK
        int exam_id FK
        int subject_id FK
        numeric marks
        varchar grade "generated"
        numeric grade_point "generated"
        int entered_by FK
    }
    teacher_accounts {
        int id PK
        int teacher_id FK
        varchar username UK
        text password_hash
    }
    portal_sessions {
        bigint id PK
        int teacher_account_id FK
        int student_id FK
        char token_hash UK
    }
    alumni {
        int id PK
        varchar full_name
        smallint batch_year
        varchar profession
        bool is_demo
    }
    visitors {
        bigint id PK
        uuid visitor_key "1-year cookie"
        uuid session_key UK "30-min cookie"
        char ip_hash
        timestamptz created_at
    }
```

## Relationship notes

| Relationship | Type | On delete |
|---|---|---|
| admin_sessions.admin_id → admins | many-to-one | CASCADE (sessions die with the admin) |
| notices / activities / sports_events .created_by → admins | many-to-one, optional | SET NULL (content survives) |
| admission_applications.reviewed_by → admins | many-to-one, optional | SET NULL |
| administration.reports_to_id → administration | self-reference (org chart) | SET NULL |
| gallery.activity_id / sports_event_id | many-to-one, optional; CHECK allows at most one parent | CASCADE (photos removed with event) |
| achievements.activity_id / sports_event_id | many-to-one, optional | SET NULL |

| enrollments.student_id → students | many-to-one; UNIQUE(student, session) and UNIQUE(session, class, section, roll) | CASCADE |
| results → enrollments / exams | many-to-one; UNIQUE(enrollment, exam, subject) | CASCADE |
| results.subject_id → subjects | many-to-one | RESTRICT (cannot delete a subject that has marks) |
| teacher_accounts.teacher_id → teachers | one-to-one (UNIQUE) | CASCADE |
| portal_sessions → teacher_accounts / students | exactly one owner (CHECK) | CASCADE |
| achievements.student_id → students | many-to-one, optional | SET NULL |

**Why enrollments?** A student's class, section and roll change every year. Storing them per session keeps previous results attached to the class they were earned in (e.g. a Class 7 student's 2025 results show "Class 6"). `exam_summaries` is a view that computes total, GPA and section position with a window function.

## Normalisation

- Each table describes one entity; no repeating groups (event photos live in `gallery`, not as a list column) → **1NF**.
- Every non-key column depends on the whole single-column primary key → **2NF**.
- No transitive dependencies: e.g. a reviewer's name is not copied into applications, it is joined from `admins` → **3NF**.
- `school_information` is intentionally a single-row table (CHECK id = 1) for site-wide settings.
- Enumerated values (categories, statuses) are enforced with CHECK constraints; with a fixed, small set this is simpler than lookup tables and still guarantees integrity.
