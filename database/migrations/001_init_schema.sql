-- 001_init_schema.sql
-- Core schema for the St. Joseph's High School website.
-- Applied automatically by the Go backend (database/migrate.go) inside a transaction.

-- ---------------------------------------------------------------
-- Shared trigger: keep updated_at current on every UPDATE
-- ---------------------------------------------------------------
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ---------------------------------------------------------------
-- 1. admins + sessions
-- ---------------------------------------------------------------
CREATE TABLE admins (
    id             SERIAL PRIMARY KEY,
    username       VARCHAR(50)  NOT NULL UNIQUE,
    full_name      VARCHAR(120) NOT NULL DEFAULT '',
    password_hash  TEXT         NOT NULL,                 -- bcrypt hash, never plaintext
    role           VARCHAR(20)  NOT NULL DEFAULT 'editor'
                   CHECK (role IN ('superadmin', 'editor')),
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    last_login_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE admin_sessions (
    id          BIGSERIAL PRIMARY KEY,
    admin_id    INTEGER     NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    token_hash  CHAR(64)    NOT NULL UNIQUE,               -- SHA-256 of the cookie token
    ip_hash     CHAR(64)    NOT NULL DEFAULT '',
    user_agent  VARCHAR(300) NOT NULL DEFAULT '',
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_admin_sessions_admin   ON admin_sessions(admin_id);
CREATE INDEX idx_admin_sessions_expires ON admin_sessions(expires_at);

-- ---------------------------------------------------------------
-- 2. school_information (single row, id = 1)
-- ---------------------------------------------------------------
CREATE TABLE school_information (
    id                     SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name                   VARCHAR(150) NOT NULL,
    name_bn                VARCHAR(150) NOT NULL DEFAULT '',
    motto                  VARCHAR(200) NOT NULL DEFAULT '',
    established_year       SMALLINT,
    address                VARCHAR(300) NOT NULL DEFAULT '',
    phone                  VARCHAR(50)  NOT NULL DEFAULT '',
    email                  VARCHAR(120) NOT NULL DEFAULT '',
    website_url            VARCHAR(300) NOT NULL DEFAULT '',
    facebook_url           VARCHAR(300) NOT NULL DEFAULT '',
    youtube_url            VARCHAR(300) NOT NULL DEFAULT '',
    map_embed_url          VARCHAR(600) NOT NULL DEFAULT '',
    logo_url               VARCHAR(300) NOT NULL DEFAULT '',
    hero_image_url         VARCHAR(300) NOT NULL DEFAULT '',
    welcome_title          VARCHAR(200) NOT NULL DEFAULT '',
    intro                  TEXT NOT NULL DEFAULT '',
    history                TEXT NOT NULL DEFAULT '',
    milestones             TEXT NOT NULL DEFAULT '',   -- "Year :: Event" per line
    mission                TEXT NOT NULL DEFAULT '',
    vision                 TEXT NOT NULL DEFAULT '',
    philosophy             TEXT NOT NULL DEFAULT '',
    campus_info            TEXT NOT NULL DEFAULT '',
    academic_environment   TEXT NOT NULL DEFAULT '',
    notable_alumni         TEXT NOT NULL DEFAULT '',
    principal_name         VARCHAR(120) NOT NULL DEFAULT '',
    principal_title        VARCHAR(120) NOT NULL DEFAULT '',
    principal_photo_url    VARCHAR(300) NOT NULL DEFAULT '',
    principal_message      TEXT NOT NULL DEFAULT '',
    admission_open         BOOLEAN NOT NULL DEFAULT FALSE,
    admission_intro        TEXT NOT NULL DEFAULT '',
    admission_eligibility  TEXT NOT NULL DEFAULT '',   -- one item per line
    admission_classes      TEXT NOT NULL DEFAULT '',   -- one class per line
    admission_procedure    TEXT NOT NULL DEFAULT '',   -- one step per line
    admission_documents    TEXT NOT NULL DEFAULT '',   -- one document per line
    admission_dates        TEXT NOT NULL DEFAULT '',   -- "Label :: value" per line
    admission_faqs         TEXT NOT NULL DEFAULT '',   -- "Question :: Answer" per line
    disclaimer             TEXT NOT NULL DEFAULT '',
    updated_by             INTEGER REFERENCES admins(id) ON DELETE SET NULL,
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ---------------------------------------------------------------
-- 3. teachers
-- ---------------------------------------------------------------
CREATE TABLE teachers (
    id             SERIAL PRIMARY KEY,
    full_name      VARCHAR(120) NOT NULL,
    designation    VARCHAR(80)  NOT NULL,
    subject        VARCHAR(80)  NOT NULL DEFAULT '',
    qualification  VARCHAR(200) NOT NULL DEFAULT '',
    bio            TEXT         NOT NULL DEFAULT '',
    photo_url      VARCHAR(300) NOT NULL DEFAULT '',
    joined_year    SMALLINT CHECK (joined_year IS NULL OR joined_year BETWEEN 1940 AND 2100),
    display_order  INTEGER      NOT NULL DEFAULT 100,
    is_featured    BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    is_demo        BOOLEAN      NOT NULL DEFAULT FALSE,   -- TRUE = sample data, not a real person
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_teachers_subject     ON teachers(subject);
CREATE INDEX idx_teachers_designation ON teachers(designation);
CREATE INDEX idx_teachers_name_lower  ON teachers(LOWER(full_name));

-- ---------------------------------------------------------------
-- 4. administration (self-referencing for org structure)
-- ---------------------------------------------------------------
CREATE TABLE administration (
    id             SERIAL PRIMARY KEY,
    full_name      VARCHAR(120) NOT NULL,
    designation    VARCHAR(120) NOT NULL,
    category       VARCHAR(30)  NOT NULL
                   CHECK (category IN ('head', 'assistant_head', 'officer', 'office_staff', 'committee')),
    description    TEXT         NOT NULL DEFAULT '',
    photo_url      VARCHAR(300) NOT NULL DEFAULT '',
    reports_to_id  INTEGER REFERENCES administration(id) ON DELETE SET NULL,
    display_order  INTEGER      NOT NULL DEFAULT 100,
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    is_demo        BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_administration_category ON administration(category, display_order);

-- ---------------------------------------------------------------
-- 5. notices
-- ---------------------------------------------------------------
CREATE TABLE notices (
    id               SERIAL PRIMARY KEY,
    title            VARCHAR(200) NOT NULL,
    category         VARCHAR(20)  NOT NULL
                     CHECK (category IN ('academic', 'examination', 'admission', 'events', 'holidays', 'general')),
    description      TEXT         NOT NULL DEFAULT '',
    attachment_url   VARCHAR(300) NOT NULL DEFAULT '',
    attachment_name  VARCHAR(200) NOT NULL DEFAULT '',
    is_pinned        BOOLEAN      NOT NULL DEFAULT FALSE,
    is_important     BOOLEAN      NOT NULL DEFAULT FALSE,
    status           VARCHAR(10)  NOT NULL DEFAULT 'published'
                     CHECK (status IN ('draft', 'published')),
    publish_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),   -- future value = scheduled
    created_by       INTEGER REFERENCES admins(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notices_public   ON notices(status, publish_at DESC);
CREATE INDEX idx_notices_category ON notices(category);

-- ---------------------------------------------------------------
-- 6. activities (co-curricular)
-- ---------------------------------------------------------------
CREATE TABLE activities (
    id               SERIAL PRIMARY KEY,
    title            VARCHAR(200) NOT NULL,
    category         VARCHAR(20)  NOT NULL
                     CHECK (category IN ('debate', 'science_fair', 'cultural', 'art', 'quiz',
                                         'tour', 'literary', 'national_day', 'scouts', 'other')),
    description      TEXT         NOT NULL DEFAULT '',
    event_date       DATE,
    venue            VARCHAR(200) NOT NULL DEFAULT '',
    cover_image_url  VARCHAR(300) NOT NULL DEFAULT '',
    is_featured      BOOLEAN      NOT NULL DEFAULT FALSE,
    is_demo          BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by       INTEGER REFERENCES admins(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_activities_category ON activities(category);
CREATE INDEX idx_activities_date     ON activities(event_date DESC);

-- ---------------------------------------------------------------
-- 7. sports_events
-- ---------------------------------------------------------------
CREATE TABLE sports_events (
    id               SERIAL PRIMARY KEY,
    title            VARCHAR(200) NOT NULL,
    sport            VARCHAR(20)  NOT NULL
                     CHECK (sport IN ('cricket', 'football', 'volleyball', 'badminton',
                                      'athletics', 'chess', 'table_tennis', 'annual_sports', 'other')),
    description      TEXT         NOT NULL DEFAULT '',
    event_date       DATE,
    venue            VARCHAR(200) NOT NULL DEFAULT '',
    result           VARCHAR(300) NOT NULL DEFAULT '',
    cover_image_url  VARCHAR(300) NOT NULL DEFAULT '',
    is_featured      BOOLEAN      NOT NULL DEFAULT FALSE,
    is_demo          BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by       INTEGER REFERENCES admins(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_sports_sport ON sports_events(sport);
CREATE INDEX idx_sports_date  ON sports_events(event_date DESC);

-- ---------------------------------------------------------------
-- 8. achievements (students) — optionally linked to an event
-- ---------------------------------------------------------------
CREATE TABLE achievements (
    id               SERIAL PRIMARY KEY,
    title            VARCHAR(200) NOT NULL,
    student_name     VARCHAR(120) NOT NULL DEFAULT '',
    class_name       VARCHAR(40)  NOT NULL DEFAULT '',
    category         VARCHAR(20)  NOT NULL
                     CHECK (category IN ('academic', 'olympiad', 'sports', 'co_curricular')),
    year             SMALLINT CHECK (year IS NULL OR year BETWEEN 1940 AND 2100),
    description      TEXT         NOT NULL DEFAULT '',
    sports_event_id  INTEGER REFERENCES sports_events(id) ON DELETE SET NULL,
    activity_id      INTEGER REFERENCES activities(id)    ON DELETE SET NULL,
    is_featured      BOOLEAN      NOT NULL DEFAULT FALSE,
    is_demo          BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_achievements_category ON achievements(category, year DESC);

-- ---------------------------------------------------------------
-- 9. facilities
-- ---------------------------------------------------------------
CREATE TABLE facilities (
    id             SERIAL PRIMARY KEY,
    title          VARCHAR(120) NOT NULL UNIQUE,
    description    TEXT         NOT NULL DEFAULT '',
    image_url      VARCHAR(300) NOT NULL DEFAULT '',
    display_order  INTEGER      NOT NULL DEFAULT 100,
    is_verified    BOOLEAN      NOT NULL DEFAULT FALSE,  -- TRUE when confirmed by a public source
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ---------------------------------------------------------------
-- 10. gallery — image may belong to an activity OR a sports event
-- ---------------------------------------------------------------
CREATE TABLE gallery (
    id                SERIAL PRIMARY KEY,
    title             VARCHAR(200) NOT NULL DEFAULT '',
    image_url         VARCHAR(300) NOT NULL,
    category          VARCHAR(20)  NOT NULL DEFAULT 'general'
                      CHECK (category IN ('campus', 'facility', 'event', 'sports', 'activity', 'general')),
    activity_id       INTEGER REFERENCES activities(id)    ON DELETE CASCADE,
    sports_event_id   INTEGER REFERENCES sports_events(id) ON DELETE CASCADE,
    source_url        VARCHAR(300) NOT NULL DEFAULT '',
    reuse_authorized  BOOLEAN      NOT NULL DEFAULT FALSE,
    display_order     INTEGER      NOT NULL DEFAULT 100,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT gallery_single_parent CHECK (activity_id IS NULL OR sports_event_id IS NULL),
    CONSTRAINT gallery_unique_image  UNIQUE (image_url)                 -- avoid duplicate images
);
CREATE INDEX idx_gallery_activity ON gallery(activity_id);
CREATE INDEX idx_gallery_sports   ON gallery(sports_event_id);
CREATE INDEX idx_gallery_category ON gallery(category);

-- ---------------------------------------------------------------
-- 11. admission_applications
-- ---------------------------------------------------------------
CREATE TABLE admission_applications (
    id                    SERIAL PRIMARY KEY,
    reference_no          VARCHAR(20)  NOT NULL UNIQUE,
    applicant_name        VARCHAR(120) NOT NULL,
    class_applying        VARCHAR(40)  NOT NULL,
    guardian_name         VARCHAR(120) NOT NULL,
    guardian_phone        VARCHAR(20)  NOT NULL,
    email                 VARCHAR(120) NOT NULL DEFAULT '',
    previous_institution  VARCHAR(200) NOT NULL DEFAULT '',
    message               TEXT         NOT NULL DEFAULT '',
    status                VARCHAR(12)  NOT NULL DEFAULT 'pending'
                          CHECK (status IN ('pending', 'reviewing', 'accepted', 'rejected', 'waitlisted')),
    admin_note            TEXT         NOT NULL DEFAULT '',
    reviewed_by           INTEGER REFERENCES admins(id) ON DELETE SET NULL,
    reviewed_at           TIMESTAMPTZ,
    ip_hash               CHAR(64)     NOT NULL DEFAULT '',
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_admissions_status  ON admission_applications(status, created_at DESC);

-- ---------------------------------------------------------------
-- 12. visitors — one row per visitor *session*
-- ---------------------------------------------------------------
CREATE TABLE visitors (
    id            BIGSERIAL PRIMARY KEY,
    visitor_key   UUID        NOT NULL,          -- long-lived cookie (1 year)
    session_key   UUID        NOT NULL UNIQUE,   -- short-lived cookie (30 min sliding)
    ip_hash       CHAR(64)    NOT NULL DEFAULT '',
    user_agent    VARCHAR(300) NOT NULL DEFAULT '',
    landing_path  VARCHAR(200) NOT NULL DEFAULT '/',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_visitors_visitor ON visitors(visitor_key);
CREATE INDEX idx_visitors_created ON visitors(created_at);

-- ---------------------------------------------------------------
-- updated_at triggers
-- ---------------------------------------------------------------
CREATE TRIGGER trg_admins_updated         BEFORE UPDATE ON admins                 FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_school_updated         BEFORE UPDATE ON school_information     FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_teachers_updated       BEFORE UPDATE ON teachers               FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_administration_updated BEFORE UPDATE ON administration         FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_notices_updated        BEFORE UPDATE ON notices                FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_activities_updated     BEFORE UPDATE ON activities             FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_sports_updated         BEFORE UPDATE ON sports_events          FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_achievements_updated   BEFORE UPDATE ON achievements           FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_facilities_updated     BEFORE UPDATE ON facilities             FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_gallery_updated        BEFORE UPDATE ON gallery                FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_admissions_updated     BEFORE UPDATE ON admission_applications FOR EACH ROW EXECUTE FUNCTION set_updated_at();
