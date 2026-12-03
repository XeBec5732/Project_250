// teacher.js - teacher panel: students, marks and exams

const main = document.getElementById("main");
const title = document.getElementById("title");
let exams = [];

function message(text, ok) {
  return `<div class="message ${ok ? "success" : "error"}">${safe(text)}</div>`;
}

function classOptions(selected) {
  let html = "";
  for (let c = 3; c <= 10; c++) html += `<option value="${c}" ${c == selected ? "selected" : ""}>Class ${c}</option>`;
  return html;
}

// ---------- dashboard: average marks of each class ----------
async function showDashboard() {
  title.textContent = "Dashboard";
  exams = await api("GET", "/api/teacher/exams");
  const withMarks = exams.filter(e => e.marks_entered > 0);
  main.innerHTML = `
    <div class="stat-cards">
      <div class="card"><b id="total-students">-</b>Students</div>
      <div class="card"><b>${exams.length}</b>Exams</div>
      <div class="card"><b>${exams.filter(e => e.published).length}</b>Published results</div>
      <div class="card"><b>${exams.filter(e => !e.published).length}</b>Not published yet</div>
    </div>
    <div class="card">
      <h3>Average marks of each class</h3>
      <select id="dash-exam" style="width:auto">${withMarks.map(e => `<option value="${e.id}">${safe(e.name)}</option>`).join("")}</select>
      <div id="dash-chart"></div>
    </div>`;

  const students = await api("GET", "/api/teacher/students");
  document.getElementById("total-students").textContent = students.length;

  const drawChart = async () => {
    const examId = document.getElementById("dash-exam").value;
    const summary = await api("GET", "/api/teacher/summary?exam=" + examId);
    barChart(document.getElementById("dash-chart"), summary.map(s => ({ label: "Class " + s.class, value: s.average })), 100);
  };
  document.getElementById("dash-exam").onchange = drawChart;
  if (withMarks.length) drawChart();
}

// ---------- students ----------
let students = [];

async function showStudents() {
  title.textContent = "Students";
  main.innerHTML = `
    <div class="filters">
      <select id="f-class"><option value="">All classes</option>${classOptions(7)}</select>
      <select id="f-section"><option value="">All sections</option><option selected>A</option><option>B</option><option>C</option></select>
      <input id="f-search" placeholder="Search name or student ID">
      <button class="btn" onclick="openStudentForm(null)">+ Add student</button>
    </div>
    <div id="student-table"></div>`;
  document.getElementById("f-class").onchange = loadStudents;
  document.getElementById("f-section").onchange = loadStudents;
  document.getElementById("f-search").oninput = loadStudents;
  loadStudents();
}

async function loadStudents() {
  const cls = document.getElementById("f-class").value;
  const section = document.getElementById("f-section").value;
  const search = document.getElementById("f-search").value;
  students = await api("GET", `/api/teacher/students?class=${cls}&section=${section}&search=${encodeURIComponent(search)}`);

  document.getElementById("student-table").innerHTML = `<p class="muted">${students.length} students</p>
    <table><tr><th>Roll</th><th>Student ID</th><th>Name</th><th>Class</th><th>Father</th><th>Blood</th><th></th></tr>
    ${students.map((s, i) => `<tr>
      <td>${s.roll}</td><td>${safe(s.student_code)}</td><td>${safe(s.name)}</td><td>${s.class} ${s.section}</td>
      <td>${safe(s.father_name)}</td><td>${safe(s.blood_group)}</td>
      <td>
        <button class="btn btn-small btn-blue" onclick="viewStudent(${s.id})">View</button>
        <button class="btn btn-small btn-gray" onclick="openStudentForm(${i})">Edit</button>
        <button class="btn btn-small" onclick="deleteStudent(${s.id})">Delete</button>
      </td></tr>`).join("")}
    </table>`;
}

