-- St. Joseph's High School website - database tables
-- The Go server runs this file automatically the first time it starts.

-- Admin accounts
CREATE TABLE admins (
    id            SERIAL PRIMARY KEY,
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL
);

-- Teachers shown on the Teachers page
CREATE TABLE teachers (
    id            SERIAL PRIMARY KEY,
    name          TEXT NOT NULL,
    designation   TEXT NOT NULL,
    subject       TEXT NOT NULL,
    qualification TEXT DEFAULT ''
);

-- Co-curricular activities (clubs, sports, cultural programmes)
CREATE TABLE activities (
    id          SERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    category    TEXT NOT NULL,
    description TEXT DEFAULT '',
    schedule    TEXT DEFAULT ''      -- for example "Every Thursday, 2 pm"
);

-- Notice board
CREATE TABLE notices (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    body       TEXT DEFAULT '',
    important  BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Students. student_id is the ID they type on the login page (example: 2026001)
CREATE TABLE students (
    id            SERIAL PRIMARY KEY,
    student_id    TEXT UNIQUE NOT NULL,
    name          TEXT NOT NULL,
    class         INT NOT NULL CHECK (class BETWEEN 1 AND 10),
    section       TEXT NOT NULL,
    roll          INT NOT NULL,
    guardian      TEXT DEFAULT '',
    phone         TEXT DEFAULT '',
    password_hash TEXT DEFAULT ''
);

-- Marks of one student, in one subject, in one exam
CREATE TABLE results (
    id         SERIAL PRIMARY KEY,
    student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    exam       TEXT NOT NULL,        -- for example "Half Yearly 2026"
    subject    TEXT NOT NULL,
    marks      INT NOT NULL CHECK (marks BETWEEN 0 AND 100),
    UNIQUE (student_id, exam, subject)
);

-- Login sessions. The token is saved in a cookie in the browser.
CREATE TABLE sessions (
    token      TEXT PRIMARY KEY,
    role       TEXT NOT NULL,        -- 'admin' or 'student'
    user_id    INT NOT NULL,
    expires_at TIMESTAMP NOT NULL
);
