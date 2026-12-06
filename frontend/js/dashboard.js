// Student Management System: overview charts, student list, profiles, marks, notices and inbox.

const $ = (sel) => document.querySelector(sel);

const ICON = {
  eye: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8S1 12 1 12z"/><circle cx="12" cy="12" r="3"/></svg>`,
  edit: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/></svg>`,
  trash: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2m3 0-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/></svg>`,
  drop: `<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2.7S5 10.4 5 15a7 7 0 0 0 14 0c0-4.6-7-12.3-7-12.3z"/></svg>`,
  users: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8"/></svg>`,
  cap: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 10 12 5 2 10l10 5 10-5z"/><path d="M6 12v5c3 2 9 2 12 0v-5"/></svg>`,
  star: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8-6.2-3.2-6.2 3.2L7 14.2 2 9.3l6.9-1z"/></svg>`,
  check: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.1V12a10 10 0 1 1-5.9-9.1"/><path d="M22 4 12 14l-3-3"/></svg>`,
  cal: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2"/><path d="M16 2v4M8 2v4M3 10h18"/></svg>`,
  person: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1"/></svg>`,
  heart: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8L12 21l8.8-8.6a5.5 5.5 0 0 0 0-7.8z"/></svg>`,
  phone: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1.9.4 1.8.7 2.7a2 2 0 0 1-.5 2.1L8 9.8a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.4c.9.3 1.8.6 2.7.7a2 2 0 0 1 1.7 2z"/></svg>`,
  pin: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 10c0 7-9 13-9 13S3 17 3 10a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>`,
  book: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20V3H6.5A2.5 2.5 0 0 0 4 5.5v14z"/></svg>`,
};

const BLOOD_GROUPS = ["A+", "A-", "B+", "B-", "O+", "O-", "AB+", "AB-"];
const GRADE_COLORS = { "A+": "#12a594", A: "#2c4fb8", "A-": "#7c5cff", B: "#f2b33d", C: "#f08a3c", D: "#ef6f5e", F: "#c8402f" };

let exams = [];

// ---------- Small helpers ----------
let toastTimer;
function toast(text, ok = true) {
  const t = $("#toast");
  t.textContent = text;
  t.className = "toast show " + (ok ? "ok" : "err");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 2600);
}
function bloodBadge(g) {
  return g ? `<span class="blood-badge">${ICON.drop}${esc(g)}</span>` : "–";
}
function handleError(err) {
  if (err.status === 401) location.replace("login.html");
  else toast(err.message, false);
}

// ---------- Login check ----------
api("/me").then((me) => {
  $("#adminName").textContent = me.username;
  return api("/exams");
}).then((list) => {
  exams = list;
  start();
}).catch(() => location.replace("login.html"));

$("#logoutBtn").addEventListener("click", async () => {
  await api("/logout", { method: "POST" }).catch(() => {});
  location.href = "login.html";
});

// ---------- Views ----------
const VIEWS = {
  overview: ["Overview", "A quick look at the whole school."],
  students: ["Students", "Every student from Class 3 to Class 10. Click a row to open the profile."],
  notices: ["Notices", "Post news for the home page notice board."],
  inbox: ["Inbox", "Admission enquiries and messages from the website."],
  chat: ["Chat", "The public chat on the home page. Reply or remove messages."],
};
function setView(name) {
  document.querySelectorAll(".view").forEach((v) => v.classList.toggle("active", v.id === "view-" + name));
  document.querySelectorAll("#sideNav button").forEach((b) => b.classList.toggle("active", b.dataset.view === name));
  [$("#viewTitle").textContent, $("#viewSub").textContent] = VIEWS[name];
  $("#sidebar").classList.remove("open");
  if (location.hash !== "#" + name) history.replaceState(null, "", "#" + name);
  if (name === "overview") loadOverview();
  if (name === "students") loadStudents();
  if (name === "notices") loadNotices();
  if (name === "inbox") loadInbox();
  if (name === "chat") loadChatAdmin();
}
document.querySelectorAll("#sideNav button").forEach((b) => b.addEventListener("click", () => setView(b.dataset.view)));
$("#menuBtn").addEventListener("click", () => $("#sidebar").classList.toggle("open"));

function start() {
  const first = location.hash.slice(1);
  setView(VIEWS[first] ? first : "overview");
}

