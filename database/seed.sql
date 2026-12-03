-- Sample data for testing the website.
-- School facts come from public sources (see docs/report.md).
-- Teachers, students, marks and most events are TEST DATA (not real people).
-- Demo passwords are set by the Go server when it starts:
--   teachers: teacher1 ... teacher10 / teacher123
--   students: their student code (e.g. S202607A05) / student123

INSERT INTO school_info (name, address, phone, email, established, motto, facebook, about, history, mission, vision,
                         philosophy, campus_info, principal_name, principal_message, admission_info) VALUES (
 'St. Joseph''s High School, Khulna',
 'Ahsan Ahmad Road, Khulna, Bangladesh',
 'Not confirmed yet',
 'Not confirmed yet',
 1940,
 '',   -- motto not found online yet, admin can add it
 '',   -- official Facebook page not confirmed yet
 'St. Joseph''s High School is a Bengali-medium high school on Ahsan Ahmad Road in Khulna, next to St. Joseph''s Cathedral. It was started by Catholic missionaries and opened on 6 January 1940.',
 'The decision to start the school was taken in 1936. It opened on 6 January 1940 with 7 teachers and 40 students in Classes 1 to 6. Class 7 started in 1941, Class 8 in 1942 and Class 10 in 1944. The school was recognised by the University of Calcutta in 1943. In 2015 the school celebrated its 75th anniversary.',
 'To give every student good education along with good values and discipline.',
 'A school where students of every background learn together and grow into honest, responsible citizens.',
 'We believe education should build both knowledge and character. Along with classes, students take part in sports, cultural programmes, science activities and Scouting.',
 'The campus is on Ahsan Ahmad Road in central Khulna, with Babu Khan Road on the east and St. Joseph''s Cathedral on the north. It has an academic building, an auditorium and a Shaheed Minar. The school runs in a single shift.',
 'Mr. Anthony Gomes (test data)',
 'Welcome to St. Joseph''s High School. For more than eighty years our school has served the families of Khulna. Our teachers try to know every student and help them do their best.',
 'Admission notices are published on the Notice Board. Fill in the inquiry form and the school office will contact you. Bring the birth certificate, two photos and the last school result.'
);

-- Teachers (test data). They log in with username teacher1 ... teacher10
INSERT INTO teachers (name, designation, subject, qualification, username) VALUES
('Mrs. Shirin Akter',     'Senior Teacher',    'Bangla',          'M.A. (Bangla), B.Ed.',     'teacher1'),
('Mr. Subrata Mondal',    'Senior Teacher',    'Mathematics',     'M.Sc. (Mathematics)',      'teacher2'),
('Mr. Robin D''Costa',    'Assistant Teacher', 'English',         'M.A. (English)',           'teacher3'),
('Ms. Nusrat Jahan',      'Assistant Teacher', 'Physics',         'M.Sc. (Physics)',          'teacher4'),
('Mr. Md. Kamrul Hasan',  'Assistant Teacher', 'Chemistry',       'M.Sc. (Chemistry)',        'teacher5'),
('Mrs. Lipika Biswas',    'Assistant Teacher', 'Biology',         'M.Sc. (Zoology)',          'teacher6'),
('Mr. Tapan Kumar Roy',   'Assistant Teacher', 'ICT',             'B.Sc. (CSE)',              'teacher7'),
('Mr. Abdur Rahim',       'Assistant Teacher', 'Social Science',  'M.S.S. (History)',         'teacher8'),
('Mr. Joseph Halder',     'Sports Teacher',    'Physical Education', 'B.P.Ed.',               'teacher9'),
('Mrs. Farzana Yasmin',   'Assistant Teacher', 'Religion',        'M.A. (Islamic Studies)',   'teacher10');

INSERT INTO staff (name, designation, category, description) VALUES
('Mr. Anthony Gomes',    'Headmaster',            'head',      'Looks after the whole school.'),
('Mrs. Rina Sarkar',     'Assistant Headmaster',  'head',      'Class routine, exams and discipline.'),
('Mr. Md. Saiful Islam', 'Office Superintendent', 'office',    'Admission records and certificates.'),
('Mr. Prodip Mallick',   'Accountant',            'office',    'Fees and accounts.'),
('Mr. Babul Mia',        'Office Assistant',      'office',    'Front office.'),
('Bishop of Khulna',     'President',             'committee', 'The managing committee is headed by the Catholic Bishop of Khulna.'),
('Mr. Hasan Mahmud',     'Guardian Member',       'committee', 'Represents guardians.');

INSERT INTO notices (title, category, description, important, created_at) VALUES
('Annual Examination Routine', 'exam',      'The annual exam routine has been published. Collect admit cards from your class teacher.', TRUE,  NOW() - INTERVAL '1 day'),
('Admission Inquiry Open',     'admission', 'Guardians can now fill in the online admission inquiry form.',                         FALSE, NOW() - INTERVAL '3 days'),
('Winter Vacation',            'holiday',   'School will remain closed for winter vacation. Classes start again on the announced date.', FALSE, NOW() - INTERVAL '6 days'),
('Annual Sports Registration', 'event',     'Students who want to take part in the annual sports must register with the sports teacher.', FALSE, NOW() - INTERVAL '10 days'),
('Science Fair Projects',      'academic',  'Submit your science fair project idea to your science teacher.',                       FALSE, NOW() - INTERVAL '14 days'),
('Guardian Meeting',           'general',   'A meeting for guardians of Class 9 and 10 will be held in the auditorium.',            FALSE, NOW() - INTERVAL '20 days');

INSERT INTO events (type, title, category, description, event_date, image) VALUES
('sports',   'Annual Sports Day',               'athletics',    'Races, march-past and prize giving for all classes.',            CURRENT_DATE - 40,  'images/sports.svg'),
('sports',   'Inter-school Cricket Tournament', 'cricket',      'Our team played in the district inter-school tournament.',       CURRENT_DATE - 75,  'images/cricket.svg'),
('sports',   'Inter-house Football Final',      'football',     'Green House won 2-1 against Red House.',                         CURRENT_DATE - 100, 'images/football.svg'),
('sports',   'Badminton Championship',          'badminton',    'Indoor badminton for junior and senior students.',               CURRENT_DATE - 150, ''),
('activity', 'Inter-class Debate',              'debate',       'Classes 8 to 10 debated on technology and students.',            CURRENT_DATE - 20,  'images/debate.svg'),
('activity', 'Annual Science Fair',             'science fair', 'Projects on solar power, robots and clean water.',               CURRENT_DATE - 35,  'images/science-fair.svg'),
('activity', 'Pohela Boishakh',                 'cultural',     'Bengali New Year with songs, dance and a rally.',                CURRENT_DATE - 60,  'images/cultural.svg'),
('activity', 'International Mother Language Day','national day','Students placed flowers at the Shaheed Minar.',                   CURRENT_DATE - 280, 'images/shaheed-minar.svg'),
('activity', 'Study Tour to the Sundarbans',    'tour',         'Class 9 visited the Sundarbans with their teachers.',            CURRENT_DATE - 130, '');

