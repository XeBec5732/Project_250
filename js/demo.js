// DEMO MODE
// When the Go server is NOT running (for example when you open the site with
// VS Code Live Server), main.js sends every API call here instead.
// It copies what the Go backend does, using the same test data as database/seed.sql.
// Data is saved in the browser (localStorage), so changes stay after a refresh.
// When the Go server IS running, this file is not used and the real database is used.

const DEMO_KEY = "sj-demo-data";

function demoSeed() {
  const teachers = [
    ["Mr. Anthony Gomes", "Headmaster", "English", "M.A. (English), B.Ed."],
    ["Mrs. Shirin Akter", "Senior Teacher", "Bangla", "M.A. (Bangla), B.Ed."],
    ["Mr. Subrata Mondal", "Senior Teacher", "Mathematics", "M.Sc. (Mathematics)"],
    ["Mr. Robin D'Costa", "Assistant Teacher", "English", "M.A. (English)"],
    ["Ms. Nusrat Jahan", "Assistant Teacher", "Physics", "M.Sc. (Physics)"],
    ["Mr. Md. Kamrul Hasan", "Assistant Teacher", "Chemistry", "M.Sc. (Chemistry)"],
    ["Mrs. Lipika Biswas", "Assistant Teacher", "Biology", "M.Sc. (Zoology)"],
    ["Mr. Tapan Kumar Roy", "Assistant Teacher", "ICT", "B.Sc. (CSE)"],
    ["Mr. Abdur Rahim", "Assistant Teacher", "Social Science", "M.S.S. (History)"],
    ["Mr. Joseph Halder", "Sports Teacher", "Physical Education", "B.P.Ed."],
  ].map(([name, designation, subject, qualification], i) => ({ id: i + 1, name, designation, subject, qualification }));

  const activities = [
    ["Debate Club", "Club", "Students practise public speaking and take part in inter-school debate competitions.", "Every Sunday, 2:30 pm"],
    ["Science Club", "Club", "Hands-on experiments, science fair projects and preparation for olympiads.", "Every Tuesday, 2:30 pm"],
    ["Football & Cricket", "Sports", "Regular practice on the school ground and the yearly inter-house tournament.", "Daily, after classes"],
    ["Scouting", "Service", "Discipline, teamwork and community service through the school scout troop.", "Every Thursday, 3:00 pm"],
    ["Cultural Programme", "Cultural", "Music, recitation and drama for national days and the annual cultural week.", "Before national days"],
    ["ICT & Coding Club", "Club", "Basic programming, typing and safe use of the internet in the computer lab.", "Every Monday, 2:30 pm"],
  ].map(([title, category, description, schedule], i) => ({ id: i + 1, title, category, description, schedule }));

  const daysAgo = (d) => new Date(Date.now() - d * 86400000).toISOString();
  const notices = [
    ["Half Yearly Examination results published", "Students can now log in with their Student ID to see their marks and GPA.", true, 1],
    ["Annual Sports Day 2026", "The annual sports day will be held on the school ground. All students must attend in sports uniform.", false, 4],
    ["Victory Day celebration", "A cultural programme will be held in the auditorium on 16 December. Parents are invited.", false, 7],
    ["Admission for 2027 session", "Admission forms for Class 1 to Class 9 are available at the school office.", true, 10],
    ["Winter vacation", "The school will remain closed for winter vacation from 20 December to 31 December.", false, 14],
  ].map(([title, body, important, d], i) => ({ id: i + 1, title, body, important, created_at: daysAgo(d) }));

  const students = [
    ["2026001", "Arif Hossain", 10, "A", 1, "Md. Jamal Hossain"], ["2026002", "Sadia Rahman", 10, "A", 2, "Abdur Rahman"],
    ["2026003", "Rafid Ahmed", 10, "A", 3, "Kabir Ahmed"], ["2026004", "Maria Gomes", 10, "B", 1, "Peter Gomes"],
    ["2026005", "Tanvir Islam", 10, "B", 2, "Rafiqul Islam"], ["2026006", "Nabila Chowdhury", 10, "B", 3, "Faruk Chowdhury"],
    ["2026007", "Shuvo Das", 9, "A", 1, "Nikhil Das"], ["2026008", "Ayesha Siddiqua", 9, "A", 2, "Abu Bakar Siddique"],
    ["2026009", "Joy Sarkar", 9, "A", 3, "Bimal Sarkar"], ["2026010", "Farhana Akter", 9, "B", 1, "Mizanur Rahman"],
  ].map(([student_id, name, cls, section, roll, guardian], i) => ({
    id: i + 1, student_id, name, class: cls, section, roll, guardian, phone: "0171100000" + (i + 1), password: "student123",
  }));

  // Same formula as seed.sql, so demo marks match the real database
  const results = [];
  const exams = ["First Term 2026", "Half Yearly 2026"];
  const subjects = ["Bangla", "English", "Mathematics", "Physics", "Chemistry", "ICT"];
  students.forEach(s => exams.forEach((exam, e) => subjects.forEach((subject, n) => {
    results.push({ id: results.length + 1, student_id: s.id, exam, subject, marks: 45 + (s.id * 17 + (n + 1) * 23 + (e + 1) * 11) % 55 });
  })));

  return { teachers, activities, notices, students, results, nextId: 1000, session: null };
}

let demo = JSON.parse(localStorage.getItem(DEMO_KEY) || "null") || demoSeed();
const demoSave = () => localStorage.setItem(DEMO_KEY, JSON.stringify(demo));

