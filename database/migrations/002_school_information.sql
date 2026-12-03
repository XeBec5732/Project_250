-- 002_school_information.sql
-- Verified (or neutrally worded) base information. Sources: research/sources.md
-- Anything unverified is left empty and can be filled from Admin → School Info.

INSERT INTO school_information (
    id, name, name_bn, motto, established_year, address, phone, email,
    logo_url, hero_image_url, welcome_title, intro, history, milestones, mission, vision, philosophy,
    campus_info, academic_environment, notable_alumni,
    principal_name, principal_title, principal_message,
    admission_open, admission_intro, admission_eligibility, admission_classes,
    admission_procedure, admission_documents, admission_dates, admission_faqs, disclaimer
) VALUES (
    1,
    'St. Joseph''s High School, Khulna',
    'সেন্ট জোসেফ্স উচ্চ বিদ্যালয়, খুলনা',
    '',                                   -- motto: not verified
    1940,
    'Ahsan Ahmad Road, Khulna, Bangladesh',
    '',                                   -- phone: not verified
    '',                                   -- email: not verified
    '/assets/logo/logo.svg',
    '/assets/images/hero-campus.svg',
    'A school of learning and character in the heart of Khulna since 1940',
    'St. Joseph''s High School is a Bengali-medium high school on Ahsan Ahmad Road in central Khulna, beside St. Joseph''s Cathedral. Founded by Catholic missionaries, it opened its doors on 6 January 1940 and has educated generations of students from every faith and background in the city.',
    E'In 1936 a decision was taken to establish a Bengali-medium school in the heart of Khulna city on Ahsan Ahmad Road. The first headmaster took charge on 18 December 1939, and the school formally began on 6 January 1940 with 7 teachers and 40 students, named after Saint Joseph.\nClasses 1 to 6 were offered in the first year. Class 7 followed in 1941, Class 8 in 1942 and Class 10 in 1944. In 1943 the school was recognised by the University of Calcutta. In its first Entrance (Matriculation) examination in 1945, 4 of 8 candidates passed; in 1946, 15 of 17 passed with credit.\nIn December 2015 thousands of former students, teachers and guests gathered to celebrate the school''s 75th anniversary.',
    E'1936 :: Decision taken to found a Bengali-medium school on Ahsan Ahmad Road\n1939 :: First headmaster takes charge (18 December)\n1940 :: School opens on 6 January with 7 teachers and 40 students (Classes 1–6)\n1941 :: Class 7 introduced\n1942 :: Class 8 introduced\n1943 :: Recognised by the University of Calcutta\n1944 :: Class 10 introduced\n1945 :: First Entrance (Matriculation) examination: 4 of 8 pass\n1946 :: 15 of 17 candidates pass with credit\n2015 :: 75th anniversary celebrated by thousands of alumni and guests',
    'To provide quality, values-based education that helps every student grow in knowledge, discipline and service to society.',
    'To be a school where students of every background learn together, think independently and lead lives of integrity.',
    'We believe education forms both the mind and the character. Teachers guide students through sound academics, co-curricular activities and a culture of respect for one another.',
    'The campus sits on Ahsan Ahmad Road in central Khulna, with Babu Khan Road to the east and St. Joseph''s Cathedral to the north. Publicly reported facilities include an academic building, an auditorium and a Shaheed Minar.',
    'The school runs in a single shift and offers Bengali-medium secondary education. Students take part in cultural programmes, science and technology activities and Scouting alongside their studies.',
    E'Tanvir Mokammel — film director\nKazi Habibul Awal — former Chief Election Commissioner\nSheikh Fazlul Karim Selim — politician\n(Source: Wikipedia; listed for historical interest only.)',
    '', '', '',                            -- principal: not verified (filled by demo seed / admin)
    FALSE,
    'Admission information for the coming academic year is published by the school office. Use the inquiry form below and the school will contact you. Official dates, seats and fees are announced only through the Notice Board.',
    E'Eligibility is set by the school for each class and announced in the admission notice.\nApplicants must meet the age requirement published for the class applied for.',
    '',
    E'Read the latest admission notice on the Notice Board.\nSubmit the online inquiry form or collect the form from the school office.\nAttend the admission test or interview if announced.\nComplete enrolment with the required documents.',
    E'Birth registration certificate (copy)\nRecent passport-size photographs\nTransfer certificate / last result sheet from the previous school (if applicable)\nGuardian''s national ID card (copy)',
    E'Admission notice :: Published on the Notice Board\nForm distribution :: To be announced\nAdmission test :: To be announced',
    E'How do I know when admission opens? :: Watch the Notice Board on this website; the admission notice lists all dates.\nIs the online form a final application? :: No. It is an inquiry; the school office contacts you with next steps.\nWhere are fees published? :: Fees are announced by the school office only. This website does not list fees.',
    'This is a student academic project and is not the official website of St. Joseph''s High School, Khulna. Records marked "Demo" are sample data.'
);

INSERT INTO facilities (title, description, image_url, display_order, is_verified) VALUES
('Academic Building', 'The main academic building houses the classrooms of the school.', '/assets/gallery/campus.svg', 1, TRUE),
('Auditorium', 'An auditorium used for assemblies, cultural programmes and prize-giving ceremonies.', '/assets/gallery/cultural.svg', 2, TRUE),
('Shaheed Minar', 'A Shaheed Minar on campus where students pay tribute on 21 February and other national days.', '/assets/gallery/shaheed-minar.svg', 3, TRUE);