// ---------- Overview ----------
async function loadOverview() {
  try {
    const d = await api("/dashboard");
    $("#examName").textContent = exams[0] ? `${exams[0].name}, ${exams[0].held}` : "";
    $("#kpis").innerHTML = [
      ["Students", d.students, "ico-navy", ICON.users],
      ["Teachers", d.teachers, "ico-teal", ICON.cap],
      ["Average GPA", d.avg_gpa.toFixed(2), "ico-gold", ICON.star],
      ["Pass rate", d.pass_rate + "%", "ico-coral", ICON.check],
    ].map(([label, value, cls, icon]) => `
      <div class="card kpi"><div class="ico ${cls}">${icon}</div><div><b>${value}</b><span>${label}</span></div></div>`).join("");

    // GPA bar chart (scale 0 to 5)
    const lines = [5, 4, 3, 2, 1].map((v) => `<div class="gridline" style="bottom:${(v / 5) * 100}%"><span>${v}.0</span></div>`).join("");
    $("#gpaChart").innerHTML = lines + d.classes.map((c, i) => `
      <div class="col" title="Class ${c.class}: average GPA ${c.avg_gpa.toFixed(2)}">
        <b>${c.avg_gpa.toFixed(2)}</b>
        <i style="height:${(c.avg_gpa / 5) * 88}%;animation-delay:${i * 0.06}s" data-class="${c.class}"></i>
      </div>`).join("");
    $("#gpaLabels").innerHTML = d.classes.map((c) => `<span>Class ${c.class}</span>`).join("");
    $("#gpaChart").querySelectorAll("i").forEach((bar) =>
      bar.addEventListener("click", () => showClass(+bar.dataset.class)));

    const maxGrade = Math.max(1, ...Object.values(d.grades));
    $("#gradeBars").innerHTML = ["A+", "A", "A-", "B", "C", "D", "F"].map((g, i) => {
      const n = d.grades[g] || 0;
      return `<div class="hbar">${gradeBadge(g)}<div class="track"><i style="width:${(n / maxGrade) * 100}%;background:${GRADE_COLORS[g]};animation-delay:${i * 0.05}s"></i></div><b>${n}</b></div>`;
    }).join("");

    $("#bloodGrid").innerHTML = BLOOD_GROUPS.map((g) => `
      <div class="blood">${ICON.drop}<b>${g}</b><span>${d.blood_groups[g] || 0} student${d.blood_groups[g] === 1 ? "" : "s"}</span></div>`).join("");

    $("#classTiles").innerHTML = d.classes.map((c) => `
      <button class="class-tile" data-class="${c.class}">
        <small>Class</small><b>${pad2(c.class)}</b>
        <span>${c.students} students · 2 sections</span>
        <span>Avg GPA <strong>${c.avg_gpa.toFixed(2)}</strong></span>
      </button>`).join("");
    $("#classTiles").querySelectorAll(".class-tile").forEach((t) =>
      t.addEventListener("click", () => showClass(+t.dataset.class)));

    const unread = d.admissions + d.messages;
    $("#inboxCount").hidden = unread === 0;
    $("#inboxCount").textContent = unread;
    $("#chatCount").hidden = !d.chat;
    $("#chatCount").textContent = d.chat;
    $("#mailState").textContent = d.mail_on ? "Your reply is emailed to the sender"
      : "Email is off: replies are saved only (add SMTP settings to .env)";
  } catch (err) { handleError(err); }
}

// ---------- Students list ----------
const filter = { class: "", section: "", q: "" };

$("#classChips").innerHTML = `<button data-class="" class="active">All</button>` +
  [3, 4, 5, 6, 7, 8, 9, 10].map((c) => `<button data-class="${c}">Class ${c}</button>`).join("");
$("#classChips").addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  filter.class = b.dataset.class;
  markClassChip();
  loadStudents();
});
function markClassChip() {
  document.querySelectorAll("#classChips button").forEach((x) => x.classList.toggle("active", x.dataset.class === String(filter.class)));
}
function showClass(c) {
  filter.class = String(c);
  markClassChip();
  setView("students");
}
$("#sectionFilter").addEventListener("change", (e) => { filter.section = e.target.value; loadStudents(); });

let searchTimer;
$("#globalSearch").addEventListener("input", (e) => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    filter.q = e.target.value.trim();
    if (!$("#view-students").classList.contains("active")) setView("students");
    else loadStudents();
  }, 250);
});

