// student.js - student portal: profile, results, previous results and achievements

const main = document.getElementById("main");
let results = [];

async function loadPortal() {
  const profile = await api("GET", "/api/student/profile");
  results = await api("GET", "/api/student/results");
  const s = profile.student;
  const latest = results[0];

  main.innerHTML = `
    <div class="profile-top">
      <div class="avatar">${initials(s.name)}</div>
      <div>
        <h2>${safe(s.name)}</h2>
        <p style="margin:5px 0 0">ID: ${safe(s.student_code)} · Class ${s.class} · Section ${s.section} · Roll ${s.roll} · Session ${s.session}</p>
      </div>
      ${latest ? `<div class="gpa-box"><b>${latest.gpa.toFixed(2)}</b>Latest GPA (${latest.grade})</div>` : ""}
    </div>

    <div class="two-cols">
      <div class="card">
        <h3>My Details</h3>
        <table>
          <tr><th>Father's name</th><td>${safe(s.father_name)}</td></tr>
          <tr><th>Mother's name</th><td>${safe(s.mother_name)}</td></tr>
          <tr><th>Address</th><td>${safe(s.address)}</td></tr>
          <tr><th>Blood group</th><td>${safe(s.blood_group)}</td></tr>
          <tr><th>Guardian phone</th><td>${safe(s.phone)}</td></tr>
        </table>
        <h3 style="margin-top:20px">Teacher's Comments</h3>
        <p>${safe(s.comments) || "No comments yet."}</p>
      </div>
      <div class="card">
        <h3>My GPA in every exam</h3>
        <div id="gpa-chart"></div>
        <h3 style="margin-top:20px">My Achievements</h3>
        ${profile.achievements.map(a => `<p>🏅 ${safe(a.title)} <span class="muted">(${safe(a.category)}, ${a.year})</span></p>`).join("") || "<p>No achievements yet. Keep trying!</p>"}
      </div>
    </div>

    <div class="card" style="margin-top:20px">
      <h3>Result</h3>
      <select id="exam-select" style="width:auto">
        ${results.map((r, i) => `<option value="${i}">${safe(r.exam_name)} (Class ${r.class})</option>`).join("")}
      </select>
      <div id="result-box"></div>
    </div>

    <div class="card" style="margin-top:20px">
      <h3>All Results (current and previous)</h3>
      <table><tr><th>Exam</th><th>Class</th><th>Total marks</th><th>GPA</th><th>Grade</th><th>Position in section</th></tr>
        ${results.map(r => `<tr><td>${safe(r.exam_name)}</td><td>${r.class}</td><td>${r.total} / ${r.subjects.length * 100}</td>
          <td>${r.gpa.toFixed(2)}</td><td>${r.grade}</td><td>${r.position}</td></tr>`).join("")}
      </table>
    </div>`;

  if (results.length === 0) {
    document.getElementById("result-box").innerHTML = "<p>No published results yet.</p>";
    return;
  }

  // GPA chart (oldest exam first)
  const oldestFirst = results.slice().reverse();
  barChart(document.getElementById("gpa-chart"),
    oldestFirst.map(r => ({ label: r.exam_name.replace("Examination", ""), value: r.gpa })), 5);

  document.getElementById("exam-select").onchange = function () { showResult(this.value); };
  showResult(0);
}

// subject-wise result of one exam
function showResult(index) {
  const r = results[index];
  document.getElementById("result-box").innerHTML = `
    <p><b>Total:</b> ${r.total} &nbsp; <b>GPA:</b> ${r.gpa.toFixed(2)} &nbsp; <b>Grade:</b> ${r.grade} &nbsp; <b>Position:</b> ${r.position}</p>
    <table>
      <tr><th>Subject</th><th>Marks</th><th style="width:35%"></th><th>Grade</th><th>Grade point</th></tr>
      ${r.subjects.map(s => `<tr>
        <td>${safe(s.subject)}</td><td>${s.marks}</td>
        <td><div class="progress"><div style="width:${s.marks}%;background:${s.marks < 33 ? "var(--red)" : ""}"></div></div></td>
        <td>${s.grade}</td><td>${s.grade_point.toFixed(2)}</td></tr>`).join("")}
    </table>`;
}

function showPasswordForm() {
  document.getElementById("popup-box").innerHTML = `<h2>Change Password</h2><div id="form-message"></div>
    <form id="pw-form">
      <label>Old password</label><input type="password" name="old_password">
      <label>New password</label><input type="password" name="new_password">
      <button class="btn">Change</button>
      <button type="button" class="btn btn-gray" onclick="document.getElementById('popup').classList.remove('show')">Close</button>
    </form>`;
  document.getElementById("popup").classList.add("show");
  document.getElementById("pw-form").onsubmit = async function (event) {
    event.preventDefault();
    try {
      await api("PUT", "/api/password", Object.fromEntries(new FormData(this)));
      document.getElementById("form-message").innerHTML = '<div class="message success">Password changed</div>';
    } catch (error) {
      document.getElementById("form-message").innerHTML = `<div class="message error">${safe(error.message)}</div>`;
    }
  };
}

async function logout() {
  await api("POST", "/api/logout");
  location.href = "login.html";
}

api("GET", "/api/me").then(user => {
  if (user.role !== "student") location.href = "login.html";
  else loadPortal();
}).catch(() => location.href = "login.html");
