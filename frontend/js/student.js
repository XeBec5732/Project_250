/**
 * student.js — student portal. Everything comes from /api/student/*, which only
 * ever returns the logged-in student's own data.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const safeUrl = (u) => (u && (/^\/(?!\/)/.test(u) || /^https?:\/\//i.test(u)) ? esc(u) : "");
  const label = (s) => String(s || "").replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
  const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const fmtDate = (v) => { if (!v) return "—"; const [y, m, d] = v.slice(0, 10).split("-").map(Number); return d + " " + MONTHS[m - 1] + " " + y; };
  const gradeClass = (g) => "grade grade-" + String(g).replace("+", "p").replace("-", "m");
  const initials = (n) => String(n || "").split(/\s+/).filter((w) => !/\.$/.test(w)).slice(0, 2).map((w) => w[0]).join("").toUpperCase();
  const ordinal = (n) => n + (["th", "st", "nd", "rd"][(n % 100 - 20) % 10] || ["th", "st", "nd", "rd"][n % 100] || "th");

  function toast(t, err) {
    const el = $("toast"); el.textContent = t; el.className = "toast show" + (err ? " error" : "");
    setTimeout(() => { el.className = "toast"; }, 3000);
  }

  let RESULTS = [];
  let current = 0;

  function resultPanel(e) {
    const rows = e.subjects.map((s) =>
      "<tr><td>" + esc(s.subject) + '</td><td><div class="bar-cell"><span>' + s.marks + " / " + s.full_marks + '</span><span class="track"><span class="fill" style="width:' + s.percentage + '%"></span></span></div></td>' +
      '<td><span class="' + gradeClass(s.grade) + '">' + esc(s.grade) + "</span></td><td>" + s.grade_point.toFixed(2) + "</td><td>" + s.class_average + "</td><td>" + s.class_highest + "</td></tr>").join("");
    return '<div class="grid-3c" style="margin-bottom:1.5rem">' +
      '<div class="panel" style="text-align:center"><h2>GPA</h2><div id="gpa-donut" style="max-width:170px;margin:auto"></div></div>' +
      '<div class="panel"><h2>Summary</h2><dl class="info-list">' +
      "<dt>Exam</dt><dd>" + esc(e.exam_name) + "</dd><dt>Class</dt><dd>Class " + e.class_level + " · Section " + esc(e.section) + " · Roll " + e.roll + "</dd>" +
      "<dt>Total marks</dt><dd>" + e.total_marks + " / " + e.total_full_marks + "</dd>" +
      '<dt>Result</dt><dd><span class="' + gradeClass(e.letter_grade) + '">' + e.letter_grade + "</span> " + (e.has_fail ? "Failed in at least one subject" : "Passed") + "</dd>" +
      "<dt>Position</dt><dd>" + ordinal(e.section_position) + " of " + e.section_size + " in section</dd></dl></div>" +
      '<div class="panel"><h2>Grades earned</h2><div id="grade-chart"></div></div></div>' +
      '<div class="panel"><h2>Subject-wise result</h2><div class="table-wrap" style="border:0"><table class="data"><thead><tr><th>Subject</th><th>Marks</th><th>Grade</th><th>Grade point</th><th>Class avg</th><th>Highest</th></tr></thead><tbody>' + rows + "</tbody></table></div></div>" +
      '<div class="panel"><h2>My marks vs class average</h2><div id="compare-chart"></div></div>';
  }

  function showExam(i) {
    current = i;
    document.querySelectorAll("[data-exam]").forEach((b) => b.setAttribute("aria-pressed", String(Number(b.dataset.exam) === i)));
    const e = RESULTS[i];
    $("exam-panel").innerHTML = resultPanel(e);
    SJChart.donut($("gpa-donut"), { value: e.gpa, max: 5, text: e.gpa.toFixed(2), sub: "out of 5.00", color: e.has_fail ? "#8e1f2f" : "#1f3a63" });
    SJChart.bars($("compare-chart"), {
      labels: e.subjects.map((s) => s.subject_code),
      series: [{ name: "My marks (%)", values: e.subjects.map((s) => s.percentage), color: "#1f3a63" },
               { name: "Class average (%)", values: e.subjects.map((s) => Math.round((s.class_average / s.full_marks) * 1000) / 10), color: "#b58a3c" }],
      max: 100, unit: "%", height: 240, label: "Marks compared with class average",
    });
    const order = ["A+", "A", "A-", "B", "C", "D", "F"];
    const counts = order.map((g) => e.subjects.filter((s) => s.grade === g).length);
    SJChart.bars($("grade-chart"), { labels: order, series: [{ name: "Subjects", values: counts, colors: ["#3f7d5c", "#1f3a63", "#4b5d8f", "#b58a3c", "#c27a35", "#a8283a", "#8e1f2f"] }],
      showValues: true, width: 300, height: 220, label: "Grades earned" });
  }

  function render(me) {
    const s = me.student;
    const latest = RESULTS[0];
    const photo = safeUrl(s.photo_url);
    const details = [["Student ID", s.student_code], ["Session", s.session_year || "—"], ["Class", s.class_level ? "Class " + s.class_level : "—"],
      ["Section", s.section || "—"], ["Roll", s.roll || "—"], ["Date of birth", fmtDate(s.date_of_birth)], ["Gender", label(s.gender) || "—"],
      ["Blood group", s.blood_group || "—"], ["Father's name", s.father_name || "—"], ["Mother's name", s.mother_name || "—"],
      ["Guardian phone", s.guardian_phone || "—"], ["Address", s.address || "—"]];
    const chrono = RESULTS.slice().reverse();
    $("view").innerHTML =
      (s.is_demo ? '<div class="alert alert-info no-print">This is a <b>demo student record</b> with generated test data.</div>' : "") +
      '<section class="portal-hero"><div class="avatar">' + (photo ? '<img src="' + photo + '" alt="">' : esc(initials(s.full_name))) + "</div>" +
      "<div><h2>" + esc(s.full_name) + '</h2><div class="meta"><span class="pill">' + esc(s.student_code) + "</span>" +
      (s.class_level ? '<span class="pill">Class ' + s.class_level + '</span><span class="pill">Section ' + esc(s.section) + '</span><span class="pill">Roll ' + s.roll + "</span>" : "") +
      '<span class="pill">Session ' + esc(s.session_year || me.session) + "</span>" + (s.blood_group ? '<span class="pill">Blood ' + esc(s.blood_group) + "</span>" : "") + "</div></div>" +
      (latest ? '<div class="gpa-box"><b>' + latest.gpa.toFixed(2) + "</b><span>Latest GPA · " + esc(latest.letter_grade) + "</span></div>" : "") + "</section>" +

      '<div class="grid-2c" style="margin-bottom:1.5rem">' +
      '<div class="panel"><h2>Personal details</h2><dl class="info-list">' + details.map(([k, v]) => "<dt>" + k + "</dt><dd>" + esc(v) + "</dd>").join("") + "</dl></div>" +
      '<div><div class="panel"><h2>GPA progress</h2><div id="trend-chart"></div></div>' +
      '<div class="panel"><h2>Teacher\'s comments</h2><p style="margin:0">' + esc(s.comments || "No comments yet.") + "</p></div></div></div>" +

      '<div class="panel"><h2>Results</h2>' + (RESULTS.length
        ? '<div class="exam-tabs no-print">' + RESULTS.map((e, i) => '<button class="chip" data-exam="' + i + '">' + esc(e.exam_name) + " · Class " + e.class_level + "</button>").join("") + "</div>"
        : '<p class="card-meta">No published results yet.</p>') + "</div>" +
      '<div id="exam-panel"></div>' +

      '<div class="panel"><h2>Previous results</h2>' + (RESULTS.length > 1
        ? '<div class="table-wrap" style="border:0"><table class="data"><thead><tr><th>Exam</th><th>Session</th><th>Class</th><th>Total</th><th>GPA</th><th>Grade</th><th>Position</th></tr></thead><tbody>' +
          RESULTS.map((e) => "<tr><td>" + esc(e.exam_name) + "</td><td>" + e.session_year + "</td><td>" + e.class_level + esc(e.section) + "</td><td>" + e.total_marks + "/" + e.total_full_marks +
            "</td><td>" + e.gpa.toFixed(2) + '</td><td><span class="' + gradeClass(e.letter_grade) + '">' + e.letter_grade + "</span></td><td>" + ordinal(e.section_position) + " / " + e.section_size + "</td></tr>").join("") +
          "</tbody></table></div>"
        : '<p class="card-meta">Previous results will appear here.</p>') + "</div>" +

      '<div class="panel"><h2>Achievements</h2>' + (me.achievements.length
        ? '<div class="grid" style="grid-template-columns:repeat(auto-fill,minmax(260px,1fr))">' + me.achievements.map((a) =>
            '<div class="achievement"><div class="medal">★</div><div><h3>' + esc(a.title) + "</h3><p>" + esc(label(a.category)) + (a.year ? " · " + a.year : "") + "</p>" +
            (a.description ? "<p>" + esc(a.description) + "</p>" : "") + "</div></div>").join("") + "</div>"
        : '<p class="card-meta">No achievements recorded yet — keep going!</p>') + "</div>" +

      '<div class="panel no-print" style="max-width:520px"><h2>Change password</h2><form id="pw-form" novalidate>' +
      '<div class="field"><label for="p1">Current password</label><input id="p1" name="current_password" type="password" autocomplete="current-password"><div class="error"></div></div>' +
      '<div class="field"><label for="p2">New password</label><input id="p2" name="new_password" type="password" autocomplete="new-password" minlength="8"><div class="hint">At least 8 characters.</div><div class="error"></div></div>' +
      '<button class="btn btn-primary" type="submit">Change password</button></form></div>';

    if (chrono.length) {
      SJChart.line($("trend-chart"), { labels: chrono.map((e) => (e.term === "annual" ? "Annual " : "Half-yr ") + e.session_year), values: chrono.map((e) => e.gpa), min: 0, max: 5, width: 420, height: 220, label: "GPA over time" });
      showExam(0);
    } else {
      $("trend-chart").innerHTML = '<p class="card-meta">No results yet.</p>';
    }
    document.querySelectorAll("[data-exam]").forEach((b) => b.addEventListener("click", () => showExam(Number(b.dataset.exam))));
    $("pw-form").addEventListener("submit", async (ev) => {
      ev.preventDefault();
      const f = ev.target;
      f.querySelectorAll(".error").forEach((x) => { x.textContent = ""; });
      try {
        await API.put("/student/me/password", { current_password: f.current_password.value, new_password: f.new_password.value });
        toast("Password changed. Please log in again.");
        setTimeout(() => { location.href = "../login.html?role=student"; }, 1200);
      } catch (err) {
        Object.entries(err.fields || {}).forEach(([k, v]) => { const i = f.querySelector('[name="' + k + '"]'); if (i) i.closest(".field").querySelector(".error").textContent = v; });
        if (!err.fields) toast(err.message, true);
      }
    });
  }

  async function init() {
    try {
      const [me, res] = await Promise.all([API.get("/student/me"), API.get("/student/results")]);
      RESULTS = res.items;
      render(me);
    } catch (err) {
      if (err.status === 401) { location.href = "../login.html?role=student"; return; }
      $("view").innerHTML = '<div class="alert alert-error">' + esc(err.message) + "</div>";
    }
  }

  $("logout").addEventListener("click", async () => { try { await API.post("/student/logout"); } finally { location.href = "../login.html?role=student"; } });
  $("print").addEventListener("click", () => window.print());
  init();
})();