async function loadStudents() {
  const params = new URLSearchParams();
  Object.entries(filter).forEach(([k, v]) => v && params.set(k, v));
  try {
    const list = await api("/students?" + params);
    $("#studentCount").textContent = `${list.length} student${list.length === 1 ? "" : "s"}`;
    $("#studentRows").innerHTML = list.length ? list.map((s) => `
      <tr data-roll="${esc(s.roll)}">
        <td><div class="who">${avatar(s.name)}<div><b>${esc(s.name)}</b><small>${esc(s.religion)} · ${esc(s.gender)}</small></div></div></td>
        <td><span class="roll-code">${esc(s.roll)}</span></td>
        <td>Class ${s.class} · Sec ${pad2(s.section)}</td>
        <td class="parents"><b>${esc(s.father_name)}</b><small>${esc(s.mother_name)}</small></td>
        <td>${bloodBadge(s.blood_group)}</td>
        <td><div class="gpa-cell"><b>${s.gpa.toFixed(2)}</b>${gradeBadge(s.grade)}</div></td>
        <td><div class="row-actions">
          <button class="icon-btn" data-act="view" title="View profile" aria-label="View ${esc(s.name)}">${ICON.eye}</button>
          <button class="icon-btn" data-act="edit" title="Edit details" aria-label="Edit ${esc(s.name)}">${ICON.edit}</button>
          <button class="icon-btn danger" data-act="delete" title="Delete" aria-label="Delete ${esc(s.name)}">${ICON.trash}</button>
        </div></td>
      </tr>`).join("") : `<tr><td colspan="7" class="empty">No students match this search.</td></tr>`;
  } catch (err) { handleError(err); }
}

$("#studentRows").addEventListener("click", async (e) => {
  const row = e.target.closest("tr[data-roll]");
  if (!row) return;
  const roll = row.dataset.roll;
  const act = e.target.closest("[data-act]")?.dataset.act || "view";
  if (act === "view") openProfile(roll);
  if (act === "edit") {
    try { openStudentForm((await api("/students/" + roll)).student); } catch (err) { handleError(err); }
  }
  if (act === "delete") deleteStudent(roll, row.querySelector(".who b").textContent);
});

async function deleteStudent(roll, name) {
  if (!confirm(`Delete ${name} (roll ${roll}) and all of their marks? This cannot be undone.`)) return;
  try {
    await api("/students/" + roll, { method: "DELETE" });
    toast(`${name} was deleted`);
    closeModal($("#profileModal"));
    loadStudents();
  } catch (err) { handleError(err); }
}

// ---------- Profile ----------
async function openProfile(roll, activeExam = 0) {
  let data;
  try { data = await api("/students/" + roll); } catch (err) { return handleError(err); }
  const s = data.student;
  const age = s.date_of_birth ? Math.floor((Date.now() - new Date(s.date_of_birth)) / 31557600000) : "";
  const row = (icon, label, value) => `<div class="info-row">${icon}<div><small>${label}</small><b>${esc(value) || "–"}</b></div></div>`;

  const render = (active) => {
    $("#profileBox").innerHTML = `
      <div class="modal-head profile-head">
        ${avatar(s.name)}
        <div>
          <h3>${esc(s.name)}</h3>
          <p>Class ${s.class} · Section ${pad2(s.section)} · Roll ${pad2(s.class_roll)}</p>
          <div class="roll-chips">
            <span>Roll no. <b>${esc(s.roll)}</b></span>
            <span>Class code <b>${pad2(s.class)}</b></span><span>Section <b>${pad2(s.section)}</b></span><span>Roll <b>${pad2(s.class_roll)}</b></span>
          </div>
        </div>
        <button class="modal-close" data-close aria-label="Close" type="button">${ICON_CLOSE}</button>
      </div>
      <div class="modal-body">
        <div class="profile-grid">
          <div class="info-list">
            <h4>Student details</h4>
            <div class="blood-big">${ICON.drop}<div><small>Blood group</small><b>${esc(s.blood_group) || "–"}</b></div></div>
            ${row(ICON.person, "Father's name", s.father_name)}
            ${row(ICON.heart, "Mother's name", s.mother_name)}
            ${row(ICON.cal, "Date of birth", s.date_of_birth ? `${formatDate(s.date_of_birth)} (${age} years)` : "")}
            ${row(ICON.book, "Religion · Gender", `${s.religion || "–"} · ${s.gender}`)}
            ${row(ICON.phone, "Guardian phone", s.phone)}
            ${row(ICON.pin, "Address", s.address)}
          </div>
          <div>
            <h4>Marksheets of previous exams</h4>
            ${marksheetHTML(data.results, active)}
          </div>
        </div>
      </div>
      <div class="modal-actions">
        <button class="btn btn-danger btn-sm" data-p="delete" type="button">${ICON.trash} Delete</button>
        <span style="flex:1"></span>
        <button class="btn btn-ghost btn-sm" data-p="print" type="button">Print</button>
        <button class="btn btn-ghost btn-sm" data-p="edit" type="button">${ICON.edit} Edit details</button>
        <button class="btn btn-navy btn-sm" data-p="marks" type="button">Edit marks</button>
      </div>`;
    const box = $("#profileBox");
    box.querySelectorAll("[data-exam-tab]").forEach((t) => t.addEventListener("click", () => render(+t.dataset.examTab)));
    box.querySelector('[data-p="delete"]').onclick = () => deleteStudent(s.roll, s.name);
    box.querySelector('[data-p="print"]').onclick = () => window.print();
    box.querySelector('[data-p="edit"]').onclick = () => openStudentForm(s);
    box.querySelector('[data-p="marks"]').onclick = () => openMarks(s, data.results, data.subjects, data.results[active]?.exam_id);
  };
  render(activeExam);
  openModal($("#profileModal"));
}

