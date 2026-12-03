-- St. Joseph's High School website - database tables
-- The Go server runs this file automatically the first time it starts.

-- Basic information about the school (only one row)
CREATE TABLE school_info (
    id               INT PRIMARY KEY DEFAULT 1,
    name             TEXT NOT NULL,
    address          TEXT,
    phone            TEXT,
    email            TEXT,
    established      INT,
    motto            TEXT,
    facebook         TEXT,
    about            TEXT,
    history          TEXT,
    mission          TEXT,
    vision           TEXT,
    philosophy       TEXT,
    campus_info      TEXT,
    principal_name   TEXT,
    principal_message TEXT,
    admission_info   TEXT
);

-- Admin accounts (login for the admin panel)
CREATE TABLE admins (
    id            SERIAL PRIMARY KEY,
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL
);

-- Teachers. A teacher can also log in with username + password.
CREATE TABLE teachers (
    id            SERIAL PRIMARY KEY,
    name          TEXT NOT NULL,
    designation   TEXT NOT NULL,
    subject       TEXT,
    qualification TEXT,
    photo         TEXT,
    username      TEXT UNIQUE,
    password_hash TEXT DEFAULT ''
);

-- Administration people (headmaster, office staff, committee)
CREATE TABLE staff (
    id          SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    designation TEXT NOT NULL,
    category    TEXT NOT NULL,      -- 'head', 'office' or 'committee'
    description TEXT
);

-- Students. student_code is the ID they use to log in (example: S202607A05)
CREATE TABLE students (
    id            SERIAL PRIMARY KEY,
    student_code  TEXT UNIQUE NOT NULL,
    name          TEXT NOT NULL,
    class         INT NOT NULL CHECK (class BETWEEN 1 AND 10),
    section       TEXT NOT NULL,
    roll          INT NOT NULL,
    session       INT NOT NULL,
    father_name   TEXT,
    mother_name   TEXT,
    address       TEXT,
    blood_group   TEXT,
    phone         TEXT,
    comments      TEXT,
    password_hash TEXT DEFAULT '',
    UNIQUE (session, class, section, roll)
);

-- Subjects taught in each class
CREATE TABLE subjects (
    id    SERIAL PRIMARY KEY,
    class INT NOT NULL,
    name  TEXT NOT NULL,
    UNIQUE (class, name)
);

-- Exams (for example "Half-Yearly Examination 2026")
CREATE TABLE exams (
    id        SERIAL PRIMARY KEY,
    name      TEXT NOT NULL,
    year      INT NOT NULL,
    published BOOLEAN DEFAULT FALSE   -- students see results only when published
);

-- Marks of one student, in one subject, in one exam.
-- "class" keeps the class the student was in at that time, so old results still make sense.
CREATE TABLE results (
    id         SERIAL PRIMARY KEY,
    student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    exam_id    INT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    subject    TEXT NOT NULL,
    class      INT NOT NULL,
    marks      INT NOT NULL CHECK (marks BETWEEN 0 AND 100),
    UNIQUE (student_id, exam_id, subject)
);

-- Student achievements (prizes, olympiads, sports...)
CREATE TABLE achievements (
    id          SERIAL PRIMARY KEY,
    student_id  INT REFERENCES students(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    category    TEXT,            -- academic, sports, olympiad, cultural
    year        INT
);

-- Notice board
CREATE TABLE notices (
    id           SERIAL PRIMARY KEY,
    title        TEXT NOT NULL,
    category     TEXT NOT NULL,
    description  TEXT,
    pdf          TEXT,
    important    BOOLEAN DEFAULT FALSE,
    created_at   TIMESTAMP DEFAULT NOW()
);

-- Sports events and co-curricular activities in one table
CREATE TABLE events (
    id          SERIAL PRIMARY KEY,
    type        TEXT NOT NULL CHECK (type IN ('sports', 'activity')),
    title       TEXT NOT NULL,
    category    TEXT,            -- cricket, football, debate, science fair...
    description TEXT,
    event_date  DATE,
    image       TEXT
);

-- Photo gallery (About page)
CREATE TABLE gallery (
    id    SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    image TEXT NOT NULL
);

-- Former students shown on the homepage
CREATE TABLE alumni (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    batch      INT,
    profession TEXT,
    quote      TEXT
);

-- Admission inquiry form submissions
CREATE TABLE admissions (
    id              SERIAL PRIMARY KEY,
    applicant_name  TEXT NOT NULL,
    class           TEXT NOT NULL,
    guardian_name   TEXT NOT NULL,
    guardian_phone  TEXT NOT NULL,
    email           TEXT,
    previous_school TEXT,
    message         TEXT,
    status          TEXT DEFAULT 'pending',
    created_at      TIMESTAMP DEFAULT NOW()
);

-- One row for every new visit (used by the visitor counter)
CREATE TABLE visits (
    id         SERIAL PRIMARY KEY,
    visited_at TIMESTAMP DEFAULT NOW()
);

-- Login sessions for admins, teachers and students
CREATE TABLE sessions (
    token      TEXT PRIMARY KEY,
    role       TEXT NOT NULL,     -- 'admin', 'teacher' or 'student'
    user_id    INT NOT NULL,
    expires_at TIMESTAMP NOT NULL
);