function openStudentForm(index) {
  const s = index === null ? { class: 3, section: "A", session: 2026 } : students[index];
  const bloodGroups = ["", "A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"];
  document.getElementById("popup-box").innerHTML = `
    <h2>${index === null ? "Add Student" : "Edit " + safe(s.name)}</h2>
    <div id="form-message"></div>
    <form id="student-form">
      <label>Full name *</label><input name="name" value="${safe(s.name)}">
      <div class="two-cols" style="gap:10px">
        <div><label>Class *</label><select name="class">${classOptions(s.class)}</select></div>
        <div><label>Section *</label><select name="section">${["A", "B", "C"].map(x => `<option ${x === s.section ? "selected" : ""}>${x}</option>`).join("")}</select></div>
        <div><label>Roll *</label><input type="number" name="roll" value="${s.roll || ""}"></div>
        <div><label>Session *</label><input type="number" name="session" value="${s.session}"></div>
      </div>
      <label>Father's name</label><input name="father_name" value="${safe(s.father_name)}">
      <label>Mother's name</label><input name="mother_name" value="${safe(s.mother_name)}">
      <label>Address</label><input name="address" value="${safe(s.address)}">
      <div class="two-cols" style="gap:10px">
        <div><label>Blood group</label><select name="blood_group">${bloodGroups.map(b => `<option ${b === s.blood_group ? "selected" : ""}>${b}</option>`).join("")}</select></div>
        <div><label>Guardian phone</label><input name="phone" value="${safe(s.phone)}"></div>
      </div>
      <label>Teacher's comments</label><textarea name="comments">${safe(s.comments)}</textarea>
      ${index === null ? '<p class="muted">New students get the password <b>student123</b>. You can change it from "View".</p>' : ""}
      <button class="btn">Save</button>
      <button type="button" class="btn btn-gray" onclick="closePopup()">Cancel</button>
    </form>`;
  document.getElementById("popup").classList.add("show");

  document.getElementById("student-form").onsubmit = async function (event) {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(this));
    data.class = Number(data.class);
    data.roll = Number(data.roll);
    data.session = Number(data.session);
    try {
      if (index === null) {
        const added = await api("POST", "/api/teacher/students", data);
        alert("Student added. Login ID: " + added.student_code);
      } else {
        await api("PUT", "/api/teacher/students/" + s.id, data);
      }
      closePopup();
      loadStudents();
    } catch (error) {
      document.getElementById("form-message").innerHTML = message(error.message);
    }
  };
}

async function deleteStudent(id) {
  if (!confirm("Delete this student and all of his/her results?")) return;
  await api("DELETE", "/api/teacher/students/" + id);
  loadStudents();
}