// ---------- Add / edit student ----------
$("#addStudentBtn").addEventListener("click", () => openStudentForm(null));

function openStudentForm(s) {
  const editing = !!s;
  s = s || { class: filter.class || 3, section: 1, class_roll: "", gender: "Male", religion: "Islam", blood_group: "" };
  const opt = (list, value) => list.map((v) => {
    const [val, label] = Array.isArray(v) ? v : [v, v];
    return `<option value="${esc(val)}" ${String(val) === String(value) ? "selected" : ""}>${esc(label)}</option>`;
  }).join("");
  const form = $("#studentForm");
  form.innerHTML = `
    <div class="form-head">
      <div><h3>${editing ? "Edit student" : "Add a new student"}</h3><p>${editing ? "Change the details and save." : "The roll number is made from class, section and roll."}</p></div>
      <button class="modal-close" data-close aria-label="Close" type="button">${ICON_CLOSE}</button>
    </div>
    <div class="modal-body">
      <div class="form-grid">
        <div class="field full"><label>Full name</label><input name="name" value="${esc(s.name)}" required></div>
      </div>
      <div class="form-grid three" style="margin-top:16px">
        <div class="field"><label>Class</label><select name="class">${opt([3, 4, 5, 6, 7, 8, 9, 10], s.class)}</select></div>
        <div class="field"><label>Section</label><select name="section">${opt([[1, "01"], [2, "02"]], s.section)}</select></div>
        <div class="field"><label>Roll in section</label><input name="class_roll" type="number" min="1" max="99" value="${esc(s.class_roll)}" required></div>
      </div>
      <div class="roll-preview" style="margin:16px 0"><b id="rollPreview">------</b><span>Roll number = class code + section code + roll</span></div>
      <div class="form-grid">
        <div class="field"><label>Father's name</label><input name="father_name" value="${esc(s.father_name)}"></div>
        <div class="field"><label>Mother's name</label><input name="mother_name" value="${esc(s.mother_name)}"></div>
        <div class="field"><label>Blood group</label><select name="blood_group"><option value="">Not known</option>${opt(BLOOD_GROUPS, s.blood_group)}</select></div>
        <div class="field"><label>Date of birth</label><input name="date_of_birth" type="date" value="${esc(s.date_of_birth)}"></div>
        <div class="field"><label>Religion</label><select name="religion">${opt(["Islam", "Hinduism", "Christianity", "Buddhism", "Other"], s.religion)}</select></div>
        <div class="field"><label>Gender</label><select name="gender">${opt(["Male", "Female"], s.gender)}</select></div>
        <div class="field"><label>Guardian phone</label><input name="phone" value="${esc(s.phone)}"></div>
        <div class="field"><label>Address</label><input name="address" value="${esc(s.address)}"></div>
      </div>
    </div>
    <div class="modal-actions">
      <button class="btn btn-ghost btn-sm" data-close type="button">Cancel</button>
      <button class="btn btn-navy btn-sm" type="submit">${editing ? "Save changes" : "Add student"}</button>
    </div>`;

  const preview = () => {
    const f = new FormData(form);
    const roll = Number(f.get("class_roll"));
    $("#rollPreview").textContent = pad2(f.get("class")) + pad2(f.get("section")) + (roll ? pad2(roll) : "--");
  };
  form.oninput = preview;
  preview();
  form.onsubmit = async (e) => {
    e.preventDefault();
    const f = Object.fromEntries(new FormData(form));
    const body = { ...f, class: +f.class, section: +f.section, class_roll: +f.class_roll };
    try {
      const saved = await api(editing ? "/students/" + s.roll : "/students", { method: editing ? "PUT" : "POST", body });
      closeModal($("#studentModal"));
      toast(editing ? "Changes saved" : `${saved.name} added with roll ${saved.roll}`);
      loadStudents();
      if (editing && $("#profileModal").classList.contains("open")) openProfile(saved.roll);
    } catch (err) { handleError(err); }
  };
  openModal($("#studentModal"));
}