INSERT INTO gallery (title, image) VALUES
('School building (drawing)', 'images/campus.svg'),
('Shaheed Minar (drawing)',   'images/shaheed-minar.svg'),
('Annual Sports Day',         'images/sports.svg'),
('Science Fair',              'images/science-fair.svg'),
('Debate Competition',        'images/debate.svg'),
('Cultural Programme',        'images/cultural.svg'),
('Cricket',                   'images/cricket.svg'),
('Football',                  'images/football.svg');

-- First four alumni are listed on Wikipedia; the rest are test data
INSERT INTO alumni (name, batch, profession, quote) VALUES
('Tanvir Mokammel',           NULL, 'Film director', ''),
('Kazi Habibul Awal',         NULL, 'Former Chief Election Commissioner of Bangladesh', ''),
('Sheikh Fazlul Karim Selim', NULL, 'Politician', ''),
('Panchanan Biswas',          NULL, 'Politician', ''),
('Dr. Farhana Rahman (test)', 2004, 'Doctor', 'My teachers taught me to keep asking why.'),
('Sujon Biswas (test)',       2009, 'Software engineer', 'The computer lab after school is where it all started.'),
('Christina Gomes (test)',    2015, 'Journalist', 'The debate club gave me my voice.');

-- Subjects for each class (every subject is out of 100)
INSERT INTO subjects (class, name)
SELECT c, s FROM generate_series(2, 5) AS c,
       unnest(ARRAY['Bangla','English','Mathematics','Science','Bangladesh & Global Studies','Religion']) AS s;
INSERT INTO subjects (class, name)
SELECT c, s FROM generate_series(6, 8) AS c,
       unnest(ARRAY['Bangla','English','Mathematics','Science','Bangladesh & Global Studies','ICT','Religion']) AS s;
INSERT INTO subjects (class, name)
SELECT c, s FROM generate_series(9, 10) AS c,
       unnest(ARRAY['Bangla','English','Mathematics','Physics','Chemistry','Biology','Higher Mathematics','ICT','Religion']) AS s;

-- 160 test students: 20 in every class from 3 to 10 (Section A and B)
INSERT INTO students (student_code, name, class, section, roll, session, father_name, mother_name, address, blood_group, phone, comments) VALUES

-- Class 3
('S202603A01', 'Sourav Das', 3, 'A', 1, 2026, 'Ashok Das', 'Sabita Das', 'House 18, Road 6, Moilapota, Khulna', 'AB-', '01800007919', 'Very good handwriting; should read more English.'),
('S202603A02', 'Nusrat Ahmed', 3, 'A', 2, 2026, 'Mizanur Ahmed', 'Shahnaz Khatun', 'House 35, Road 11, Shibbari, Khulna', 'O+', '01900015838', 'Should improve punctuality.'),
('S202603A03', 'Robin D''Costa', 3, 'A', 3, 2026, 'Peter D''Costa', 'Rosy D''Costa', 'House 52, Road 16, Sonadanga, Khulna', 'B+', '01300023757', 'Needs more practice in Mathematics.'),
('S202603A04', 'Tasnim Rahman', 3, 'A', 4, 2026, 'Abdul Latif Rahman', 'Rubina Akter', 'House 69, Road 21, Moilapota, Khulna', 'A-', '01500031676', 'Active in sports; must balance study time.'),
('S202603A05', 'Shuvo Sarkar', 3, 'A', 5, 2026, 'Ashok Sarkar', 'Anjali Sarkar', 'House 86, Road 1, Shibbari, Khulna', 'O+', '01600039595', 'Helpful to classmates; consistent performer.'),
('S202603A06', 'Mim Islam', 3, 'A', 6, 2026, 'Mizanur Islam', 'Jesmin Begum', 'House 103, Road 6, Sonadanga, Khulna', 'O-', '01700047514', 'Shows leadership in group activities.'),
('S202603A07', 'Mahin Khan', 3, 'A', 7, 2026, 'Delwar Khan', 'Farida Akter', 'House 120, Road 11, Moilapota, Khulna', 'B+', '01800055433', 'Curious and asks good questions in science.'),
('S202603A08', 'Puja Mallick', 3, 'A', 8, 2026, 'Subrata Mallick', 'Shefali Mallick', 'House 17, Road 16, Shibbari, Khulna', 'O+', '01900063352', 'Attentive in class and regular in attendance.'),
('S202603A09', 'Nayeem Chowdhury', 3, 'A', 9, 2026, 'Shahidul Chowdhury', 'Parveen Begum', 'House 34, Road 21, Sonadanga, Khulna', 'AB+', '01300071271', 'Very good handwriting; should read more English.'),
('S202603A10', 'Lamia Haque', 3, 'A', 10, 2026, 'Mizanur Haque', 'Nasrin Akter', 'House 51, Road 1, Moilapota, Khulna', 'A+', '01500079190', 'Should improve punctuality.'),
('S202603B01', 'Peter Gomes', 3, 'B', 1, 2026, 'Peter Gomes', 'Agnes Gomes', 'House 68, Road 6, Shibbari, Khulna', 'B-', '01600087109', 'Needs more practice in Mathematics.'),
('S202603B02', 'Moumita Halder', 3, 'B', 2, 2026, 'Subrata Halder', 'Mala Halder', 'House 85, Road 11, Sonadanga, Khulna', 'A+', '01700095028', 'Active in sports; must balance study time.'),
('S202603B03', 'Fahim Karim', 3, 'B', 3, 2026, 'Shahidul Karim', 'Rehana Akter', 'House 102, Road 16, Moilapota, Khulna', 'AB-', '01800102947', 'Helpful to classmates; consistent performer.'),
('S202603B04', 'Tithi Dey', 3, 'B', 4, 2026, 'Pradip Dey', 'Kalpana Dey', 'House 119, Road 21, Shibbari, Khulna', 'O+', '01900110866', 'Shows leadership in group activities.'),
('S202603B05', 'Rakib Mia', 3, 'B', 5, 2026, 'Delwar Mia', 'Salma Begum', 'House 16, Road 1, Sonadanga, Khulna', 'B+', '01300118785', 'Curious and asks good questions in science.'),
('S202603B06', 'Tania Hossain', 3, 'B', 6, 2026, 'Abdul Latif Hossain', 'Rubina Akter', 'House 33, Road 6, Moilapota, Khulna', 'A-', '01500126704', 'Attentive in class and regular in attendance.'),
('S202603B07', 'Joseph Baroi', 3, 'B', 7, 2026, 'Peter Baroi', 'Agnes Baroi', 'House 50, Road 11, Shibbari, Khulna', 'O+', '01600134623', 'Very good handwriting; should read more English.'),
('S202603B08', 'Anika Ahmed', 3, 'B', 8, 2026, 'Mizanur Ahmed', 'Jesmin Begum', 'House 67, Road 16, Sonadanga, Khulna', 'O-', '01700142542', 'Should improve punctuality.'),
('S202603B09', 'Bappy Biswas', 3, 'B', 9, 2026, 'Amal Biswas', 'Chandana Biswas', 'House 84, Road 21, Moilapota, Khulna', 'B+', '01800150461', 'Needs more practice in Mathematics.'),
('S202603B10', 'Joya Mondal', 3, 'B', 10, 2026, 'Subrata Mondal', 'Shefali Mondal', 'House 101, Road 1, Shibbari, Khulna', 'O+', '01900158380', 'Active in sports; must balance study time.'),