// student details with results and achievements
async function viewStudent(id) {
  const data = await api("GET", "/api/teacher/students/" + id);
  const s = data.student;
  document.getElementById("popup-box").innerHTML = `
    <h2>${safe(s.name)}</h2>
    <p class="muted">${safe(s.student_code)} · Class ${s.class} ${s.section} · Roll ${s.roll} · Session ${s.session}</p>
    <table>
      <tr><th>Father</th><td>${safe(s.father_name)}</td></tr>
      <tr><th>Mother</th><td>${safe(s.mother_name)}</td></tr>
      <tr><th>Address</th><td>${safe(s.address)}</td></tr>
      <tr><th>Blood group</th><td>${safe(s.blood_group)}</td></tr>
      <tr><th>Phone</th><td>${safe(s.phone)}</td></tr>
      <tr><th>Comments</th><td>${safe(s.comments)}</td></tr>
    </table>

    <h3 style="margin-top:20px">Results</h3>
    <table><tr><th>Exam</th><th>Class</th><th>Total</th><th>GPA</th><th>Grade</th><th>Position</th></tr>
      ${data.results.map(r => `<tr><td>${safe(r.exam_name)}</td><td>${r.class}</td><td>${r.total}</td><td>${r.gpa.toFixed(2)}</td><td>${r.grade}</td><td>${r.position}</td></tr>`).join("")}
    </table>

    <h3 style="margin-top:20px">Achievements</h3>
    ${data.achievements.map(a => `<p>🏅 ${safe(a.title)} (${a.year}) <button class="btn btn-small btn-gray" onclick="deleteAchievement(${a.id}, ${id})">Remove</button></p>`).join("") || "<p>None yet.</p>"}
    <form id="ach-form" class="filters">
      <input name="title" placeholder="New achievement title">
      <select name="category"><option>academic</option><option>sports</option><option>olympiad</option><option>cultural</option></select>
      <input name="year" type="number" value="2026" style="max-width:90px">
      <button class="btn btn-small">Add</button>
    </form>

    <h3>Login password</h3>
    <form id="pw-form" class="filters">
      <input name="password" type="password" placeholder="New password for this student">
      <button class="btn btn-small btn-blue">Set password</button>
    </form>
    <button class="btn btn-gray" onclick="closePopup()">Close</button>`;
  document.getElementById("popup").classList.add("show");

  document.getElementById("ach-form").onsubmit = async function (event) {
    event.preventDefault();
    const a = Object.fromEntries(new FormData(this));
    await api("POST", "/api/teacher/achievements", { student_id: id, title: a.title, category: a.category, year: Number(a.year) });
    viewStudent(id);
  };
  document.getElementById("pw-form").onsubmit = async function (event) {
    event.preventDefault();
    try {
      await api("PUT", "/api/teacher/students/" + id + "/password", { password: this.password.value });
      alert("Password changed");
      this.reset();
    } catch (error) {
      alert(error.message);
    }
  };
}

async function deleteAchievement(achievementId, studentId) {
  await api("DELETE", "/api/teacher/achievements/" + achievementId);
  viewStudent(studentId);
}

// ---------- marks entry ----------
async function showMarks() {
  title.textContent = "Enter Marks";
  exams = await api("GET", "/api/teacher/exams");
  main.innerHTML = `
    <div class="filters">
      <select id="m-exam">${exams.map(e => `<option value="${e.id}">${safe(e.name)}${e.published ? " (published)" : ""}</option>`).join("")}</select>
      <select id="m-class">${classOptions(7)}</select>
      <select id="m-section"><option>A</option><option>B</option><option>C</option></select>
      <button class="btn btn-blue" onclick="loadMarkSheet()">Show</button>
    </div>
    <div class="card" style="margin-bottom:20px">
      <b>Upload marks from Excel (CSV file)</b>
      <p class="muted">Save your Excel sheet as CSV with three columns: <b>student_code, subject, marks</b><br>
      Example line: <code>S202607A05,Bangla,78</code></p>
      <input type="file" id="csv-file" accept=".csv" style="width:auto">
      <button class="btn btn-small" onclick="uploadCSV()">Upload CSV</button>
    </div>
    <div id="mark-message"></div>
    <div id="mark-sheet"></div>`;
  loadMarkSheet();
}

let sheet = null;

async function loadMarkSheet() {
  const exam = document.getElementById("m-exam").value;
  const cls = document.getElementById("m-class").value;
  const section = document.getElementById("m-section").value;
  sheet = await api("GET", `/api/teacher/marks?exam=${exam}&class=${cls}&section=${section}`);

  let html = `<table><tr><th>Roll</th><th>Name</th>${sheet.subjects.map(s => `<th>${safe(s)}</th>`).join("")}</tr>`;
  for (const st of sheet.students) {
    const marks = sheet.marks[st.id] || {};
    html += `<tr><td>${st.roll}</td><td>${safe(st.name)}</td>`;
    for (const subject of sheet.subjects) {
      const value = marks[subject] !== undefined ? marks[subject] : "";
      html += `<td><input class="marks-input" type="number" min="0" max="100" data-student="${st.id}" data-subject="${safe(subject)}" value="${value}"></td>`;
    }
    html += "</tr>";
  }
  html += "</table>";
  document.getElementById("mark-sheet").innerHTML = sheet.students.length === 0 ? "<p>No students in this class.</p>" :
    html + `<br><button class="btn" onclick="saveMarks()">💾 Save all marks</button>`;
}