// Same grading as helpers.go
function demoGrade(marks) {
  const table = [[80, "A+", 5], [70, "A", 4], [60, "A-", 3.5], [50, "B", 3], [40, "C", 2], [33, "D", 1]];
  for (const [min, g, p] of table) if (marks >= min) return [g, p];
  return ["F", 0];
}

function demoExamResults(studentId) {
  const exams = [];
  demo.results.filter(r => r.student_id === studentId)
    .sort((a, b) => a.exam.localeCompare(b.exam) || a.id - b.id)
    .forEach(r => {
      if (!exams.length || exams[exams.length - 1].exam !== r.exam) exams.push({ exam: r.exam, subjects: [], total: 0 });
      const [grade, point] = demoGrade(r.marks);
      const e = exams[exams.length - 1];
      e.subjects.push({ id: r.id, subject: r.subject, marks: r.marks, grade, point });
      e.total += r.marks;
    });
  exams.forEach(e => {
    const failed = e.subjects.some(s => s.point === 0);
    const gpa = failed ? 0 : e.subjects.reduce((sum, s) => sum + s.point, 0) / e.subjects.length;
    e.gpa = Math.round(gpa * 100) / 100;
    e.grade = gpa >= 5 ? "A+" : gpa >= 4 ? "A" : gpa >= 3.5 ? "A-" : gpa >= 3 ? "B" : gpa >= 2 ? "C" : gpa >= 1 ? "D" : "F";
  });
  return exams;
}

// demoApi answers one API call, like the Go handlers do
function demoApi(url, method, data) {
  showDemoBadge();
  const path = url.split("?")[0];
  const query = new URLSearchParams(url.split("?")[1] || "");
  const fail = (message) => { throw new Error(message); };
  const isAdmin = demo.session?.role === "admin";

  // public
  if (method === "GET" && path === "/api/teachers") return demo.teachers;
  if (method === "GET" && path === "/api/activities") return demo.activities;
  if (method === "GET" && path === "/api/notices") {
    const sorted = [...demo.notices].sort((a, b) => b.created_at.localeCompare(a.created_at));
    return sorted.slice(0, Number(query.get("limit")) || 100);
  }

  // login / logout
  if (path === "/api/login") {
    if (data.role === "admin" && data.username === "admin" && data.password === "admin123") demo.session = { role: "admin", id: 1 };
    else {
      const s = demo.students.find(s => s.student_id === data.username && s.password === data.password);
      if (data.role !== "student" || !s) fail("Wrong ID or password");
      demo.session = { role: "student", id: s.id };
    }
    demoSave();
    return { role: data.role };
  }
  if (path === "/api/logout") { demo.session = null; demoSave(); return { message: "Logged out" }; }

  // student
  if (path === "/api/student/result") {
    if (demo.session?.role !== "student") fail("Please log in");
    const { password, ...s } = demo.students.find(s => s.id === demo.session.id);
    return { student: s, exams: demoExamResults(s.id) };
  }

  // admin
  if (!path.startsWith("/api/admin/")) fail("Not found");
  if (!isAdmin) fail("Please log in");
  const [, , , table, id] = path.split("/"); // "/api/admin/students/5" -> table "students", id "5"

  if (method === "DELETE") {
    demo[table] = demo[table].filter(row => row.id !== Number(id));
    if (table === "students") demo.results = demo.results.filter(r => r.student_id !== Number(id));
    demoSave();
    return { message: "Deleted" };
  }
  if (table === "stats") {
    return { students: demo.students.length, teachers: demo.teachers.length, notices: demo.notices.length, activities: demo.activities.length };
  }
  if (table === "students" && method === "GET") return demo.students.map(({ password, ...s }) => s);

  if (table === "results" && method === "GET") {
    const s = demo.students.find(s => s.student_id === query.get("student")) || fail("No student with this ID");
    return { student: s, exams: demoExamResults(s.id) };
  }
  if (table === "results") {
    const s = demo.students.find(s => s.student_id === data.student_id) || fail("No student with this ID");
    if (data.marks < 0 || data.marks > 100) fail("Fill in exam, subject and marks (0-100)");
    const old = demo.results.find(r => r.student_id === s.id && r.exam === data.exam && r.subject === data.subject);
    if (old) old.marks = data.marks;
    else demo.results.push({ id: demo.nextId++, student_id: s.id, exam: data.exam, subject: data.subject, marks: data.marks });
    demoSave();
    return { message: "Marks saved" };
  }

  // add a student, teacher, notice or activity
  const row = { ...data, id: demo.nextId++ };
  if (table === "students") {
    if (demo.students.some(s => s.student_id === data.student_id) || !(row.class >= 1 && row.class <= 10)) fail("Could not add student. The Student ID may already exist or the class is not 1-10.");
    row.section = (row.section || "").toUpperCase();
    row.password = data.password || "student123";
  }
  if (table === "notices") row.created_at = new Date().toISOString();
  demo[table].push(row);
  demoSave();
  const names = { students: "Student added", teachers: "Teacher added", notices: "Notice published", activities: "Activity added" };
  return { message: names[table] };
}

// Small label in the corner so you know the site is in demo mode
function showDemoBadge() {
  if (document.getElementById("demo-badge")) return;
  const badge = document.createElement("div");
  badge.id = "demo-badge";
  badge.title = "The Go server is not running, so data is saved in this browser only. Click to reset.";
  badge.textContent = "Demo mode · reset data";
  badge.style.cssText = "position:fixed;bottom:16px;right:16px;z-index:50;background:#13203a;color:#fff;font:500 12px Inter,sans-serif;padding:8px 14px;border-radius:999px;cursor:pointer;opacity:.85";
  badge.onclick = () => { localStorage.removeItem(DEMO_KEY); location.reload(); };
  document.body.appendChild(badge);
}