-- Class 4
('S202604A01', 'Arnab Roy', 4, 'A', 1, 2026, 'Ashok Roy', 'Sharmila Roy', 'House 118, Road 6, Sonadanga, Khulna', 'AB+', '01300166299', 'Helpful to classmates; consistent performer.'),
('S202604A02', 'Jannat Chowdhury', 4, 'A', 2, 2026, 'Mizanur Chowdhury', 'Nasrin Akter', 'House 15, Road 11, Moilapota, Khulna', 'A+', '01500174218', 'Shows leadership in group activities.'),
('S202604A03', 'Ovi Corraya', 4, 'A', 3, 2026, 'Peter Corraya', 'Agnes Corraya', 'House 32, Road 16, Shibbari, Khulna', 'B-', '01600182137', 'Curious and asks good questions in science.'),
('S202604A04', 'Raisa Haque', 4, 'A', 4, 2026, 'Abdul Latif Haque', 'Rokeya Begum', 'House 49, Road 21, Sonadanga, Khulna', 'A+', '01700190056', 'Attentive in class and regular in attendance.'),
('S202604A05', 'Joy Saha', 4, 'A', 5, 2026, 'Ashok Saha', 'Sabita Saha', 'House 66, Road 1, Moilapota, Khulna', 'AB-', '01800197975', 'Very good handwriting; should read more English.'),
('S202604A06', 'Ishrat Karim', 4, 'A', 6, 2026, 'Mizanur Karim', 'Shahnaz Khatun', 'House 83, Road 6, Shibbari, Khulna', 'O+', '01900205894', 'Should improve punctuality.'),
('S202604A07', 'Junaid Karim', 4, 'A', 7, 2026, 'Delwar Karim', 'Salma Begum', 'House 100, Road 11, Sonadanga, Khulna', 'B+', '01300213813', 'Needs more practice in Mathematics.'),
('S202604A08', 'Rupa Dey', 4, 'A', 8, 2026, 'Subrata Dey', 'Gita Dey', 'House 117, Road 16, Moilapota, Khulna', 'A-', '01500221732', 'Active in sports; must balance study time.'),
('S202604A09', 'Rafsan Mia', 4, 'A', 9, 2026, 'Shahidul Mia', 'Shirin Khatun', 'House 14, Road 21, Shibbari, Khulna', 'O+', '01600229651', 'Helpful to classmates; consistent performer.'),
('S202604A10', 'Nishat Hossain', 4, 'A', 10, 2026, 'Mizanur Hossain', 'Jesmin Begum', 'House 31, Road 1, Sonadanga, Khulna', 'O-', '01700237570', 'Shows leadership in group activities.'),
('S202604B01', 'John Rozario', 4, 'B', 1, 2026, 'Peter Rozario', 'Cecilia Rozario', 'House 48, Road 6, Moilapota, Khulna', 'B+', '01800245489', 'Curious and asks good questions in science.'),
('S202604B02', 'Trisha Biswas', 4, 'B', 2, 2026, 'Subrata Biswas', 'Shefali Biswas', 'House 65, Road 11, Shibbari, Khulna', 'O+', '01900253408', 'Attentive in class and regular in attendance.'),
('S202604B03', 'Siam Ahmed', 4, 'B', 3, 2026, 'Shahidul Ahmed', 'Parveen Begum', 'House 82, Road 16, Sonadanga, Khulna', 'AB+', '01300261327', 'Very good handwriting; should read more English.'),
('S202604B04', 'Ananya Sarkar', 4, 'B', 4, 2026, 'Pradip Sarkar', 'Rita Sarkar', 'House 99, Road 21, Moilapota, Khulna', 'A+', '01500269246', 'Should improve punctuality.'),
('S202604B05', 'Mahir Islam', 4, 'B', 5, 2026, 'Delwar Islam', 'Dilara Khatun', 'House 116, Road 1, Shibbari, Khulna', 'B-', '01600277165', 'Needs more practice in Mathematics.'),
('S202604B06', 'Zara Khan', 4, 'B', 6, 2026, 'Abdul Latif Khan', 'Rokeya Begum', 'House 13, Road 6, Sonadanga, Khulna', 'A+', '01700285084', 'Active in sports; must balance study time.'),
('S202604B07', 'Daniel Gomes', 4, 'B', 7, 2026, 'Peter Gomes', 'Cecilia Gomes', 'House 30, Road 11, Moilapota, Khulna', 'AB-', '01800293003', 'Helpful to classmates; consistent performer.'),
('S202604B08', 'Tahsin Chowdhury', 4, 'B', 8, 2026, 'Mizanur Chowdhury', 'Shahnaz Khatun', 'House 47, Road 16, Shibbari, Khulna', 'O+', '01900300922', 'Shows leadership in group activities.'),
('S202604B09', 'Anik Mallick', 4, 'B', 9, 2026, 'Amal Mallick', 'Kakoli Mallick', 'House 64, Road 21, Sonadanga, Khulna', 'B+', '01300308841', 'Curious and asks good questions in science.'),
('S202604B10', 'Puja Halder', 4, 'B', 10, 2026, 'Subrata Halder', 'Gita Halder', 'House 81, Road 1, Moilapota, Khulna', 'A-', '01500316760', 'Attentive in class and regular in attendance.'),

