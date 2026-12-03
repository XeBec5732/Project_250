-- 001_demo_data.sql
-- DEMO DATA ONLY. Every person below is fictional. Rows are flagged is_demo = TRUE
-- (or titled "(Demo)") and shown with a "Demo" badge on the website.
-- Loaded only when SEED_DEMO_DATA=true. Delete demo rows from the admin dashboard
-- once real, authorised information is available.

UPDATE school_information SET
    principal_name    = 'Mr. Anthony Gomes (Demo)',
    principal_title   = 'Headmaster',
    principal_message = E'Welcome to St. Joseph''s High School. For more than eight decades our school has served the families of Khulna with education that builds knowledge and character together.\nOur teachers work every day to make sure each student is known, encouraged and challenged. I invite you to explore our activities, read our notices and visit us on Ahsan Ahmad Road.',
    admission_classes = E'Class 3\nClass 4\nClass 5\nClass 6\nClass 7\nClass 8\nClass 9'
WHERE id = 1;

INSERT INTO teachers (full_name, designation, subject, qualification, bio, joined_year, display_order, is_featured, is_demo) VALUES
('Mrs. Shirin Akter',      'Senior Teacher',    'Bangla',            'M.A. (Bangla), B.Ed.',          'Teaches Bangla language and literature to Classes 8–10 and guides the school literary club.', 2004, 1, TRUE,  TRUE),
('Mr. Subrata Mondal',     'Senior Teacher',    'Mathematics',       'M.Sc. (Mathematics), B.Ed.',    'Coaches the Math Olympiad team and teaches higher mathematics.',                               2006, 2, TRUE,  TRUE),
('Mr. Robin D''Costa',     'Assistant Teacher', 'English',           'M.A. (English)',                'Teaches English grammar and composition and moderates the debate club.',                       2012, 3, TRUE,  TRUE),
('Ms. Nusrat Jahan',       'Assistant Teacher', 'Physics',           'M.Sc. (Physics)',               'Runs practical classes in the physics laboratory and the annual science fair.',                2015, 4, TRUE,  TRUE),
('Mr. Md. Kamrul Hasan',   'Assistant Teacher', 'Chemistry',         'M.Sc. (Chemistry), B.Ed.',      'Teaches chemistry to the science group and supervises laboratory safety.',                     2011, 5, FALSE, TRUE),
('Mrs. Lipika Biswas',     'Assistant Teacher', 'Biology',           'M.Sc. (Zoology)',               'Teaches biology and leads the school eco club.',                                               2016, 6, FALSE, TRUE),
('Mr. Tapan Kumar Roy',    'Assistant Teacher', 'ICT',               'B.Sc. (CSE)',                   'Teaches Information and Communication Technology and manages the computer lab.',               2018, 7, TRUE,  TRUE),
('Mr. Abdur Rahim',        'Assistant Teacher', 'Social Science',    'M.S.S. (History)',              'Teaches Bangladesh and Global Studies and organises national day programmes.',                  2009, 8, FALSE, TRUE),
('Mr. Joseph Halder',      'Physical Education Teacher', 'Physical Education', 'B.P.Ed.',            'Trains the cricket and football teams and organises the annual sports day.',                   2010, 9, TRUE,  TRUE),
('Mrs. Farzana Yasmin',    'Assistant Teacher', 'Religion & Moral Education', 'M.A. (Islamic Studies)', 'Teaches religion and moral education and mentors junior classes.',                       2013, 10, FALSE, TRUE);

INSERT INTO administration (full_name, designation, category, description, display_order, is_demo) VALUES
('Mr. Anthony Gomes',     'Headmaster',            'head',           'Leads academic and administrative affairs of the school.', 1, TRUE),
('Mrs. Rina Sarkar',      'Assistant Headmaster',  'assistant_head', 'Coordinates the class routine, examinations and discipline.', 2, TRUE),
('Mr. Md. Saiful Islam',  'Office Superintendent', 'officer',        'Manages admissions records, certificates and correspondence.', 3, TRUE),
('Mr. Prodip Mallick',    'Accountant',            'officer',        'Handles accounts and fee collection records.', 4, TRUE),
('Mr. Babul Mia',         'Office Assistant',      'office_staff',   'Assists visitors and manages the front office.', 5, TRUE),
('To be confirmed', 'President, Managing Committee', 'committee', 'The Roman Catholic Bishop of Khulna presides over the managing committee (per Wikipedia). Name to be confirmed.', 6, TRUE),
('Mr. Hasan Mahmud',      'Guardian Representative', 'committee',    'Represents guardians on the managing committee.', 7, TRUE),
('Mrs. Shirin Akter',     'Teacher Representative',  'committee',    'Represents teachers on the managing committee.', 8, TRUE);

