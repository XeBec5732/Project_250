-- 002_demo_students.sql
-- DEMO / TEST DATA ONLY: 160 fictional students (20 per class, Classes 3–10,
-- sections A and B), their 2025 and 2026 enrollments, exams and subject-wise
-- results, demo teacher login accounts and demo alumni.
-- Every name, address and mark is generated — none belongs to a real student.
-- Passwords are set by the Go server at start-up (see main.go → demo passwords).

SELECT setseed(0.2026);   -- deterministic "random" marks

-- ---------- students ----------
-- Names are drawn per community (Muslim / Hindu / Christian) so that first names,
-- surnames and parents' names stay consistent within a family.
WITH community(c, boys, girls, fathers, mothers, surnames) AS (VALUES
  (0,
   ARRAY['Arif','Tanvir','Rafiq','Mahin','Nayeem','Sakib','Fahim','Rakib','Imran','Tahmid','Sabbir','Ashik','Nafis','Junaid','Rafsan','Emon','Siam','Mahir','Ayan','Zarif'],
   ARRAY['Nusrat','Tasnim','Mim','Sadia','Lamia','Farzana','Sumaiya','Tania','Anika','Nabila','Jannat','Raisa','Ishrat','Afia','Nishat','Samia','Maliha','Zara','Tahsin','Mehjabin'],
   ARRAY['Abdul Latif','Md. Kamal','Rafiqul','Shahidul','Nazrul','Jahangir','Mizanur','Habibur','Aminul','Delwar','Mostafa','Anisur'],
   ARRAY['Rokeya','Shirin','Nasrin','Salma','Hasina','Rehana','Jesmin','Dilara','Rubina','Parveen','Shahnaz','Farida'],
   ARRAY['Hossain','Ahmed','Rahman','Islam','Khan','Chowdhury','Haque','Karim','Uddin','Mia']),
  (1,
   ARRAY['Sourav','Pritom','Shuvo','Anik','Rohan','Mithun','Ridoy','Shanto','Tushar','Bappy','Arnab','Dipto','Joy','Ritwik','Sayan','Pranto'],
   ARRAY['Ananya','Priya','Riya','Puja','Shreya','Moumita','Tithi','Barsha','Oishee','Joya','Srabanti','Ankita','Dipa','Rupa','Mou','Trisha'],
   ARRAY['Subrata','Tapan','Bimal','Ashok','Gopal','Nikhil','Pradip','Swapan','Ranjit','Amal','Dilip','Shankar'],
   ARRAY['Mala','Anjali','Rita','Kakoli','Shefali','Sabita','Mitali','Rina','Gita','Sharmila','Kalpana','Chandana'],
   ARRAY['Das','Biswas','Sarkar','Mondal','Roy','Mallick','Saha','Halder','Ghosh','Dey']),
  (2,
   ARRAY['Joseph','Robin','Daniel','Ovi','Samuel','Peter','Michael','John'],
   ARRAY['Maria','Ruth','Elora','Christina','Anne','Sharon','Grace','Lucy'],
   ARRAY['Anthony','Paul','Francis','Peter','Simon','Stephen'],
   ARRAY['Mary','Agnes','Teresa','Rosy','Monica','Cecilia'],
   ARRAY['Gomes','D''Costa','Rozario','Corraya','Baroi','Sarkar'])
),
areas AS (SELECT ARRAY['Sonadanga','Boyra','Khalishpur','Daulatpur','Gollamari','Moilapota','Tutpara','Nirala',
      'Banargati','Rupsha','Shibbari','Gagan Babu Road','KDA Avenue','Baro Bazar','Lower Jessore Road'] AS a),
base AS (
    SELECT i,
           3 + (i - 1) / 20                                   AS class_level,
           CASE WHEN (i - 1) % 20 < 10 THEN 'A' ELSE 'B' END  AS section,
           ((i - 1) % 10) + 1                                 AS roll,
           (i % 2 = 0)                                        AS is_girl,
           CASE WHEN i % 20 IN (3, 11, 17) THEN 2 WHEN i % 20 IN (1, 5, 8, 12, 14, 19, 0) THEN 1 ELSE 0 END AS c,
           (i - 1) / 2                                        AS k
    FROM generate_series(1, 160) AS i
),
named AS (
    SELECT b.*, cm.boys, cm.girls, cm.fathers, cm.mothers, cm.surnames,
           CASE WHEN b.is_girl THEN cm.girls[1 + b.k % cardinality(cm.girls)]
                ELSE cm.boys[1 + b.k % cardinality(cm.boys)] END            AS first_name,
           cm.surnames[1 + (b.i / 2 + b.i / 20 + b.i/7) % cardinality(cm.surnames)] AS surname
    FROM base b JOIN community cm ON cm.c = b.c
)
INSERT INTO students (student_code, full_name, gender, date_of_birth, father_name, mother_name,
                      guardian_phone, address, blood_group, comments, is_demo)