-- Class 5
('S202605A01', 'Rohan Halder', 5, 'A', 1, 2026, 'Ashok Halder', 'Anjali Halder', 'House 98, Road 6, Shibbari, Khulna', 'O+', '01600324679', 'Very good handwriting; should read more English.'),
('S202605A02', 'Nusrat Mia', 5, 'A', 2, 2026, 'Mizanur Mia', 'Jesmin Begum', 'House 115, Road 11, Sonadanga, Khulna', 'O-', '01700332598', 'Should improve punctuality.'),
('S202605A03', 'Peter Sarkar', 5, 'A', 3, 2026, 'Peter Sarkar', 'Cecilia Sarkar', 'House 12, Road 16, Moilapota, Khulna', 'B+', '01800340517', 'Needs more practice in Mathematics.'),
('S202605A04', 'Tasnim Hossain', 5, 'A', 4, 2026, 'Abdul Latif Hossain', 'Hasina Khatun', 'House 29, Road 21, Shibbari, Khulna', 'O+', '01900348436', 'Active in sports; must balance study time.'),
('S202605A05', 'Ridoy Das', 5, 'A', 5, 2026, 'Ashok Das', 'Sharmila Das', 'House 46, Road 1, Sonadanga, Khulna', 'AB+', '01300356355', 'Helpful to classmates; consistent performer.'),
('S202605A06', 'Mim Ahmed', 5, 'A', 6, 2026, 'Mizanur Ahmed', 'Nasrin Akter', 'House 63, Road 6, Moilapota, Khulna', 'A+', '01500364274', 'Shows leadership in group activities.'),
('S202605A07', 'Mahin Ahmed', 5, 'A', 7, 2026, 'Delwar Ahmed', 'Dilara Khatun', 'House 80, Road 11, Shibbari, Khulna', 'B-', '01600372193', 'Curious and asks good questions in science.'),
('S202605A08', 'Barsha Sarkar', 5, 'A', 8, 2026, 'Subrata Sarkar', 'Mala Sarkar', 'House 97, Road 16, Sonadanga, Khulna', 'A+', '01700380112', 'Attentive in class and regular in attendance.'),
('S202605A09', 'Nayeem Islam', 5, 'A', 9, 2026, 'Shahidul Islam', 'Rehana Akter', 'House 114, Road 21, Moilapota, Khulna', 'AB-', '01800388031', 'Very good handwriting; should read more English.'),
('S202605A10', 'Lamia Khan', 5, 'A', 10, 2026, 'Mizanur Khan', 'Shahnaz Khatun', 'House 11, Road 1, Shibbari, Khulna', 'O+', '01900395950', 'Should improve punctuality.'),
('S202605B01', 'Robin Baroi', 5, 'B', 1, 2026, 'Peter Baroi', 'Rosy Baroi', 'House 28, Road 6, Sonadanga, Khulna', 'B+', '01300403869', 'Needs more practice in Mathematics.'),
('S202605B02', 'Joya Mallick', 5, 'B', 2, 2026, 'Subrata Mallick', 'Gita Mallick', 'House 45, Road 11, Moilapota, Khulna', 'A-', '01500411788', 'Active in sports; must balance study time.'),
('S202605B03', 'Fahim Chowdhury', 5, 'B', 3, 2026, 'Shahidul Chowdhury', 'Shirin Khatun', 'House 62, Road 16, Shibbari, Khulna', 'O+', '01600419707', 'Helpful to classmates; consistent performer.'),
('S202605B04', 'Srabanti Saha', 5, 'B', 4, 2026, 'Pradip Saha', 'Mitali Saha', 'House 79, Road 21, Sonadanga, Khulna', 'O-', '01700427626', 'Shows leadership in group activities.'),
('S202605B05', 'Rakib Haque', 5, 'B', 5, 2026, 'Delwar Haque', 'Farida Akter', 'House 96, Road 1, Moilapota, Khulna', 'B+', '01800435545', 'Curious and asks good questions in science.'),
('S202605B06', 'Tania Uddin', 5, 'B', 6, 2026, 'Abdul Latif Uddin', 'Hasina Khatun', 'House 113, Road 6, Shibbari, Khulna', 'O+', '01900443464', 'Attentive in class and regular in attendance.'),
('S202605B07', 'Samuel Rozario', 5, 'B', 7, 2026, 'Peter Rozario', 'Rosy Rozario', 'House 10, Road 11, Sonadanga, Khulna', 'AB+', '01300451383', 'Very good handwriting; should read more English.'),
('S202605B08', 'Anika Mia', 5, 'B', 8, 2026, 'Mizanur Mia', 'Nasrin Akter', 'House 27, Road 16, Moilapota, Khulna', 'A+', '01500459302', 'Should improve punctuality.'),
('S202605B09', 'Ritwik Dey', 5, 'B', 9, 2026, 'Amal Dey', 'Rina Dey', 'House 44, Road 21, Shibbari, Khulna', 'B-', '01600467221', 'Needs more practice in Mathematics.'),
('S202605B10', 'Rupa Biswas', 5, 'B', 10, 2026, 'Subrata Biswas', 'Mala Biswas', 'House 61, Road 1, Sonadanga, Khulna', 'A+', '01700475140', 'Active in sports; must balance study time.'),