-- org chart: everyone below head reports to the headmaster
UPDATE administration SET reports_to_id = (SELECT id FROM administration WHERE category = 'head' AND is_demo LIMIT 1)
WHERE category IN ('assistant_head', 'officer') AND is_demo;
UPDATE administration SET reports_to_id = (SELECT id FROM administration WHERE designation = 'Office Superintendent' AND is_demo LIMIT 1)
WHERE category = 'office_staff' AND is_demo;

INSERT INTO notices (title, category, description, is_pinned, is_important, status, publish_at) VALUES
('(Demo) Annual Examination Routine Published', 'examination', E'The routine for the annual examination has been published. Students should collect their admit cards from the class teacher.\nExaminations begin at 10:00 AM each day.', TRUE, TRUE, 'published', NOW() - INTERVAL '1 day'),
('(Demo) Admission Inquiry Open for Next Academic Year', 'admission', 'Guardians may submit the online admission inquiry form. The school office will contact applicants with test dates.', TRUE, FALSE, 'published', NOW() - INTERVAL '3 days'),
('(Demo) Winter Vacation', 'holidays', 'The school will remain closed for winter vacation as per the academic calendar. Classes resume on the date announced by the school office.', FALSE, FALSE, 'published', NOW() - INTERVAL '6 days'),
('(Demo) Annual Sports Day Registration', 'events', 'Students wishing to take part in track and field events must register with the Physical Education teacher.', FALSE, FALSE, 'published', NOW() - INTERVAL '10 days'),
('(Demo) Science Fair Project Submission', 'academic', 'Project proposals for the science fair should be submitted to the science teachers.', FALSE, FALSE, 'published', NOW() - INTERVAL '14 days'),
('(Demo) Guardian Meeting', 'general', 'A meeting of guardians of Class 9 and 10 students will be held in the auditorium.', FALSE, FALSE, 'published', NOW() - INTERVAL '20 days'),
('(Demo) Scheduled: Victory Day Programme', 'events', 'This notice demonstrates scheduled publishing; it becomes visible automatically on its publish date.', FALSE, FALSE, 'published', NOW() + INTERVAL '7 days'),
('(Demo) Draft notice — not public', 'general', 'Drafts are visible only in the admin dashboard.', FALSE, FALSE, 'draft', NOW());

INSERT INTO sports_events (title, sport, description, event_date, venue, result, cover_image_url, is_featured, is_demo) VALUES
('Annual Sports Day',                'annual_sports', 'Track and field events, march-past and prize-giving for all classes.', CURRENT_DATE - 40, 'School ground', 'Blue House won the overall championship', '/assets/gallery/sports.svg', TRUE, TRUE),
('Inter-school Cricket Tournament',  'cricket',   'The school team played in a district-level inter-school tournament.', CURRENT_DATE - 75, 'Khulna', 'Runners-up', '/assets/gallery/cricket.svg', TRUE, TRUE),
('Inter-house Football Final',       'football',  'Final match of the inter-house football competition.', CURRENT_DATE - 100, 'School ground', 'Green House 2 – 1 Red House', '/assets/gallery/football.svg', FALSE, TRUE),
('Volleyball Friendly Match',        'volleyball','Friendly match between teachers and Class 10 students.', CURRENT_DATE - 120, 'School ground', 'Students won 2–1 sets', '', FALSE, TRUE),
('Badminton Championship',           'badminton', 'Indoor badminton championship for junior and senior groups.', CURRENT_DATE - 150, 'Auditorium', '', '', FALSE, TRUE),
('Chess Competition',                'chess',     'Inter-class chess competition.', CURRENT_DATE - 170, 'Library', '', '', FALSE, TRUE);

INSERT INTO activities (title, category, description, event_date, venue, cover_image_url, is_featured, is_demo) VALUES
('Inter-class Debate Competition', 'debate',       'Teams from Classes 8–10 debated on the motion "Technology does more good than harm to students".', CURRENT_DATE - 20, 'Auditorium', '/assets/gallery/debate.svg', TRUE, TRUE),
('Annual Science Fair',            'science_fair', 'Students displayed projects on renewable energy, robotics and water purification.', CURRENT_DATE - 35, 'Academic Building', '/assets/gallery/science-fair.svg', TRUE, TRUE),
('Pohela Boishakh Celebration',    'cultural',     'Bengali New Year celebrated with songs, dances and a colourful rally.', CURRENT_DATE - 60, 'School ground', '/assets/gallery/cultural.svg', TRUE, TRUE),
('Art Competition',                'art',          'Drawing and painting competition for junior and senior groups.', CURRENT_DATE - 80, 'Classrooms', '', FALSE, TRUE),
('General Knowledge Quiz',         'quiz',         'Inter-house quiz on science, history and current affairs.', CURRENT_DATE - 95, 'Auditorium', '', FALSE, TRUE),
('Study Tour to the Sundarbans',   'tour',         'Class 9 students visited the Sundarbans with their teachers.', CURRENT_DATE - 130, 'Sundarbans', '', FALSE, TRUE),
('International Mother Language Day', 'national_day', 'Students placed flowers at the Shaheed Minar and recited poems.', CURRENT_DATE - 280, 'Shaheed Minar', '/assets/gallery/shaheed-minar.svg', FALSE, TRUE),
('Scouts Camp',                    'scouts',       'A two-day camp for the school Scout troop.', CURRENT_DATE - 200, 'School ground', '', FALSE, TRUE);

