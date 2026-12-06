// Student portal: the logged-in student's own profile, marksheets and password.

const $ = (sel) => document.querySelector(sel);

const ICONS = {
  drop: `<svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 2.7S5 10.4 5 15a7 7 0 0 0 14 0c0-4.6-7-12.3-7-12.3z"/></svg>`,
  person: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M4 21v-1a6 6 0 0 1 6-6h4a6 6 0 0 1 6 6v1"/></svg>`,
  heart: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8L12 21l8.8-8.6a5.5 5.5 0 0 0 0-7.8z"/></svg>`,
  cal: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2"/><path d="M16 2v4M8 2v4M3 10h18"/></svg>`,
  book: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20V3H6.5A2.5 2.5 0 0 0 4 5.5v14z"/></svg>`,
  phone: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1.9.4 1.8.7 2.7a2 2 0 0 1-.5 2.1L8 9.8a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.4c.9.3 1.8.6 2.7.7a2 2 0 0 1 1.7 2z"/></svg>`,
  pin: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 10c0 7-9 13-9 13S3 17 3 10a9 9 0 0 1 18 0z"/><circle cx="12" cy="10" r="3"/></svg>`,
  lock: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`,
};

let toastTimer;
function toast(text, ok = true) {
  const t = $("#toast");
  t.textContent = text;
  t.className = "toast show " + (ok ? "ok" : "err");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove("show"), 2600);
}

$("#logoutBtn").addEventListener("click", async () => {
  await api("/student/logout", { method: "POST" }).catch(() => {});
  location.href = "login.html";
});

api("/student/me").then(render).catch(() => location.replace("login.html"));

// short names so the weekly table fits
const SHORT = { "Bangladesh & Global Studies": "BGS", "Religion & Moral Education": "Religion", "Physical Education": "P.E.", "Mathematics": "Math" };

function routineHTML(routine, s) {
  if (!routine) return "";
  const today = new Date().toLocaleDateString("en-GB", { weekday: "long" });
  const todayRow = routine.days.find((d) => d.day === today);
  const head = routine.periods.map((p) =>
    `<th class="${p.break ? "rt-break" : ""}">${esc(p.label)}<small>${esc(p.time)}</small></th>`).join("");
  const rows = routine.days.map((d) => {
    let i = 0;
    const tds = routine.periods.map((p) => {
      if (p.break) return `<td class="rt-break" aria-label="Tiffin break">☕</td>`;
      const slot = d.slots[i++];
      return `<td title="${esc(slot.subject)} · ${esc(slot.teacher)}"><b>${esc(SHORT[slot.subject] || slot.subject)}</b><small>${esc(slot.teacher)}</small></td>`;
    }).join("");
    return `<tr class="${d.day === today ? "rt-today" : ""}"><th>${esc(d.day)}${d.day === today ? "<small>Today</small>" : ""}</th>${tds}</tr>`;
  }).join("");

  let todayList;
  if (todayRow) {
    let i = 0;
    todayList = routine.periods.map((p) => {
      if (p.break) return `<li class="rt-break-item"><span>${esc(p.time)}</span><b>Tiffin break</b></li>`;
      const slot = todayRow.slots[i++];
      return `<li><span>${esc(p.label)} · ${esc(p.time)}</span><b>${esc(slot.subject)}</b><small>${esc(slot.teacher)}</small></li>`;
    }).join("");
  }

  return `
    <section class="card panel" id="routine">
      <div class="panel-head">
        <h3>Class routine</h3>
        <small>Class ${pad2(s.class)}, Section ${pad2(s.section)} · Sunday to Thursday</small>
      </div>
      <div class="rt-today-box">
        <h4>${todayRow ? "Today, " + esc(today) : esc(today) + ": no classes today, enjoy the weekend!"}</h4>
        ${todayRow ? `<ol class="rt-list">${todayList}</ol>` : ""}
      </div>
      <div class="table-wrap">
        <table class="routine-table">
          <thead><tr><th>Day</th>${head}</tr></thead>
          <tbody>${rows}</tbody>
        </table>
      </div>
    </section>`;
}

function render({ student: s, results, default_password, routine }) {
  const latest = results[0];
  const age = s.date_of_birth ? Math.floor((Date.now() - new Date(s.date_of_birth)) / 31557600000) : "";
  const row = (icon, label, value) => `<div class="info-row">${icon}<div><small>${label}</small><b>${esc(value) || "–"}</b></div></div>`;
  const firstName = s.name.split(" ")[0];

  // GPA of every exam, oldest first, as small bars
  const progress = [...results].reverse().map((r) => `
    <div class="progress-row">
      <span>${esc(r.exam)}<small>${esc(r.held)}</small></span>
      <div class="track"><i style="width:${(r.gpa / 5) * 100}%"></i></div>
      <b>${r.gpa.toFixed(2)}</b>
    </div>`).join("");

  $("#portal").innerHTML = `
    ${default_password ? `
      <div class="warn no-print">${ICONS.lock}
        <span>You are still using your roll number as your password. Please <a href="#password">change it</a> so nobody else can see your results.</span>
      </div>` : ""}

    <section class="welcome">
      ${avatar(s.name)}
      <div class="welcome-text">
        <p class="hello">Welcome back,</p>
        <h1>${esc(s.name)}</h1>
        <div class="roll-chips">
          <span>Roll no. <b>${esc(s.roll)}</b></span>
          <span>Class <b>${pad2(s.class)}</b></span><span>Section <b>${pad2(s.section)}</b></span><span>Roll <b>${pad2(s.class_roll)}</b></span>
        </div>
      </div>
      ${latest ? `
      <div class="welcome-stats">
        <div><b>${latest.gpa.toFixed(2)}</b><span>Last GPA</span></div>
        <div><b>${esc(latest.grade)}</b><span>Grade</span></div>
        <div><b>${latest.position ? ordinal(latest.position) : "–"}</b><span>In class</span></div>
      </div>` : ""}
    </section>

    <div class="portal-grid">
      <aside class="card panel">
        <div class="panel-head"><h3>My details</h3></div>
        <div class="info-list">
          <div class="blood-big">${ICONS.drop}<div><small>Blood group</small><b>${esc(s.blood_group) || "–"}</b></div></div>
          ${row(ICONS.person, "Father's name", s.father_name)}
          ${row(ICONS.heart, "Mother's name", s.mother_name)}
          ${row(ICONS.cal, "Date of birth", s.date_of_birth ? `${formatDate(s.date_of_birth)} (${age} years)` : "")}
          ${row(ICONS.book, "Religion · Gender", `${s.religion || "–"} · ${s.gender}`)}
          ${row(ICONS.phone, "Guardian phone", s.phone)}
          ${row(ICONS.pin, "Address", s.address)}
        </div>
        <p class="muted-note">Something wrong here? Tell your class teacher or the school office.</p>
      </aside>

      <div class="portal-main">
        ${routineHTML(routine, s)}

        <section class="card panel">
          <div class="panel-head">
            <h3>My marksheets</h3>
            <button class="btn btn-ghost btn-sm no-print" onclick="window.print()">Print</button>
          </div>
          <div id="marksheet"></div>
        </section>

        ${results.length > 1 ? `
        <section class="card panel no-print">
          <div class="panel-head"><h3>My progress</h3><small>GPA in each exam (out of 5)</small></div>
          ${progress}
        </section>` : ""}

        <form class="card panel no-print" id="password">
          <div class="panel-head"><h3>Change password</h3></div>
          <div class="form-grid three">
            <div class="field"><label for="cur">Current password</label><input id="cur" type="password" autocomplete="current-password" required></div>
            <div class="field"><label for="new1">New password</label><input id="new1" type="password" minlength="6" autocomplete="new-password" required></div>
            <div class="field"><label for="new2">Type it again</label><input id="new2" type="password" minlength="6" autocomplete="new-password" required></div>
          </div>
          <button class="btn btn-navy btn-sm" type="submit" style="margin-top:16px">Save new password</button>
          <p class="form-status" role="status"></p>
        </form>
      </div>
    </div>`;

  document.title = `${firstName}'s results · St. Joseph's High School`;

  const drawSheet = (active) => {
    $("#marksheet").innerHTML = marksheetHTML(results, active);
    $("#marksheet").querySelectorAll("[data-exam-tab]").forEach((t) =>
      t.addEventListener("click", () => drawSheet(+t.dataset.examTab)));
  };
  drawSheet(0);

  $("#password").addEventListener("submit", async (e) => {
    e.preventDefault();
    const status = e.target.querySelector(".form-status");
    if ($("#new1").value !== $("#new2").value) {
      setStatus(status, "The two new passwords are not the same", false);
      return;
    }
    try {
      await api("/student/password", { method: "POST", body: { current: $("#cur").value, new: $("#new1").value } });
      e.target.reset();
      setStatus(status, "", true);
      toast("Password changed");
      const warn = document.querySelector(".warn");
      if (warn) warn.remove();
    } catch (err) {
      setStatus(status, err.message, false);
    }
  });
}