-- Class 6
('S202606A01', 'Sayan Biswas', 6, 'A', 1, 2026, 'Ashok Biswas', 'Sabita Biswas', 'House 78, Road 6, Moilapota, Khulna', 'AB-', '01800483059', 'Helpful to classmates; consistent performer.'),
('S202606A02', 'Jannat Rahman', 6, 'A', 2, 2026, 'Mizanur Rahman', 'Shahnaz Khatun', 'House 95, Road 11, Shibbari, Khulna', 'O+', '01900490978', 'Shows leadership in group activities.'),
('S202606A03', 'John D''Costa', 6, 'A', 3, 2026, 'Peter D''Costa', 'Rosy D''Costa', 'House 112, Road 16, Sonadanga, Khulna', 'B+', '01300498897', 'Curious and asks good questions in science.'),
('S202606A04', 'Raisa Khan', 6, 'A', 4, 2026, 'Abdul Latif Khan', 'Rubina Akter', 'House 9, Road 21, Moilapota, Khulna', 'A-', '01500506816', 'Attentive in class and regular in attendance.'),
('S202606A05', 'Sourav Roy', 6, 'A', 5, 2026, 'Ashok Roy', 'Anjali Roy', 'House 26, Road 1, Shibbari, Khulna', 'O+', '01600514735', 'Very good handwriting; should read more English.'),
('S202606A06', 'Ishrat Chowdhury', 6, 'A', 6, 2026, 'Mizanur Chowdhury', 'Jesmin Begum', 'House 43, Road 6, Sonadanga, Khulna', 'O-', '01700522654', 'Should improve punctuality.'),
('S202606A07', 'Junaid Chowdhury', 6, 'A', 7, 2026, 'Delwar Chowdhury', 'Farida Akter', 'House 60, Road 11, Moilapota, Khulna', 'B+', '01800530573', 'Needs more practice in Mathematics.'),
('S202606A08', 'Priya Saha', 6, 'A', 8, 2026, 'Subrata Saha', 'Shefali Saha', 'House 77, Road 16, Shibbari, Khulna', 'O+', '01900538492', 'Active in sports; must balance study time.'),
('S202606A09', 'Rafsan Haque', 6, 'A', 9, 2026, 'Shahidul Haque', 'Parveen Begum', 'House 94, Road 21, Sonadanga, Khulna', 'AB+', '01300546411', 'Helpful to classmates; consistent performer.'),
('S202606A10', 'Nishat Uddin', 6, 'A', 10, 2026, 'Mizanur Uddin', 'Nasrin Akter', 'House 111, Road 1, Moilapota, Khulna', 'A+', '01500554330', 'Shows leadership in group activities.'),
('S202606B01', 'Ovi Gomes', 6, 'B', 1, 2026, 'Peter Gomes', 'Agnes Gomes', 'House 8, Road 6, Shibbari, Khulna', 'B-', '01600562249', 'Curious and asks good questions in science.'),
('S202606B02', 'Puja Dey', 6, 'B', 2, 2026, 'Subrata Dey', 'Mala Dey', 'House 25, Road 11, Sonadanga, Khulna', 'A+', '01700570168', 'Attentive in class and regular in attendance.'),
('S202606B03', 'Siam Mia', 6, 'B', 3, 2026, 'Shahidul Mia', 'Rehana Akter', 'House 42, Road 16, Moilapota, Khulna', 'AB-', '01800578087', 'Very good handwriting; should read more English.'),
('S202606B04', 'Shreya Das', 6, 'B', 4, 2026, 'Pradip Das', 'Kalpana Das', 'House 59, Road 21, Shibbari, Khulna', 'O+', '01900586006', 'Should improve punctuality.'),
('S202606B05', 'Mahir Hossain', 6, 'B', 5, 2026, 'Delwar Hossain', 'Salma Begum', 'House 76, Road 1, Sonadanga, Khulna', 'B+', '01300593925', 'Needs more practice in Mathematics.'),
('S202606B06', 'Zara Ahmed', 6, 'B', 6, 2026, 'Abdul Latif Ahmed', 'Rubina Akter', 'House 93, Road 6, Moilapota, Khulna', 'A-', '01500601844', 'Active in sports; must balance study time.'),
('S202606B07', 'Michael Baroi', 6, 'B', 7, 2026, 'Peter Baroi', 'Agnes Baroi', 'House 110, Road 11, Shibbari, Khulna', 'O+', '01600609763', 'Helpful to classmates; consistent performer.'),
('S202606B08', 'Tahsin Islam', 6, 'B', 8, 2026, 'Mizanur Islam', 'Jesmin Begum', 'House 7, Road 16, Sonadanga, Khulna', 'O-', '01700617682', 'Shows leadership in group activities.'),
('S202606B09', 'Shanto Mondal', 6, 'B', 9, 2026, 'Amal Mondal', 'Chandana Mondal', 'House 24, Road 21, Moilapota, Khulna', 'B+', '01800625601', 'Curious and asks good questions in science.'),
('S202606B10', 'Barsha Mallick', 6, 'B', 10, 2026, 'Subrata Mallick', 'Shefali Mallick', 'House 41, Road 1, Shibbari, Khulna', 'O+', '01900633520', 'Attentive in class and regular in attendance.'),

-- Class 7
('S202607A01', 'Tushar Mallick', 7, 'A', 1, 2026, 'Ashok Mallick', 'Sharmila Mallick', 'House 58, Road 6, Sonadanga, Khulna', 'AB+', '01300641439', 'Very good handwriting; should read more English.'),
('S202607A02', 'Nusrat Haque', 7, 'A', 2, 2026, 'Mizanur Haque', 'Nasrin Akter', 'House 75, Road 11, Moilapota, Khulna', 'A+', '01500649358', 'Should improve punctuality.'),
('S202607A03', 'Robin Rozario', 7, 'A', 3, 2026, 'Peter Rozario', 'Agnes Rozario', 'House 92, Road 16, Shibbari, Khulna', 'B-', '01600657277', 'Needs more practice in Mathematics.'),
('S202607A04', 'Tasnim Uddin', 7, 'A', 4, 2026, 'Abdul Latif Uddin', 'Rokeya Begum', 'House 109, Road 21, Sonadanga, Khulna', 'A+', '01700665196', 'Active in sports; must balance study time.'),
('S202607A05', 'Arnab Ghosh', 7, 'A', 5, 2026, 'Ashok Ghosh', 'Sabita Ghosh', 'House 6, Road 1, Moilapota, Khulna', 'AB-', '01800673115', 'Helpful to classmates; consistent performer.'),
('S202607A06', 'Mim Mia', 7, 'A', 6, 2026, 'Mizanur Mia', 'Shahnaz Khatun', 'House 23, Road 6, Shibbari, Khulna', 'O+', '01900681034', 'Shows leadership in group activities.'),
('S202607A07', 'Mahin Mia', 7, 'A', 7, 2026, 'Delwar Mia', 'Salma Begum', 'House 40, Road 11, Sonadanga, Khulna', 'B+', '01300688953', 'Curious and asks good questions in science.'),
('S202607A08', 'Ankita Das', 7, 'A', 8, 2026, 'Subrata Das', 'Gita Das', 'House 57, Road 16, Moilapota, Khulna', 'A-', '01500696872', 'Attentive in class and regular in attendance.'),
('S202607A09', 'Nayeem Hossain', 7, 'A', 9, 2026, 'Shahidul Hossain', 'Shirin Khatun', 'House 74, Road 21, Shibbari, Khulna', 'O+', '01600704791', 'Very good handwriting; should read more English.'),
('S202607A10', 'Lamia Ahmed', 7, 'A', 10, 2026, 'Mizanur Ahmed', 'Jesmin Begum', 'House 91, Road 1, Sonadanga, Khulna', 'O-', '01700712710', 'Should improve punctuality.'),
('S202607B01', 'Peter Rozario', 7, 'B', 1, 2026, 'Peter Rozario', 'Cecilia Rozario', 'House 108, Road 6, Moilapota, Khulna', 'B+', '01800720629', 'Needs more practice in Mathematics.'),
('S202607B02', 'Rupa Mondal', 7, 'B', 2, 2026, 'Subrata Mondal', 'Shefali Mondal', 'House 5, Road 11, Shibbari, Khulna', 'O+', '01900728548', 'Active in sports; must balance study time.'),
('S202607B03', 'Fahim Islam', 7, 'B', 3, 2026, 'Shahidul Islam', 'Parveen Begum', 'House 22, Road 16, Sonadanga, Khulna', 'AB+', '01300736467', 'Helpful to classmates; consistent performer.'),
('S202607B04', 'Mou Roy', 7, 'B', 4, 2026, 'Pradip Roy', 'Rita Roy', 'House 39, Road 21, Moilapota, Khulna', 'A+', '01500744386', 'Shows leadership in group activities.'),
('S202607B05', 'Rakib Khan', 7, 'B', 5, 2026, 'Delwar Khan', 'Dilara Khatun', 'House 56, Road 1, Shibbari, Khulna', 'B-', '01600752305', 'Curious and asks good questions in science.'),
('S202607B06', 'Tania Chowdhury', 7, 'B', 6, 2026, 'Abdul Latif Chowdhury', 'Rokeya Begum', 'House 73, Road 6, Sonadanga, Khulna', 'A+', '01700760224', 'Attentive in class and regular in attendance.'),
('S202607B07', 'Joseph Sarkar', 7, 'B', 7, 2026, 'Peter Sarkar', 'Cecilia Sarkar', 'House 90, Road 11, Moilapota, Khulna', 'AB-', '01800768143', 'Very good handwriting; should read more English.'),
('S202607B08', 'Anika Karim', 7, 'B', 8, 2026, 'Mizanur Karim', 'Shahnaz Khatun', 'House 107, Road 16, Shibbari, Khulna', 'O+', '01900776062', 'Should improve punctuality.'),
('S202607B09', 'Pritom Halder', 7, 'B', 9, 2026, 'Amal Halder', 'Kakoli Halder', 'House 4, Road 21, Sonadanga, Khulna', 'B+', '01300783981', 'Needs more practice in Mathematics.'),
('S202607B10', 'Priya Dey', 7, 'B', 10, 2026, 'Subrata Dey', 'Gita Dey', 'House 21, Road 1, Moilapota, Khulna', 'A-', '01500791900', 'Active in sports; must balance study time.'),