SELECT 'S2026' || lpad(n.class_level::text, 2, '0') || n.section || lpad(n.roll::text, 2, '0'),
       n.first_name || ' ' || n.surname,
       CASE WHEN n.is_girl THEN 'female' ELSE 'male' END,
       make_date(2026 - n.class_level - 6, 1 + (n.i * 7) % 12, 1 + (n.i * 11) % 28),
       n.fathers[1 + (n.i * 3) % cardinality(n.fathers)] || ' ' || n.surname,
       n.mothers[1 + (n.i * 5) % cardinality(n.mothers)] || ' ' ||
           CASE WHEN n.c = 0 THEN (ARRAY['Begum','Akter','Khatun'])[1 + n.i % 3] ELSE n.surname END,
       '01' || (ARRAY['7','8','9','3','5','6'])[1 + n.i % 6] || lpad(((n.i * 7919) % 100000000)::text, 8, '0'),
       'House ' || (1 + (n.i * 17) % 120) || ', Road ' || (1 + (n.i * 5) % 25) || ', ' ||
           (SELECT a[1 + (n.i * 5) % 15] FROM areas) || ', Khulna',
       (ARRAY['A+','B+','O+','AB+','A-','B-','O-','AB-','O+','B+','A+','O+'])[1 + (n.i * 7) % 12],
       (ARRAY['Attentive in class and regular in attendance.',
              'Needs more practice in Mathematics.',
              'Shows leadership in group activities.',
              'Very good handwriting; should read more English.',
              'Active in sports; must balance study time.',
              'Curious and asks good questions in science.',
              'Should improve punctuality.',
              'Helpful to classmates; consistent performer.'])[1 + (n.i * 3) % 8],
       TRUE
FROM named n
ORDER BY n.i;

-- give the few generated duplicate names a middle initial so every student is distinct
UPDATE students s SET full_name = split_part(s.full_name, ' ', 1) || ' ' || chr(64 + d.rn::int) || '. ' ||
       substring(s.full_name FROM position(' ' IN s.full_name) + 1)
FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY full_name ORDER BY id) AS rn FROM students WHERE is_demo) d
WHERE d.id = s.id AND d.rn > 1;

-- ---------- enrollments: 2026 (current) and 2025 (previous class) ----------
INSERT INTO enrollments (student_id, session_year, class_level, section, roll)
SELECT id, 2026, substring(student_code, 6, 2)::int, substring(student_code, 8, 1), substring(student_code, 9, 2)::int
FROM students WHERE is_demo;

INSERT INTO enrollments (student_id, session_year, class_level, section, roll)
SELECT student_id, 2025, class_level - 1, section, roll
FROM enrollments WHERE session_year = 2026;

-- ---------- exams ----------
INSERT INTO exams (session_year, term, name, exam_date, is_published) VALUES
(2025, 'half_yearly', 'Half-Yearly Examination 2025', '2025-06-15', TRUE),
(2025, 'annual',      'Annual Examination 2025',      '2025-11-20', TRUE),
(2026, 'half_yearly', 'Half-Yearly Examination 2026', '2026-06-14', TRUE),
(2026, 'annual',      'Annual Examination 2026',      '2026-11-22', FALSE);   -- results still being entered

-- ---------- results ----------
-- Each student gets a stable "ability" (38–93 %) plus per-subject noise and a small
-- improvement over time, so charts show realistic, varied trends.
INSERT INTO results (enrollment_id, exam_id, subject_id, marks, full_marks)
SELECT en.id, ex.id, cs.subject_id,
       LEAST(cs.full_marks, GREATEST(12,
           ROUND((38 + (en.student_id * 37) % 56                       -- ability
                  + (random() * 28 - 14)                                -- subject/exam noise
                  + CASE ex.term WHEN 'annual' THEN 2 ELSE 0 END        -- improvement in the year
                  + (ex.session_year - 2025) * 3                        -- improvement year on year
                 ) * cs.full_marks / 100.0))),
       cs.full_marks
FROM enrollments en
JOIN exams ex          ON ex.session_year = en.session_year AND ex.is_published
JOIN class_subjects cs ON cs.class_level = en.class_level
JOIN students st       ON st.id = en.student_id AND st.is_demo;

-- ---------- link a few existing demo achievements to students ----------
UPDATE achievements a SET student_id = s.id
FROM students s
WHERE a.is_demo AND a.student_id IS NULL
  AND s.student_code = CASE a.category
        WHEN 'academic'      THEN 'S202610A01'
        WHEN 'olympiad'      THEN 'S202609A03'
        WHEN 'sports'        THEN 'S202608B02'
        WHEN 'co_curricular' THEN 'S202609B05' END;

INSERT INTO achievements (title, student_name, class_name, category, year, description, student_id, is_demo)
SELECT 'Best Speaker — Inter-class Debate', s.full_name, 'Class 7', 'co_curricular', 2026,
       'Awarded best speaker in the inter-class debate competition.', s.id, TRUE
FROM students s WHERE s.student_code = 'S202607A01';

-- ---------- teacher login accounts for the demo teachers: teacher1 … teacher10 ----------
INSERT INTO teacher_accounts (teacher_id, username)
SELECT id, 'teacher' || ROW_NUMBER() OVER (ORDER BY display_order, id)
FROM teachers WHERE is_demo;

-- ---------- demo alumni (fictional) ----------
INSERT INTO alumni (full_name, batch_year, profession, description, quote, display_order, is_demo) VALUES
('Dr. Farhana Rahman', 2004, 'Physician, Khulna Medical College Hospital', 'Fictional alumna used as sample data.', 'My teachers taught me to keep asking why.', 10, TRUE),
('Engr. Sujon Biswas', 2009, 'Software engineer', 'Fictional alumnus used as sample data.', 'The computer lab after school is where it all started.', 11, TRUE),
('Mehedi Hasan', 2012, 'Lecturer in Physics', 'Fictional alumnus used as sample data.', 'Science fairs gave me the confidence to teach.', 12, TRUE),
('Christina Gomes', 2015, 'Journalist', 'Fictional alumna used as sample data.', 'The debate club gave me my voice.', 13, TRUE);
