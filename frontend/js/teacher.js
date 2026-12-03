/**
 * teacher.js — teacher portal: student records, marks entry (grid or CSV upload),
 * exam publishing and class performance charts. Talks to /api/teacher/*.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const safeUrl = (u) => (u && (/^\/(?!\/)/.test(u) || /^https?:\/\//i.test(u)) ? esc(u) : "");
  const label = (s) => String(s || "").replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
  const initials = (n) => String(n || "").split(/\s+/).filter((w) => !/\.$/.test(w)).slice(0, 2).map((w) => w[0]).join("").toUpperCase();
  const gradeClass = (g) => "grade grade-" + String(g).replace("+", "p").replace("-", "m");
  const debounce = (fn, ms) => { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms || 300); }; };
  const CLASSES = [3, 4, 5, 6, 7, 8, 9, 10];

  let ME = null, META = null;
  const state = { students: { cls: "", section: "", q: "", page: 1 }, marks: { exam: "", cls: "7", section: "A" } };

  function toast(text, isError) {
    const t = $("toast"); t.textContent = text; t.className = "toast show" + (isError ? " error" : "");
    clearTimeout(toast._t); toast._t = setTimeout(() => { t.className = "toast"; }, 3500);
  }
  function fail(err) {
    if (err.status === 401) { location.href = "../login.html?role=teacher"; return; }
    if (err.status === 422 && err.fields) {
      const msgs = Object.values(err.fields);
      toast(msgs.slice(0, 3).join(" ") + (msgs.length > 3 ? " (+" + (msgs.length - 3) + " more)" : ""), true);
      return;
    }
    toast(err.message || "Something went wrong.", true);
  }

  // ---------- drawer ----------
  let onSubmit = null;
  function openDrawer(title, body, foot, submit) {
    $("drawer-title").textContent = title;
    $("drawer-body").innerHTML = body;
    $("drawer-foot").innerHTML = foot ?? '<button type="button" class="btn btn-outline" data-close>Cancel</button><button type="submit" class="btn btn-primary">Save</button>';
    onSubmit = submit;
    $("drawer").classList.add("open");
  }
  function closeDrawer() { $("drawer").classList.remove("open"); onSubmit = null; }
  function fieldErrors(root, fields) {
    root.querySelectorAll(".field").forEach((f) => { f.classList.remove("invalid"); const e = f.querySelector(".error"); if (e) e.textContent = ""; });
    Object.entries(fields || {}).forEach(([k, v]) => {
      const i = root.querySelector('[name="' + k + '"]'); const f = i && i.closest(".field");
      if (f) { f.classList.add("invalid"); f.querySelector(".error").textContent = v; }
    });
  }
  const field = (name, lab, input, hint) => '<div class="field"><label for="f_' + name + '">' + lab + "</label>" + input + (hint ? '<div class="hint">' + hint + "</div>" : "") + '<div class="error"></div></div>';
  const text = (name, v, extra) => '<input id="f_' + name + '" name="' + name + '" value="' + esc(v ?? "") + '" ' + (extra || "") + ">";
  const select = (name, opts, v) => '<select id="f_' + name + '" name="' + name + '">' + opts.map(([val, t]) => '<option value="' + esc(val) + '"' + (String(val) === String(v ?? "") ? " selected" : "") + ">" + esc(t) + "</option>").join("") + "</select>";
  const classOpts = (all) => (all ? [["", "All classes"]] : []).concat(CLASSES.map((c) => [c, "Class " + c]));
  const sectionOpts = (all) => (all ? [["", "All sections"]] : []).concat(META.sections.map((s) => [s, "Section " + s]));

  // =================================================================
  // Overview
  // =================================================================
  async function overview(examId) {
    const d = await API.get("/teacher/overview", { exam_id: examId });
    const exams = META.exams;
    const totalStudents = d.enrollment.reduce((a, c) => a + c.students, 0);
    const ex = exams.find((e) => e.id === d.exam_id);
    const avg = d.class_stats.length ? d.class_stats.reduce((a, c) => a + c.avg_gpa * c.students, 0) / d.class_stats.reduce((a, c) => a + c.students, 0) : 0;
    const aplus = d.class_stats.reduce((a, c) => a + c.a_plus, 0);
    $("view").innerHTML =
      '<div class="portal-hero"><div class="avatar">' + esc(initials(ME.full_name)) + "</div><div><h2>Welcome, " + esc(ME.full_name) + '</h2><div class="meta"><span class="pill">' +
      esc(ME.designation) + '</span><span class="pill">' + esc(ME.subject || "—") + '</span><span class="pill">Session ' + d.session + "</span></div></div></div>" +
      '<div class="kpi-row">' +
      '<div class="kpi"><div class="ic">👥</div><div><b>' + totalStudents + "</b><span>Students this session</span></div></div>" +
      '<div class="kpi"><div class="ic">🏫</div><div><b>' + d.enrollment.length + "</b><span>Classes</span></div></div>" +
      '<div class="kpi"><div class="ic">📈</div><div><b>' + avg.toFixed(2) + "</b><span>Average GPA</span></div></div>" +
      '<div class="kpi"><div class="ic">🏅</div><div><b>' + aplus + "</b><span>GPA 5.00 achievers</span></div></div></div>" +
      '<div class="admin-toolbar"><label for="ov-exam" style="margin:0">Exam</label>' + '<select id="ov-exam">' +
      exams.map((e) => '<option value="' + e.id + '"' + (e.id === d.exam_id ? " selected" : "") + ">" + esc(e.name) + (e.result_count ? "" : " (no marks yet)") + "</option>").join("") + "</select>" +
      (ex ? '<span class="status ' + (ex.is_published ? "status-published" : "status-draft") + '">' + (ex.is_published ? "published" : "not published") + "</span>" : "") + "</div>" +
      '<div class="grid-2c"><div class="panel"><h2>Average GPA by class</h2><div id="ch-gpa"></div></div>' +
      '<div class="panel"><h2>Pass rate by class (%)</h2><div id="ch-pass"></div></div></div>' +
      '<div class="panel"><h2>Students per class</h2><div id="ch-count"></div></div>';
    const labels = d.class_stats.map((c) => "Class " + c.class_level);
    if (d.class_stats.length) {
      SJChart.bars($("ch-gpa"), { labels, series: [{ name: "Average GPA", values: d.class_stats.map((c) => c.avg_gpa) }], max: 5, showValues: true, width: 480, height: 260 });
      SJChart.bars($("ch-pass"), { labels, series: [{ name: "Pass rate", values: d.class_stats.map((c) => c.pass_rate), color: "#3f7d5c" }], max: 100, unit: "%", showValues: true, width: 480, height: 260 });
    } else {
      $("ch-gpa").innerHTML = $("ch-pass").innerHTML = '<p class="card-meta">No marks entered for this exam yet.</p>';
    }
    SJChart.bars($("ch-count"), { labels: d.enrollment.map((c) => "Class " + c.class_level), series: [{ name: "Students", values: d.enrollment.map((c) => c.students), color: "#b58a3c" }], showValues: true, width: 1000, height: 240 });
    $("ov-exam").addEventListener("change", (e) => overview(e.target.value).catch(fail));
  }

  // =================================================================
  // Students
  // =================================================================
  async function students() {
    const st = state.students;
    $("view").innerHTML = '<div class="admin-toolbar"><input type="search" id="s-q" placeholder="Search name, ID or father\'s name…" value="' + esc(st.q) + '">' +
      select("s-cls", classOpts(true), st.cls).replace('name="s-cls"', "") + select("s-sec", sectionOpts(true), st.section).replace('name="s-sec"', "") +
      '<span class="spacer"></span><button class="btn btn-primary btn-sm" id="s-new">+ Add student</button></div>' +
      '<div class="table-wrap" id="s-table"><p class="loading" style="padding:1rem">Loading…</p></div><div class="pagination" id="s-pager"></div>';
    const reload = async () => {
      try {
        const d = await API.get("/teacher/students", { class: st.cls, section: st.section, q: st.q, page: st.page, limit: 40 });
        $("s-table").innerHTML = d.items.length ? '<table class="data"><thead><tr><th></th><th>Student ID</th><th>Name</th><th>Class</th><th>Roll</th><th>Blood</th><th>Father</th><th>Latest GPA</th><th></th></tr></thead><tbody>' +
          d.items.map((s) => '<tr><td><div class="avatar">' + (safeUrl(s.photo_url) ? '<img src="' + safeUrl(s.photo_url) + '" alt="">' : esc(initials(s.full_name))) + "</div></td><td>" + esc(s.student_code) + "</td><td>" + esc(s.full_name) +
            (s.is_active ? "" : ' <span class="status status-draft">inactive</span>') + "</td><td>" + (s.class_level ? s.class_level + esc(s.section) : "—") + "</td><td>" + (s.roll ?? "—") + "</td><td>" + esc(s.blood_group || "—") +
            "</td><td>" + esc(s.father_name) + "</td><td>" + (s.latest_gpa != null ? s.latest_gpa.toFixed(2) : "—") +
            '</td><td class="actions"><button class="btn btn-outline btn-sm" data-view-s="' + s.id + '">View</button> <button class="btn btn-outline btn-sm" data-edit-s="' + s.id + '">Edit</button> <button class="btn btn-danger btn-sm" data-del-s="' + s.id + '">Delete</button></td></tr>').join("") +
          "</tbody></table>" : '<div class="empty-state" style="border:0">No students match.</div>';
        const pages = Math.ceil(d.total / 40);
        $("s-pager").innerHTML = (pages > 1 ? Array.from({ length: pages }, (_, i) => '<button class="chip" data-page="' + (i + 1) + '" aria-pressed="' + (i + 1 === st.page) + '">' + (i + 1) + "</button>").join("") : "") +
          '<span class="card-meta" style="align-self:center">' + d.total + " students</span>";
      } catch (e) { fail(e); }
    };
    $("s-q").addEventListener("input", debounce(() => { st.q = $("s-q").value.trim(); st.page = 1; reload(); }));
    $("f_s-cls").addEventListener("change", (e) => { st.cls = e.target.value; st.page = 1; reload(); });
    $("f_s-sec").addEventListener("change", (e) => { st.section = e.target.value; st.page = 1; reload(); });
    $("s-new").addEventListener("click", () => editStudent(null, reload));
    $("view").addEventListener("click", async (e) => {
      const t = e.target;
      if (t.closest("[data-page]")) { st.page = Number(t.closest("[data-page]").dataset.page); reload(); }
      if (t.closest("[data-edit-s]")) editStudent(t.closest("[data-edit-s]").dataset.editS, reload).catch(fail);
      if (t.closest("[data-view-s]")) viewStudent(t.closest("[data-view-s]").dataset.viewS, reload).catch(fail);
      const del = t.closest("[data-del-s]");
      if (del && confirm("Delete this student and ALL of their results? This cannot be undone.")) {
        try { await API.del("/teacher/students/" + del.dataset.delS); toast("Student deleted."); reload(); } catch (err) { fail(err); }
      }
    });
    reload();
  }

  async function editStudent(id, done) {
    const s = id ? (await API.get("/teacher/students/" + id)).student : { session_year: META.session, class_level: state.students.cls || 3, section: state.students.section || "A", is_active: true };
    const body =
      '<div class="form-grid">' +
      '<div class="full">' + field("full_name", 'Full name <span class="req">*</span>', text("full_name", s.full_name, 'maxlength="120"')) + "</div>" +
      field("session_year", "Session", text("session_year", s.session_year || META.session, 'type="number" min="2000" max="2100"')) +
      field("class_level", 'Class <span class="req">*</span>', select("class_level", classOpts(false), s.class_level)) +
      field("section", 'Section <span class="req">*</span>', select("section", sectionOpts(false), s.section)) +
      field("roll", 'Roll <span class="req">*</span>', text("roll", s.roll, 'type="number" min="1" max="300"')) +
      field("gender", "Gender", select("gender", [["", "—"], ["male", "Male"], ["female", "Female"], ["other", "Other"]], s.gender)) +
      field("date_of_birth", "Date of birth", text("date_of_birth", s.date_of_birth, 'type="date"')) +
      field("blood_group", "Blood group", select("blood_group", META.blood_groups.map((b) => [b, b || "—"]), s.blood_group)) +
      field("guardian_phone", "Guardian phone", text("guardian_phone", s.guardian_phone, 'type="tel" placeholder="01XXXXXXXXX"')) +
      field("father_name", "Father's name", text("father_name", s.father_name, 'maxlength="120"')) +
      field("mother_name", "Mother's name", text("mother_name", s.mother_name, 'maxlength="120"')) +
      '<div class="full">' + field("address", "Address", text("address", s.address, 'maxlength="300"')) + "</div>" +
      '<div class="full">' + field("photo_url", "Photo", '<div class="upload-row">' + text("photo_url", s.photo_url, 'placeholder="/uploads/..."') +
        '<label class="btn btn-outline btn-sm">Upload<input type="file" id="photo-file" accept="image/jpeg,image/png,image/webp" hidden></label></div>') + "</div>" +
      '<div class="full">' + field("comments", "Teacher's comments", '<textarea id="f_comments" name="comments" maxlength="2000">' + esc(s.comments) + "</textarea>") + "</div>" +
      (id ? "" : '<div class="full">' + field("password", "Initial password (optional)", text("password", "", 'type="password" minlength="8" autocomplete="new-password"'), "Give this to the student so they can log in. You can also set it later.") + "</div>") +
      '<div class="full"><div class="field"><label class="check"><input type="checkbox" name="is_active"' + (s.is_active !== false ? " checked" : "") + "> Active (can log in, appears in mark sheets)</label></div></div></div>";
    openDrawer(id ? "Edit student — " + s.student_code : "Add student", body, null, async () => {
      const f = $("drawer-form");
      const v = (n) => (f.querySelector('[name="' + n + '"]') || {}).value || "";
      const data = {
        full_name: v("full_name"), session_year: Number(v("session_year")), class_level: Number(v("class_level")), section: v("section"), roll: Number(v("roll")),
        gender: v("gender"), date_of_birth: v("date_of_birth"), blood_group: v("blood_group"), guardian_phone: v("guardian_phone"),
        father_name: v("father_name"), mother_name: v("mother_name"), address: v("address"), photo_url: v("photo_url"), comments: v("comments"),
        is_active: f.querySelector('[name="is_active"]').checked, password: v("password"),
      };
      try {
        const saved = id ? await API.put("/teacher/students/" + id, data) : await API.post("/teacher/students", data);
        closeDrawer(); toast(id ? "Student updated." : "Student added — ID " + saved.student_code); done && done();
      } catch (err) { if (err.status === 422) fieldErrors(f, err.fields); else fail(err); }
    });
    $("photo-file").addEventListener("change", async (e) => {
      if (!e.target.files.length) return;
      try { const r = await API.upload(e.target.files[0], "image", "/teacher/uploads"); $("f_photo_url").value = r.url; toast("Photo uploaded."); } catch (err) { fail(err); }
    });
  }

  async function viewStudent(id, done) {
    const d = await API.get("/teacher/students/" + id);
    const s = d.student;
    const rows = [["Student ID", s.student_code], ["Class", s.class_level ? s.class_level + " " + s.section + " · Roll " + s.roll : "—"], ["Blood group", s.blood_group || "—"],
      ["Father", s.father_name], ["Mother", s.mother_name], ["Phone", s.guardian_phone || "—"], ["Address", s.address], ["Comments", s.comments || "—"], ["Last login", s.last_login_at ? new Date(s.last_login_at).toLocaleString() : "Never"]];
    const body = '<div class="principal-head">' + '<div class="avatar">' + esc(initials(s.full_name)) + "</div><div><strong>" + esc(s.full_name) + "</strong><span>" + esc(s.student_code) + "</span></div></div>" +
      '<table class="detail-table"><tbody>' + rows.map(([k, v]) => "<tr><th>" + k + "</th><td>" + esc(v) + "</td></tr>").join("") + "</tbody></table>" +
      "<h3>Results</h3>" + (d.results.length ? '<div id="v-trend"></div><table class="data"><thead><tr><th>Exam</th><th>Class</th><th>GPA</th><th>Grade</th><th>Position</th></tr></thead><tbody>' +
        d.results.map((r) => "<tr><td>" + esc(r.exam_name) + (r.is_published ? "" : ' <span class="status status-draft">unpublished</span>') + "</td><td>" + r.class_level + r.section + "</td><td>" + r.gpa.toFixed(2) +
          '</td><td><span class="' + gradeClass(r.letter_grade) + '">' + r.letter_grade + "</span></td><td>" + r.section_position + "/" + r.section_size + "</td></tr>").join("") + "</tbody></table>" : '<p class="card-meta">No results yet.</p>') +
      '<h3 style="margin-top:1.25rem">Achievements</h3><ul class="check-list" id="v-ach">' + (d.achievements.map((a) => "<li>" + esc(a.title) + " (" + esc(label(a.category)) + (a.year ? ", " + a.year : "") +
        ') <button type="button" class="btn btn-danger btn-sm" data-del-ach="' + a.id + '">Remove</button></li>').join("") || "<li>None yet.</li>") + "</ul>" +
      '<div class="panel" style="margin-top:1rem"><h3>Add achievement</h3>' +
      field("a_title", "Title", text("a_title", "", 'maxlength="200"')) +
      '<div class="form-grid">' + field("a_category", "Category", select("a_category", [["academic", "Academic"], ["olympiad", "Olympiad"], ["sports", "Sports"], ["co_curricular", "Co-curricular"]], "academic")) +
      field("a_year", "Year", text("a_year", new Date().getFullYear(), 'type="number" min="1940" max="2100"')) + "</div>" +
      field("a_desc", "Description", text("a_desc", "", 'maxlength="2000"')) + '<button type="button" class="btn btn-outline btn-sm" id="a-add">Add achievement</button></div>' +
      '<div class="panel"><h3>Set login password</h3>' + field("new_pw", "New password for the student", text("new_pw", "", 'type="password" minlength="8" autocomplete="new-password"')) +
      '<button type="button" class="btn btn-outline btn-sm" id="pw-set">Set password</button></div>';
    openDrawer(s.full_name, body, '<button type="button" class="btn btn-outline" data-close>Close</button><button type="button" class="btn btn-primary" id="v-edit">Edit details</button>', null);
    const chrono = d.results.filter((r) => r.subjects.length).slice().reverse();
    if (chrono.length) SJChart.line($("v-trend"), { labels: chrono.map((r) => r.session_year + " " + (r.term === "annual" ? "Ann." : "H-Y")), values: chrono.map((r) => r.gpa), min: 0, max: 5, height: 200 });
    $("v-edit").addEventListener("click", () => editStudent(id, done).catch(fail));
    $("a-add").addEventListener("click", async () => {
      try {
        await API.post("/teacher/achievements", { student_id: Number(id), title: $("f_a_title").value, category: $("f_a_category").value, year: $("f_a_year").value, description: $("f_a_desc").value, is_featured: false });
        toast("Achievement added."); viewStudent(id, done);
      } catch (err) { fail(err); }
    });
    $("v-ach").addEventListener("click", async (e) => {
      const b = e.target.closest("[data-del-ach]");
      if (b && confirm("Remove this achievement?")) { try { await API.del("/teacher/achievements/" + b.dataset.delAch); viewStudent(id, done); } catch (err) { fail(err); } }
    });
    $("pw-set").addEventListener("click", async () => {
      try { await API.put("/teacher/students/" + id + "/password", { password: $("f_new_pw").value }); toast("Password set. Share it with the student."); $("f_new_pw").value = ""; } catch (err) { fail(err); }
    });
  }

  // =================================================================
  // Marks entry
  // =================================================================
  async function marks() {
    const st = state.marks;
    if (!st.exam) { const open = META.exams.find((e) => !e.is_published) || META.exams[0]; st.exam = open ? String(open.id) : ""; }
    $("view").innerHTML =
      '<div class="panel no-print"><div class="admin-toolbar" style="margin:0">' +
      '<select id="m-exam">' + META.exams.map((e) => '<option value="' + e.id + '"' + (String(e.id) === st.exam ? " selected" : "") + ">" + esc(e.name) + (e.is_published ? " ✓ published" : "") + "</option>").join("") + "</select>" +
      '<select id="m-cls">' + CLASSES.map((c) => '<option value="' + c + '"' + (String(c) === st.cls ? " selected" : "") + ">Class " + c + "</option>").join("") + "</select>" +
      '<select id="m-sec">' + META.sections.map((s) => '<option' + (s === st.section ? " selected" : "") + ">" + s + "</option>").join("") + "</select>" +
      '<span class="spacer"></span><button class="btn btn-outline btn-sm" id="m-csv">⬇ Download CSV</button><button class="btn btn-primary btn-sm" id="m-save">Save marks</button></div></div>' +
      '<div class="panel no-print"><h2>Upload marks from a spreadsheet</h2><div class="drop-zone" id="drop"><p style="margin:0 0 .6rem">Drop a <b>.csv</b> file here or <label class="btn btn-outline btn-sm" style="display:inline-flex">choose file<input type="file" id="m-file" accept=".csv,text/csv" hidden></label></p>' +
      '<p class="card-meta" style="margin:0">Columns: <code>student_code, subject_code, marks</code>. Tip: download the CSV for this class, fill the <i>marks</i> column in Excel/Google Sheets, save as CSV and upload it here.</p></div></div>' +
      '<div class="table-wrap" id="m-grid"><p class="loading" style="padding:1rem">Loading mark sheet…</p></div>';
    const load = async () => {
      st.exam = $("m-exam").value; st.cls = $("m-cls").value; st.section = $("m-sec").value;
      try {
        const sh = await API.get("/teacher/marksheet", { exam_id: st.exam, class: st.cls, section: st.section });
        if (!sh.students.length) { $("m-grid").innerHTML = '<div class="empty-state" style="border:0">No students enrolled in Class ' + sh.class_level + sh.section + " for session " + sh.exam.session_year + ".</div>"; return; }
        $("m-grid").innerHTML = '<table class="data marks-table"><thead><tr><th class="sticky-col">Roll · Student</th>' +
          sh.subjects.map((s) => '<th title="' + esc(s.name) + '">' + esc(s.code) + "<br><small>/" + s.full_marks + "</small></th>").join("") + "<th>GPA</th></tr></thead><tbody>" +
          sh.students.map((p) => '<tr><td class="sticky-col"><b>' + p.roll + "</b> · " + esc(p.full_name) + '<br><small class="card-meta">' + esc(p.student_code) + "</small></td>" +
            sh.subjects.map((s) => { const v = p.marks[String(s.id)]; return '<td><input type="number" step="0.5" min="0" max="' + s.full_marks + '" inputmode="decimal" data-student="' + p.student_id + '" data-subject="' + s.id + '" data-orig="' + (v ?? "") + '" value="' + (v ?? "") + '" aria-label="' + esc(p.full_name + " " + s.name) + '"></td>'; }).join("") +
            "<td>" + (p.gpa != null ? p.gpa.toFixed(2) : "—") + "</td></tr>").join("") + "</tbody></table>";
      } catch (e) { fail(e); }
    };
    $("m-grid").addEventListener("input", (e) => {
      const i = e.target.closest("input[data-student]"); if (!i) return;
      const v = i.value === "" ? null : Number(i.value);
      i.classList.toggle("changed", i.value !== i.dataset.orig);
      i.classList.toggle("bad", v !== null && (isNaN(v) || v < 0 || v > Number(i.max)));
    });
    ["m-exam", "m-cls", "m-sec"].forEach((x) => $(x).addEventListener("change", load));
    $("m-save").addEventListener("click", async () => {
      const changed = [...document.querySelectorAll("#m-grid input.changed")];
      if (!changed.length) { toast("Nothing to save — no marks were changed."); return; }
      if (document.querySelector("#m-grid input.bad")) { toast("Fix the highlighted marks first.", true); return; }
      try {
        const r = await API.put("/teacher/results", { exam_id: Number(st.exam), entries: changed.map((i) => ({ student_id: Number(i.dataset.student), subject_id: Number(i.dataset.subject), marks: i.value === "" ? null : Number(i.value) })) });
        toast("Saved " + r.saved + " marks" + (r.removed ? ", removed " + r.removed : "") + ".");
        load();
      } catch (e) { fail(e); }
    });
    $("m-csv").addEventListener("click", () => {
      location.href = "/api/teacher/results/template?exam_id=" + encodeURIComponent(st.exam) + "&class=" + encodeURIComponent(st.cls) + "&section=" + encodeURIComponent(st.section);
    });
    const upload = async (file) => {
      if (!file) return;
      const fd = new FormData(); fd.append("file", file); fd.append("exam_id", st.exam);
      try {
        const res = await fetch("/api/teacher/results/import", { method: "POST", body: fd, credentials: "same-origin", headers: { "X-Requested-With": "fetch" } });
        const data = await res.json();
        if (!res.ok) throw Object.assign(new Error(data.error), { status: res.status, fields: data.fields });
        toast("Imported " + data.rows + " rows: " + data.saved + " saved, " + data.removed + " removed.");
        load();
      } catch (e) { fail(e); }
    };
    $("m-file").addEventListener("change", (e) => { upload(e.target.files[0]); e.target.value = ""; });
    const dz = $("drop");
    dz.addEventListener("dragover", (e) => { e.preventDefault(); dz.classList.add("over"); });
    dz.addEventListener("dragleave", () => dz.classList.remove("over"));
    dz.addEventListener("drop", (e) => { e.preventDefault(); dz.classList.remove("over"); upload(e.dataTransfer.files[0]); });
    load();
  }

  // =================================================================
  // Exams
  // =================================================================
  async function exams() {
    META = await API.get("/teacher/meta");
    $("view").innerHTML = '<div class="admin-toolbar"><span class="card-meta">Students see results only after an exam is <b>published</b>.</span><span class="spacer"></span><button class="btn btn-primary btn-sm" id="e-new">+ New exam</button></div>' +
      '<div class="table-wrap"><table class="data"><thead><tr><th>Exam</th><th>Session</th><th>Term</th><th>Date</th><th>Marks entered</th><th>Status</th><th></th></tr></thead><tbody>' +
      META.exams.map((e) => "<tr><td>" + esc(e.name) + "</td><td>" + e.session_year + "</td><td>" + esc(label(e.term)) + "</td><td>" + esc(e.exam_date || "—") + "</td><td>" + e.result_count +
        '</td><td><span class="status ' + (e.is_published ? "status-published" : "status-draft") + '">' + (e.is_published ? "published" : "draft") + "</span></td>" +
        '<td class="actions"><button class="btn btn-' + (e.is_published ? "outline" : "primary") + ' btn-sm" data-pub="' + e.id + '" data-state="' + e.is_published + '">' + (e.is_published ? "Unpublish" : "Publish results") + "</button></td></tr>").join("") + "</tbody></table></div>";
    $("e-new").addEventListener("click", () => {
      openDrawer("New exam",
        field("session_year", "Session", text("session_year", META.session, 'type="number"')) +
        field("term", "Term", select("term", META.exam_terms.map((t) => [t, label(t)]), "annual")) +
        field("name", "Exam name", text("name", "", 'placeholder="Annual Examination ' + META.session + '"')) +
        field("exam_date", "Start date", text("exam_date", "", 'type="date"')), null, async () => {
          const f = $("drawer-form");
          try {
            await API.post("/teacher/exams", { session_year: Number(f.session_year.value), term: f.term.value, name: f.name.value, exam_date: f.exam_date.value || null });
            closeDrawer(); toast("Exam created."); exams();
          } catch (err) { if (err.status === 422) fieldErrors(f, err.fields); else fail(err); }
        });
    });
    $("view").addEventListener("click", async (e) => {
      const b = e.target.closest("[data-pub]"); if (!b) return;
      const pub = b.dataset.state !== "true";
      if (pub && !confirm("Publish these results? Students will be able to see them immediately.")) return;
      try { await API.patch("/teacher/exams/" + b.dataset.pub, { is_published: pub }); toast(pub ? "Results published." : "Results hidden from students."); exams(); } catch (err) { fail(err); }
    });
  }

  // =================================================================
  // Account
  // =================================================================
  function account() {
    $("view").innerHTML = '<div class="panel" style="max-width:520px"><h2>Change password</h2><p class="card-meta">Signed in as <b>' + esc(ME.username) + "</b>.</p><form id=\"pw\" novalidate>" +
      field("current_password", "Current password", text("current_password", "", 'type="password" autocomplete="current-password"')) +
      field("new_password", "New password", text("new_password", "", 'type="password" minlength="8" autocomplete="new-password"'), "At least 8 characters.") +
      '<button class="btn btn-primary" type="submit">Change password</button></form></div>';
    $("pw").addEventListener("submit", async (e) => {
      e.preventDefault();
      try {
        await API.put("/teacher/me/password", { current_password: e.target.current_password.value, new_password: e.target.new_password.value });
        toast("Password changed. Please log in again."); setTimeout(() => { location.href = "../login.html?role=teacher"; }, 1200);
      } catch (err) { if (err.status === 422) fieldErrors(e.target, err.fields); else fail(err); }
    });
  }

  // =================================================================
  // router
  // =================================================================
  const VIEWS = { overview: ["Overview", () => overview()], students: ["Student records", students], marks: ["Enter / upload marks", marks], exams: ["Exams & publishing", exams], account: ["My account", account] };
  async function show(name) {
    if (!VIEWS[name]) name = "overview";
    document.querySelectorAll("#nav button").forEach((b) => b.setAttribute("aria-current", String(b.dataset.view === name)));
    $("view-title").textContent = VIEWS[name][0];
    const fresh = $("view").cloneNode(false); $("view").replaceWith(fresh);
    fresh.innerHTML = '<p class="loading">Loading…</p>';
    history.replaceState(null, "", "#" + name);
    $("side").classList.remove("open");
    try { await VIEWS[name][1](); } catch (e) { fail(e); }
  }

  async function init() {
    try { ME = await API.get("/teacher/me"); } catch (e) { location.href = "../login.html?role=teacher"; return; }
    META = await API.get("/teacher/meta");
    $("who").textContent = ME.full_name + " · " + ME.designation;
    $("nav").addEventListener("click", (e) => { const b = e.target.closest("[data-view]"); if (b) show(b.dataset.view); });
    $("menu-toggle").addEventListener("click", () => $("side").classList.toggle("open"));
    $("logout").addEventListener("click", async () => { try { await API.post("/teacher/logout"); } finally { location.href = "../login.html?role=teacher"; } });
    $("drawer").addEventListener("click", (e) => { if (e.target.id === "drawer" || e.target.closest("[data-close]")) closeDrawer(); });
    document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeDrawer(); });
    $("drawer-form").addEventListener("submit", async (e) => { e.preventDefault(); if (onSubmit) await onSubmit(); });
    show(location.hash.slice(1) || "overview");
  }
  init();
})();