-- Class 8
('S202608A01', 'Shuvo Dey', 8, 'A', 1, 2026, 'Ashok Dey', 'Anjali Dey', 'House 38, Road 6, Shibbari, Khulna', 'O+', '01600799819', 'Helpful to classmates; consistent performer.'),
('S202608A02', 'Jannat Hossain', 8, 'A', 2, 2026, 'Mizanur Hossain', 'Jesmin Begum', 'House 55, Road 11, Sonadanga, Khulna', 'O-', '01700807738', 'Shows leadership in group activities.'),
('S202608A03', 'Ovi Baroi', 8, 'A', 3, 2026, 'Peter Baroi', 'Cecilia Baroi', 'House 72, Road 16, Moilapota, Khulna', 'B+', '01800815657', 'Curious and asks good questions in science.'),
('S202608A04', 'Raisa Ahmed', 8, 'A', 4, 2026, 'Abdul Latif Ahmed', 'Hasina Khatun', 'House 89, Road 21, Shibbari, Khulna', 'O+', '01900823576', 'Attentive in class and regular in attendance.'),
('S202608A05', 'Rohan Sarkar', 8, 'A', 5, 2026, 'Ashok Sarkar', 'Sharmila Sarkar', 'House 106, Road 1, Sonadanga, Khulna', 'AB+', '01300831495', 'Very good handwriting; should read more English.'),
('S202608A06', 'Ishrat Islam', 8, 'A', 6, 2026, 'Mizanur Islam', 'Nasrin Akter', 'House 3, Road 6, Moilapota, Khulna', 'A+', '01500839414', 'Should improve punctuality.'),
('S202608A07', 'Junaid Islam', 8, 'A', 7, 2026, 'Delwar Islam', 'Dilara Khatun', 'House 20, Road 11, Shibbari, Khulna', 'B-', '01600847333', 'Needs more practice in Mathematics.'),
('S202608A08', 'Moumita Roy', 8, 'A', 8, 2026, 'Subrata Roy', 'Mala Roy', 'House 37, Road 16, Sonadanga, Khulna', 'A+', '01700855252', 'Active in sports; must balance study time.'),
('S202608A09', 'Rafsan Khan', 8, 'A', 9, 2026, 'Shahidul Khan', 'Rehana Akter', 'House 54, Road 21, Moilapota, Khulna', 'AB-', '01800863171', 'Helpful to classmates; consistent performer.'),
('S202608A10', 'Nishat Chowdhury', 8, 'A', 10, 2026, 'Mizanur Chowdhury', 'Shahnaz Khatun', 'House 71, Road 1, Shibbari, Khulna', 'O+', '01900871090', 'Shows leadership in group activities.'),
('S202608B01', 'John Corraya', 8, 'B', 1, 2026, 'Peter Corraya', 'Rosy Corraya', 'House 88, Road 6, Sonadanga, Khulna', 'B+', '01300879009', 'Curious and asks good questions in science.'),
('S202608B02', 'Barsha Halder', 8, 'B', 2, 2026, 'Subrata Halder', 'Gita Halder', 'House 105, Road 11, Moilapota, Khulna', 'A-', '01500886928', 'Attentive in class and regular in attendance.'),
('S202608B03', 'Siam Karim', 8, 'B', 3, 2026, 'Shahidul Karim', 'Shirin Khatun', 'House 2, Road 16, Shibbari, Khulna', 'O+', '01600894847', 'Very good handwriting; should read more English.'),
('S202608B04', 'Oishee Ghosh', 8, 'B', 4, 2026, 'Pradip Ghosh', 'Mitali Ghosh', 'House 19, Road 21, Sonadanga, Khulna', 'O-', '01700902766', 'Should improve punctuality.'),
('S202608B05', 'Mahir Uddin', 8, 'B', 5, 2026, 'Delwar Uddin', 'Farida Akter', 'House 36, Road 1, Moilapota, Khulna', 'B+', '01800910685', 'Needs more practice in Mathematics.'),
('S202608B06', 'Zara Mia', 8, 'B', 6, 2026, 'Abdul Latif Mia', 'Hasina Khatun', 'House 53, Road 6, Shibbari, Khulna', 'O+', '01900918604', 'Active in sports; must balance study time.'),
('S202608B07', 'Daniel D''Costa', 8, 'B', 7, 2026, 'Peter D''Costa', 'Rosy D''Costa', 'House 70, Road 11, Sonadanga, Khulna', 'AB+', '01300926523', 'Helpful to classmates; consistent performer.'),
('S202608B08', 'Tahsin Hossain', 8, 'B', 8, 2026, 'Mizanur Hossain', 'Nasrin Akter', 'House 87, Road 16, Moilapota, Khulna', 'A+', '01500934442', 'Shows leadership in group activities.'),
('S202608B09', 'Dipto Biswas', 8, 'B', 9, 2026, 'Amal Biswas', 'Rina Biswas', 'House 104, Road 21, Shibbari, Khulna', 'B-', '01600942361', 'Curious and asks good questions in science.'),
('S202608B10', 'Ankita Mondal', 8, 'B', 10, 2026, 'Subrata Mondal', 'Mala Mondal', 'House 1, Road 1, Sonadanga, Khulna', 'A+', '01700950280', 'Attentive in class and regular in attendance.'),