async function saveMarks() {
  const marks = [];
  document.querySelectorAll(".marks-input").forEach(input => {
    if (input.value !== "") {
      marks.push({ student_id: Number(input.dataset.student), subject: input.dataset.subject, marks: Number(input.value) });
    }
  });
  try {
    const result = await api("POST", "/api/teacher/marks", { exam_id: Number(document.getElementById("m-exam").value), marks: marks });
    document.getElementById("mark-message").innerHTML = message(result.count + " marks saved", true);
  } catch (error) {
    document.getElementById("mark-message").innerHTML = message(error.message);
  }
}

async function uploadCSV() {
  const file = document.getElementById("csv-file").files[0];
  if (!file) return alert("Choose a CSV file first");
  const form = new FormData();
  form.append("file", file);
  form.append("exam_id", document.getElementById("m-exam").value);
  const response = await fetch("/api/teacher/marks/upload", { method: "POST", body: form });
  const result = await response.json();
  document.getElementById("mark-message").innerHTML = response.ok
    ? message(result.count + " marks uploaded", true) : message(result.error);
  if (response.ok) loadMarkSheet();
}

// ---------- exams ----------
async function showExams() {
  title.textContent = "Exams & Results";
  exams = await api("GET", "/api/teacher/exams");
  main.innerHTML = `
    <form id="exam-form" class="filters">
      <input name="name" placeholder="Exam name, e.g. Test Examination 2026">
      <input name="year" type="number" value="2026" style="max-width:100px">
      <button class="btn">+ Add exam</button>
    </form>
    <p class="muted">Students can see results only after you publish them.</p>
    <table><tr><th>Exam</th><th>Year</th><th>Marks entered</th><th>Status</th><th></th></tr>
    ${exams.map(e => `<tr><td>${safe(e.name)}</td><td>${e.year}</td><td>${e.marks_entered}</td>
      <td>${e.published ? '<span class="tag">Published</span>' : '<span class="tag red">Not published</span>'}</td>
      <td><button class="btn btn-small ${e.published ? "btn-gray" : ""}" onclick="publish(${e.id}, ${!e.published})">${e.published ? "Unpublish" : "Publish"}</button></td></tr>`).join("")}
    </table>`;
  document.getElementById("exam-form").onsubmit = async function (event) {
    event.preventDefault();
    await api("POST", "/api/teacher/exams", { name: this.name.value, year: Number(this.year.value) });
    showExams();
  };
}

async function publish(id, published) {
  await api("PUT", "/api/teacher/exams/" + id, { published: published });
  showExams();
}

// ---------- common ----------
function closePopup() {
  document.getElementById("popup").classList.remove("show");
}

function showPasswordForm() {
  title.textContent = "Change Password";
  main.innerHTML = `<div id="form-message"></div><form id="pw-form" class="card" style="max-width:400px">
    <label>Old password</label><input type="password" name="old_password">
    <label>New password</label><input type="password" name="new_password">
    <button class="btn">Change</button></form>`;
  document.getElementById("pw-form").onsubmit = async function (event) {
    event.preventDefault();
    try {
      await api("PUT", "/api/password", Object.fromEntries(new FormData(this)));
      document.getElementById("form-message").innerHTML = message("Password changed", true);
    } catch (error) {
      document.getElementById("form-message").innerHTML = message(error.message);
    }
  };
}

async function logout() {
  await api("POST", "/api/logout");
  location.href = "login.html";
}

api("GET", "/api/me").then(user => {
  if (user.role !== "teacher") return location.href = "login.html";
  document.getElementById("teacher-name").textContent = "Logged in as " + user.name;
  showDashboard();
}).catch(() => location.href = "login.html");