INSERT INTO achievements (title, student_name, class_name, category, year, description, is_featured, is_demo) VALUES
('GPA 5.00 in SSC Examination',              'Arif Hossain',       'Class 10', 'academic',      2025, 'Achieved GPA 5.00 in the SSC examination (science group).', TRUE, TRUE),
('Divisional Math Olympiad — Bronze',         'Rafiq Ahmed',        'Class 9',  'olympiad',      2025, 'Bronze medal at the divisional round of the Mathematical Olympiad.', TRUE, TRUE),
('District Science Fair — 2nd Place',         'Sourav Das & team',  'Class 9',  'co_curricular', 2025, 'Second place for a low-cost water purifier project.', TRUE, TRUE),
('Inter-school 100 m Sprint — Gold',          'Tanvir Islam',       'Class 8',  'sports',        2024, 'First place in the 100 m sprint at the inter-school athletics meet.', TRUE, TRUE),
('National Debate Festival — Quarter-final',  'Debate Club team',   'Class 10', 'co_curricular', 2024, 'Reached the quarter-final of a national school debate festival.', FALSE, TRUE),
('Junior Scholarship',                        'Mithun Sarkar',      'Class 8',  'academic',      2024, 'Awarded a junior scholarship on the basis of examination results.', FALSE, TRUE);

UPDATE achievements SET sports_event_id = (SELECT id FROM sports_events WHERE sport = 'annual_sports' LIMIT 1) WHERE category = 'sports' AND is_demo;
UPDATE achievements SET activity_id     = (SELECT id FROM activities WHERE category = 'science_fair' LIMIT 1) WHERE title LIKE 'District Science Fair%';

INSERT INTO facilities (title, description, image_url, display_order, is_verified) VALUES
('Library (Demo)',           'Reading room with textbooks, reference books and newspapers.', '', 4, FALSE),
('Science Laboratory (Demo)','Laboratory for physics, chemistry and biology practical classes.', '/assets/gallery/science-fair.svg', 5, FALSE),
('Computer Lab (Demo)',      'Computer lab for ICT classes.', '', 6, FALSE),
('Playground (Demo)',        'Open ground used for assemblies, games and the annual sports day.', '/assets/gallery/sports.svg', 7, FALSE);

INSERT INTO gallery (title, image_url, category, reuse_authorized, display_order) VALUES
('Campus illustration',   '/assets/gallery/campus.svg',        'campus',   TRUE, 1),
('Shaheed Minar (illustration)', '/assets/gallery/shaheed-minar.svg', 'facility', TRUE, 2);
INSERT INTO gallery (title, image_url, category, sports_event_id, reuse_authorized, display_order) VALUES
('Annual Sports Day (illustration)', '/assets/gallery/sports.svg',  'sports', (SELECT id FROM sports_events WHERE sport='annual_sports' LIMIT 1), TRUE, 3),
('Cricket (illustration)',  '/assets/gallery/cricket.svg',  'sports', (SELECT id FROM sports_events WHERE sport='cricket' LIMIT 1), TRUE, 4),
('Football (illustration)', '/assets/gallery/football.svg', 'sports', (SELECT id FROM sports_events WHERE sport='football' LIMIT 1), TRUE, 5);
INSERT INTO gallery (title, image_url, category, activity_id, reuse_authorized, display_order) VALUES
('Science Fair (illustration)', '/assets/gallery/science-fair.svg', 'activity', (SELECT id FROM activities WHERE category='science_fair' LIMIT 1), TRUE, 6),
('Debate (illustration)',       '/assets/gallery/debate.svg',       'activity', (SELECT id FROM activities WHERE category='debate' LIMIT 1), TRUE, 7),
('Cultural programme (illustration)', '/assets/gallery/cultural.svg', 'activity', (SELECT id FROM activities WHERE category='cultural' LIMIT 1), TRUE, 8);