// ---------- Edit marks ----------
function openMarks(s, results, subjects, examId) {
  examId = examId || (exams[0] && exams[0].id);
  const form = $("#marksForm");
  const marksFor = (id) => {
    const r = results.find((x) => x.exam_id === id);
    const map = {};
    (r ? r.subjects : []).forEach((x) => (map[x.subject] = x.obtained));
    return map;
  };
  const draw = (id) => {
    const current = marksFor(id);
    form.innerHTML = `
      <div class="form-head">
        <div><h3>Marks · ${esc(s.name)}</h3><p>Roll ${esc(s.roll)} · out of 100 in each subject</p></div>
        <button class="modal-close" data-close aria-label="Close" type="button">${ICON_CLOSE}</button>
      </div>
      <div class="modal-body">
        <div class="field" style="margin-bottom:16px"><label>Exam</label>
          <select name="exam_id">${exams.map((e) => `<option value="${e.id}" ${e.id === id ? "selected" : ""}>${esc(e.name)} · ${esc(e.held)}</option>`).join("")}</select>
        </div>
        <div class="marks-grid">
          ${subjects.map((sub) => `
            <div class="mark-field">
              <label for="m_${esc(sub)}">${esc(sub)}</label>
              <input id="m_${esc(sub)}" data-subject="${esc(sub)}" type="number" min="0" max="100" value="${current[sub] ?? ""}" required>
              <span class="grade-slot"></span>
            </div>`).join("")}
        </div>
      </div>
      <div class="modal-actions">
        <button class="btn btn-ghost btn-sm" data-close type="button">Cancel</button>
        <button class="btn btn-navy btn-sm" type="submit">Save marks</button>
      </div>`;
    const showGrades = () => form.querySelectorAll(".mark-field").forEach((f) => {
      const v = f.querySelector("input").value;
      const g = v === "" ? "" : GRADES.find(([range]) => +v >= +range.split("–")[0].trim())?.[1];
      f.querySelector(".grade-slot").innerHTML = g ? gradeBadge(g) : "";
    });
    form.oninput = showGrades;
    showGrades();
    form.querySelector("[name=exam_id]").onchange = (e) => draw(+e.target.value);
  };
  form.onsubmit = async (e) => {
    e.preventDefault();
    const examID = +form.querySelector("[name=exam_id]").value;
    const marks = {};
    form.querySelectorAll("[data-subject]").forEach((i) => (marks[i.dataset.subject] = +i.value));
    try {
      await api(`/students/${s.roll}/marks`, { method: "PUT", body: { exam_id: examID, marks } });
      closeModal($("#marksModal"));
      toast("Marks saved");
      const index = exams.findIndex((x) => x.id === examID);
      openProfile(s.roll, Math.max(0, index));
      loadStudents();
    } catch (err) { handleError(err); }
  };
  draw(examId);
  openModal($("#marksModal"));
}

// ---------- Notices ----------
async function loadNotices() {
  try {
    const list = await api("/notices");
    $("#adminNotices").innerHTML = list.map((n) => {
      const d = new Date(n.posted_on + "T00:00:00");
      return `
        <div class="admin-notice">
          <div class="date-tile"><b>${d.getDate()}</b><span>${d.toLocaleDateString("en-GB", { month: "short" })}</span></div>
          <div>
            <div class="tags"><span class="tag tag-${esc(n.category)}">${esc(n.category)}</span>${n.important ? `<span class="tag tag-important">Important</span>` : ""}</div>
            <h4>${esc(n.title)}</h4><p>${esc(n.body)}</p>
          </div>
          <button class="icon-btn danger" data-id="${n.id}" title="Delete notice" aria-label="Delete notice">${ICON.trash}</button>
        </div>`;
    }).join("") || `<p class="empty">No notices yet.</p>`;
  } catch (err) { handleError(err); }
}
$("#adminNotices").addEventListener("click", async (e) => {
  const b = e.target.closest("[data-id]");
  if (!b || !confirm("Delete this notice?")) return;
  try { await api("/notices/" + b.dataset.id, { method: "DELETE" }); toast("Notice deleted"); loadNotices(); } catch (err) { handleError(err); }
});
$("#noticeForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const f = new FormData(e.target);
  try {
    await api("/notices", { method: "POST", body: { title: f.get("title"), body: f.get("body"), category: f.get("category"), important: f.get("important") === "on" } });
    e.target.reset();
    toast("Notice posted on the home page");
    loadNotices();
  } catch (err) { handleError(err); }
});

