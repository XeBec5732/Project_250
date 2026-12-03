-- Test data for the website (not real people).
-- Student passwords are set by the Go server when it starts: student123

INSERT INTO teachers (name, designation, subject, qualification) VALUES
('Mr. Anthony Gomes',     'Headmaster',        'English',            'M.A. (English), B.Ed.'),
('Mrs. Shirin Akter',     'Senior Teacher',    'Bangla',             'M.A. (Bangla), B.Ed.'),
('Mr. Subrata Mondal',    'Senior Teacher',    'Mathematics',        'M.Sc. (Mathematics)'),
('Mr. Robin D''Costa',    'Assistant Teacher', 'English',            'M.A. (English)'),
('Ms. Nusrat Jahan',      'Assistant Teacher', 'Physics',            'M.Sc. (Physics)'),
('Mr. Md. Kamrul Hasan',  'Assistant Teacher', 'Chemistry',          'M.Sc. (Chemistry)'),
('Mrs. Lipika Biswas',    'Assistant Teacher', 'Biology',            'M.Sc. (Zoology)'),
('Mr. Tapan Kumar Roy',   'Assistant Teacher', 'ICT',                'B.Sc. (CSE)'),
('Mr. Abdur Rahim',       'Assistant Teacher', 'Social Science',     'M.S.S. (History)'),
('Mr. Joseph Halder',     'Sports Teacher',    'Physical Education', 'B.P.Ed.');

INSERT INTO activities (title, category, description, schedule) VALUES
('Debate Club',          'Club',     'Students practise public speaking and take part in inter-school debate competitions.', 'Every Sunday, 2:30 pm'),
('Science Club',         'Club',     'Hands-on experiments, science fair projects and preparation for olympiads.',           'Every Tuesday, 2:30 pm'),
('Football & Cricket',   'Sports',   'Regular practice on the school ground and the yearly inter-house tournament.',         'Daily, after classes'),
('Scouting',             'Service',  'Discipline, teamwork and community service through the school scout troop.',          'Every Thursday, 3:00 pm'),
('Cultural Programme',   'Cultural', 'Music, recitation and drama for national days and the annual cultural week.',         'Before national days'),
('ICT & Coding Club',    'Club',     'Basic programming, typing and safe use of the internet in the computer lab.',          'Every Monday, 2:30 pm');

INSERT INTO notices (title, body, important, created_at) VALUES
('Half Yearly Examination results published', 'Students can now log in with their Student ID to see their marks and GPA.', TRUE,  NOW() - INTERVAL '1 day'),
('Annual Sports Day 2026',                    'The annual sports day will be held on the school ground. All students must attend in sports uniform.', FALSE, NOW() - INTERVAL '4 days'),
('Victory Day celebration',                   'A cultural programme will be held in the auditorium on 16 December. Parents are invited.', FALSE, NOW() - INTERVAL '7 days'),
('Admission for 2027 session',                'Admission forms for Class 1 to Class 9 are available at the school office.', TRUE,  NOW() - INTERVAL '10 days'),
('Winter vacation',                           'The school will remain closed for winter vacation from 20 December to 31 December.', FALSE, NOW() - INTERVAL '14 days');

INSERT INTO students (student_id, name, class, section, roll, guardian, phone) VALUES
('2026001', 'Arif Hossain',      10, 'A', 1, 'Md. Jamal Hossain',   '01711000001'),
('2026002', 'Sadia Rahman',      10, 'A', 2, 'Abdur Rahman',        '01711000002'),
('2026003', 'Rafid Ahmed',       10, 'A', 3, 'Kabir Ahmed',         '01711000003'),
('2026004', 'Maria Gomes',       10, 'B', 1, 'Peter Gomes',         '01711000004'),
('2026005', 'Tanvir Islam',      10, 'B', 2, 'Rafiqul Islam',       '01711000005'),
('2026006', 'Nabila Chowdhury',  10, 'B', 3, 'Faruk Chowdhury',     '01711000006'),
('2026007', 'Shuvo Das',          9, 'A', 1, 'Nikhil Das',          '01711000007'),
('2026008', 'Ayesha Siddiqua',    9, 'A', 2, 'Abu Bakar Siddique',  '01711000008'),
('2026009', 'Joy Sarkar',         9, 'A', 3, 'Bimal Sarkar',        '01711000009'),
('2026010', 'Farhana Akter',      9, 'B', 1, 'Mizanur Rahman',      '01711000010');

-- Give every student marks in 6 subjects for 2 exams.
-- The formula only makes different-looking test marks (between 45 and 99).
INSERT INTO results (student_id, exam, subject, marks)
SELECT s.id, e.exam, sub.subject, 45 + (s.id * 17 + sub.n * 23 + e.n * 11) % 55
FROM students s
CROSS JOIN (VALUES (1, 'First Term 2026'), (2, 'Half Yearly 2026')) AS e(n, exam)
CROSS JOIN (VALUES (1, 'Bangla'), (2, 'English'), (3, 'Mathematics'),
                   (4, 'Physics'), (5, 'Chemistry'), (6, 'ICT')) AS sub(n, subject);