-- Class 9
('S202609A01', 'Joy Mondal', 9, 'A', 1, 2026, 'Ashok Mondal', 'Sabita Mondal', 'House 18, Road 6, Moilapota, Khulna', 'AB-', '01800958199', 'Very good handwriting; should read more English.'),
('S202609A02', 'Nusrat Khan', 9, 'A', 2, 2026, 'Mizanur Khan', 'Shahnaz Khatun', 'House 35, Road 11, Shibbari, Khulna', 'O+', '01900966118', 'Should improve punctuality.'),
('S202609A03', 'Peter B. Gomes', 9, 'A', 3, 2026, 'Peter Gomes', 'Rosy Gomes', 'House 52, Road 16, Sonadanga, Khulna', 'B+', '01300974037', 'Needs more practice in Mathematics.'),
('S202609A04', 'Tasnim Chowdhury', 9, 'A', 4, 2026, 'Abdul Latif Chowdhury', 'Rubina Akter', 'House 69, Road 21, Moilapota, Khulna', 'A-', '01500981956', 'Active in sports; must balance study time.'),
('S202609A05', 'Sayan Mallick', 9, 'A', 5, 2026, 'Ashok Mallick', 'Anjali Mallick', 'House 86, Road 1, Shibbari, Khulna', 'O+', '01600989875', 'Helpful to classmates; consistent performer.'),
('S202609A06', 'Mim Karim', 9, 'A', 6, 2026, 'Mizanur Karim', 'Jesmin Begum', 'House 103, Road 6, Sonadanga, Khulna', 'O-', '01700997794', 'Shows leadership in group activities.'),
('S202609A07', 'Mahin Karim', 9, 'A', 7, 2026, 'Delwar Karim', 'Farida Akter', 'House 120, Road 11, Moilapota, Khulna', 'B+', '01801005713', 'Curious and asks good questions in science.'),
('S202609A08', 'Trisha Ghosh', 9, 'A', 8, 2026, 'Subrata Ghosh', 'Shefali Ghosh', 'House 17, Road 16, Shibbari, Khulna', 'O+', '01901013632', 'Attentive in class and regular in attendance.'),
('S202609A09', 'Nayeem Uddin', 9, 'A', 9, 2026, 'Shahidul Uddin', 'Parveen Begum', 'House 34, Road 21, Sonadanga, Khulna', 'AB+', '01301021551', 'Very good handwriting; should read more English.'),
('S202609A10', 'Lamia Mia', 9, 'A', 10, 2026, 'Mizanur Mia', 'Nasrin Akter', 'House 51, Road 1, Moilapota, Khulna', 'A+', '01501029470', 'Should improve punctuality.'),
('S202609B01', 'Robin Sarkar', 9, 'B', 1, 2026, 'Peter Sarkar', 'Agnes Sarkar', 'House 68, Road 6, Shibbari, Khulna', 'B-', '01601037389', 'Needs more practice in Mathematics.'),
('S202609B02', 'Priya Das', 9, 'B', 2, 2026, 'Subrata Das', 'Mala Das', 'House 85, Road 11, Sonadanga, Khulna', 'A+', '01701045308', 'Active in sports; must balance study time.'),
('S202609B03', 'Fahim Ahmed', 9, 'B', 3, 2026, 'Shahidul Ahmed', 'Rehana Akter', 'House 102, Road 16, Moilapota, Khulna', 'AB-', '01801053227', 'Helpful to classmates; consistent performer.'),
('S202609B04', 'Riya Sarkar', 9, 'B', 4, 2026, 'Pradip Sarkar', 'Kalpana Sarkar', 'House 119, Road 21, Shibbari, Khulna', 'O+', '01901061146', 'Shows leadership in group activities.'),
('S202609B05', 'Rakib Rahman', 9, 'B', 5, 2026, 'Delwar Rahman', 'Salma Begum', 'House 16, Road 1, Sonadanga, Khulna', 'B+', '01301069065', 'Curious and asks good questions in science.'),
('S202609B06', 'Tania Islam', 9, 'B', 6, 2026, 'Abdul Latif Islam', 'Rubina Akter', 'House 33, Road 6, Moilapota, Khulna', 'A-', '01501076984', 'Attentive in class and regular in attendance.'),
('S202609B07', 'Samuel Corraya', 9, 'B', 7, 2026, 'Peter Corraya', 'Agnes Corraya', 'House 50, Road 11, Shibbari, Khulna', 'O+', '01601084903', 'Very good handwriting; should read more English.'),
('S202609B08', 'Anika Khan', 9, 'B', 8, 2026, 'Mizanur Khan', 'Jesmin Begum', 'House 67, Road 16, Sonadanga, Khulna', 'O-', '01701092822', 'Should improve punctuality.'),
('S202609B09', 'Mithun Roy', 9, 'B', 9, 2026, 'Amal Roy', 'Chandana Roy', 'House 84, Road 21, Moilapota, Khulna', 'B+', '01801100741', 'Needs more practice in Mathematics.'),
('S202609B10', 'Moumita B. Halder', 9, 'B', 10, 2026, 'Subrata Halder', 'Shefali Halder', 'House 101, Road 1, Shibbari, Khulna', 'O+', '01901108660', 'Active in sports; must balance study time.'),