// ---------- Inbox ----------
async function loadInbox() {
  try {
    const d = await api("/inbox");
    $("#admissionRows").innerHTML = d.admissions.length ? d.admissions.map((a) => `
      <tr style="cursor:default">
        <td><b>${esc(a.student_name)}</b></td><td>Class ${a.class}</td><td>${esc(a.parent_name)}</td>
        <td>${esc(a.phone)}</td><td style="white-space:normal;max-width:300px">${esc(a.message) || "–"}</td><td>${esc(a.created_at)}</td>
      </tr>`).join("") : `<tr><td colspan="6" class="empty">No admission enquiries yet. They appear here when someone fills in the form on the home page.</td></tr>`;
    $("#messageList").innerHTML = d.messages.length ? d.messages.map((m) => `
      <div class="msg">
        <header><b>${esc(m.name)} · ${esc(m.subject) || "No subject"}</b><small>${esc(m.email)} · ${esc(m.created_at)}</small></header>
        <p>${esc(m.message)}</p>
        ${m.reply ? `<div class="msg-reply"><small>You replied · ${esc(m.replied_at)}</small><p>${esc(m.reply)}</p></div>` : ""}
        <form class="reply-form" data-reply-msg="${m.id}">
          <textarea name="reply" rows="2" placeholder="${m.reply ? "Send another reply…" : "Write a reply. It goes to " + esc(m.email)}" required></textarea>
          <button class="btn btn-navy btn-sm" type="submit">${m.reply ? "Reply again" : "Send reply"}</button>
        </form>
      </div>`).join("") : `<p class="empty">No messages yet.</p>`;
  } catch (err) { handleError(err); }
}

$("#messageList").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  const button = form.querySelector("button");
  button.disabled = true;
  try {
    const r = await api(`/messages/${form.dataset.replyMsg}/reply`, { method: "POST", body: { reply: form.reply.value.trim() } });
    toast(r.message, r.emailed);
    loadInbox();
    loadOverview();
  } catch (err) { handleError(err); }
  finally { button.disabled = false; }
});

// ---------- Public chat ----------
async function loadChatAdmin() {
  try {
    const list = (await api("/chat")).reverse();
    $("#chatAdminList").innerHTML = list.length ? list.map((m) => `
      <div class="msg">
        <header><b>${esc(m.name)}</b><small>${esc(m.created_at)}</small></header>
        <p>${esc(m.message)}</p>
        ${m.reply ? `<div class="msg-reply"><small>Your public reply · ${esc(m.replied_at)}</small><p>${esc(m.reply)}</p></div>` : ""}
        <form class="reply-form" data-chat="${m.id}">
          <textarea name="reply" rows="2" placeholder="Reply for everyone to see…">${esc(m.reply)}</textarea>
          <button class="btn btn-navy btn-sm" type="submit">${m.reply ? "Update reply" : "Reply"}</button>
          <button class="btn btn-danger btn-sm" type="button" data-del-chat="${m.id}">Delete</button>
        </form>
      </div>`).join("") : `<p class="empty">No chat messages yet.</p>`;
  } catch (err) { handleError(err); }
}
$("#chatAdminList").addEventListener("submit", async (e) => {
  e.preventDefault();
  try {
    await api(`/chat/${e.target.dataset.chat}/reply`, { method: "POST", body: { reply: e.target.reply.value.trim() } });
    toast("Reply posted in the chat");
    loadChatAdmin();
    loadOverview();
  } catch (err) { handleError(err); }
});
$("#chatAdminList").addEventListener("click", async (e) => {
  const id = e.target.dataset.delChat;
  if (!id || !confirm("Delete this chat message for everyone?")) return;
  try {
    await api(`/chat/${id}`, { method: "DELETE" });
    toast("Message deleted");
    loadChatAdmin();
    loadOverview();
  } catch (err) { handleError(err); }
});