-- Class 10
('S202610A01', 'Ridoy Halder', 10, 'A', 1, 2026, 'Ashok Halder', 'Sharmila Halder', 'House 118, Road 6, Sonadanga, Khulna', 'AB+', '01301116579', 'Helpful to classmates; consistent performer.'),
('S202610A02', 'Jannat Uddin', 10, 'A', 2, 2026, 'Mizanur Uddin', 'Nasrin Akter', 'House 15, Road 11, Moilapota, Khulna', 'A+', '01501124498', 'Shows leadership in group activities.'),
('S202610A03', 'John B. Rozario', 10, 'A', 3, 2026, 'Peter Rozario', 'Agnes Rozario', 'House 32, Road 16, Shibbari, Khulna', 'B-', '01601132417', 'Curious and asks good questions in science.'),
('S202610A04', 'Raisa Mia', 10, 'A', 4, 2026, 'Abdul Latif Mia', 'Rokeya Begum', 'House 49, Road 21, Sonadanga, Khulna', 'A+', '01701140336', 'Attentive in class and regular in attendance.'),
('S202610A05', 'Tushar Dey', 10, 'A', 5, 2026, 'Ashok Dey', 'Sabita Dey', 'House 66, Road 1, Moilapota, Khulna', 'AB-', '01801148255', 'Very good handwriting; should read more English.'),
('S202610A06', 'Ishrat Hossain', 10, 'A', 6, 2026, 'Mizanur Hossain', 'Shahnaz Khatun', 'House 83, Road 6, Shibbari, Khulna', 'O+', '01901156174', 'Should improve punctuality.'),
('S202610A07', 'Junaid Ahmed', 10, 'A', 7, 2026, 'Delwar Ahmed', 'Salma Begum', 'House 100, Road 11, Sonadanga, Khulna', 'B+', '01301164093', 'Needs more practice in Mathematics.'),
('S202610A08', 'Joya Sarkar', 10, 'A', 8, 2026, 'Subrata Sarkar', 'Gita Sarkar', 'House 117, Road 16, Moilapota, Khulna', 'A-', '01501172012', 'Active in sports; must balance study time.'),
('S202610A09', 'Rafsan Rahman', 10, 'A', 9, 2026, 'Shahidul Rahman', 'Shirin Khatun', 'House 14, Road 21, Shibbari, Khulna', 'O+', '01601179931', 'Helpful to classmates; consistent performer.'),
('S202610A10', 'Nishat Islam', 10, 'A', 10, 2026, 'Mizanur Islam', 'Jesmin Begum', 'House 31, Road 1, Sonadanga, Khulna', 'O-', '01701187850', 'Shows leadership in group activities.'),
('S202610B01', 'Ovi D''Costa', 10, 'B', 1, 2026, 'Peter D''Costa', 'Cecilia D''Costa', 'House 48, Road 6, Moilapota, Khulna', 'B+', '01801195769', 'Curious and asks good questions in science.'),
('S202610B02', 'Ankita Roy', 10, 'B', 2, 2026, 'Subrata Roy', 'Shefali Roy', 'House 65, Road 11, Shibbari, Khulna', 'O+', '01901203688', 'Attentive in class and regular in attendance.'),
('S202610B03', 'Siam Khan', 10, 'B', 3, 2026, 'Shahidul Khan', 'Parveen Begum', 'House 82, Road 16, Sonadanga, Khulna', 'AB+', '01301211607', 'Very good handwriting; should read more English.'),
('S202610B04', 'Dipa Saha', 10, 'B', 4, 2026, 'Pradip Saha', 'Rita Saha', 'House 99, Road 21, Moilapota, Khulna', 'A+', '01501219526', 'Should improve punctuality.'),
('S202610B05', 'Mahir Haque', 10, 'B', 5, 2026, 'Delwar Haque', 'Dilara Khatun', 'House 116, Road 1, Shibbari, Khulna', 'B-', '01601227445', 'Needs more practice in Mathematics.'),
('S202610B06', 'Zara Karim', 10, 'B', 6, 2026, 'Abdul Latif Karim', 'Rokeya Begum', 'House 13, Road 6, Sonadanga, Khulna', 'A+', '01701235364', 'Active in sports; must balance study time.'),
('S202610B07', 'Michael Sarkar', 10, 'B', 7, 2026, 'Peter Sarkar', 'Cecilia Sarkar', 'House 30, Road 11, Moilapota, Khulna', 'AB-', '01801243283', 'Helpful to classmates; consistent performer.'),
('S202610B08', 'Tahsin Uddin', 10, 'B', 8, 2026, 'Mizanur Uddin', 'Shahnaz Khatun', 'House 47, Road 16, Shibbari, Khulna', 'O+', '01901251202', 'Shows leadership in group activities.'),
('S202610B09', 'Pranto Ghosh', 10, 'B', 9, 2026, 'Amal Ghosh', 'Kakoli Ghosh', 'House 64, Road 21, Sonadanga, Khulna', 'B+', '01301259121', 'Curious and asks good questions in science.'),
('S202610B10', 'Trisha Das', 10, 'B', 10, 2026, 'Subrata Das', 'Gita Das', 'House 81, Road 1, Moilapota, Khulna', 'A-', '01501267040', 'Attentive in class and regular in attendance.');

INSERT INTO exams (name, year, published) VALUES
('Half-Yearly Examination 2025', 2025, TRUE),
('Annual Examination 2025',      2025, TRUE),
('Half-Yearly Examination 2026', 2026, TRUE),
('Annual Examination 2026',      2026, FALSE);   -- teachers still have to enter these marks

-- Random marks for testing. Last year the student was one class lower.
-- Each student gets a fixed "level" so the marks look realistic.
SELECT setseed(0.5);
INSERT INTO results (student_id, exam_id, subject, class, marks)
SELECT st.id, e.id, sub.name, sub.class,
       LEAST(100, GREATEST(10, ROUND(35 + (st.id * 37) % 58 + random() * 28 - 14 + (e.year - 2025) * 3)))
FROM students st
JOIN exams e ON e.published
JOIN subjects sub ON sub.class = st.class - (2026 - e.year);

INSERT INTO achievements (student_id, title, category, year)
SELECT id, 'GPA 5.00 in Half-Yearly Examination', 'academic', 2026 FROM students WHERE student_code = 'S202610A01'
UNION ALL SELECT id, 'Divisional Math Olympiad - Bronze', 'olympiad', 2025 FROM students WHERE student_code = 'S202609A03'
UNION ALL SELECT id, '100 m Sprint - Gold (Annual Sports)', 'sports', 2026 FROM students WHERE student_code = 'S202608B02'
UNION ALL SELECT id, 'Best Speaker - Inter-class Debate', 'cultural', 2026 FROM students WHERE student_code = 'S202607A05'
UNION ALL SELECT id, 'Science Fair - 2nd Place', 'academic', 2025 FROM students WHERE student_code = 'S202609B05';
