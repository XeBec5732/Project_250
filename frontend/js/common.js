// Shared helpers for every page: API calls, safe HTML, avatars, grades and marksheets.

async function api(path, options = {}) {
  const res = await fetch("/api" + path, {
    method: options.method || "GET",
    headers: options.body ? { "Content-Type": "application/json" } : {},
    body: options.body ? JSON.stringify(options.body) : undefined,
    credentials: "same-origin",
  });
  let data = null;
  try { data = await res.json(); } catch { /* empty reply */ }
  if (!res.ok) {
    const err = new Error((data && data.error) || "Something went wrong (" + res.status + ")");
    err.status = res.status;
    throw err;
  }
  return data;
}

// Escape text before putting it into HTML (stops broken pages and script injection).
function esc(value) {
  return String(value ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

function initials(name) {
  const parts = String(name).replace(/^(Md\.|Mr\.|Mrs\.|Br\.)\s*/i, "").split(/\s+/).filter(Boolean);
  return ((parts[0] || "?")[0] + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
}

// Each name always gets the same nice gradient.
const AVATAR_GRADIENTS = [
  ["#2c4fb8", "#12224a"], ["#f2a93b", "#d06b12"], ["#ef6f5e", "#b8402f"], ["#12a594", "#0b6b60"],
  ["#7c5cff", "#4b2fc2"], ["#e0559b", "#a52a6b"], ["#3aa0e8", "#1c5f9c"], ["#59b85c", "#2f7a32"],
];
function avatarStyle(name) {
  let h = 0;
  for (const ch of String(name)) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  const [a, b] = AVATAR_GRADIENTS[h % AVATAR_GRADIENTS.length];
  return `background: linear-gradient(135deg, ${a}, ${b})`;
}
function avatar(name, extraClass = "") {
  return `<div class="avatar ${extraClass}" style="${avatarStyle(name)}" aria-hidden="true">${esc(initials(name))}</div>`;
}

const GRADES = [
  ["80 – 100", "A+", "5.00"], ["70 – 79", "A", "4.00"], ["60 – 69", "A-", "3.50"],
  ["50 – 59", "B", "3.00"], ["40 – 49", "C", "2.00"], ["33 – 39", "D", "1.00"], ["0 – 32", "F", "0.00"],
];
function gradeClass(g) {
  return "g-" + String(g).replace("+", "p").replace("-", "m");
}
function gradeBadge(g) {
  return `<span class="grade ${gradeClass(g)}">${esc(g)}</span>`;
}

function pad2(n) { return String(n).padStart(2, "0"); }
function ordinal(n) {
  const s = ["th", "st", "nd", "rd"], v = n % 100;
  return n + (s[(v - 20) % 10] || s[v] || s[0]);
}
function formatDate(iso, opts = { day: "numeric", month: "short", year: "numeric" }) {
  const d = new Date(iso + "T00:00:00");
  return isNaN(d) ? iso : d.toLocaleDateString("en-GB", opts);
}

// Builds the exam tabs + marksheet. `results` is the list from the API (newest first).
function marksheetHTML(results, active = 0) {
  if (!results || !results.length) return `<p class="loading">No exam marks saved yet.</p>`;
  const tabs = results.map((r, i) =>
    `<button class="tab ${i === active ? "active" : ""}" data-exam-tab="${i}" type="button">${esc(r.exam)} · ${esc(r.held)}</button>`).join("");
  const r = results[active];
  const rows = r.subjects.map((s) => `
    <tr>
      <td><strong>${esc(s.subject)}</strong></td>
      <td class="num">100</td>
      <td class="num"><strong>${s.obtained}</strong></td>
      <td class="bar-cell"><div class="bar"><i style="width:${s.obtained}%"></i></div></td>
      <td class="num">${gradeBadge(s.grade)}</td>
      <td class="num">${s.point.toFixed(2)}</td>
    </tr>`).join("");
  return `
    <div class="tabs no-print" role="tablist">${tabs}</div>
    <div class="summary">
      <div class="gpa"><b>${r.gpa.toFixed(2)}</b><span>GPA</span></div>
      <div><b>${gradeBadge(r.grade)}</b><span>Grade</span></div>
      <div><b>${r.total}<small style="font-size:.9rem;color:var(--muted)">/${r.full_marks}</small></b><span>${r.percentage}%</span></div>
      <div><b>${r.position ? ordinal(r.position) : "–"}</b><span>Position of ${r.class_size}</span></div>
    </div>
    <table class="marksheet">
      <thead><tr><th>Subject</th><th class="num">Full</th><th class="num">Obtained</th><th class="bar-cell"></th><th class="num">Grade</th><th class="num">Point</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>
    <p style="margin:16px 0 0;font-weight:700;color:${r.passed ? "var(--teal)" : "#c8402f"}">
      ${r.passed ? "✔ Passed" : "✘ Failed in one or more subjects"} · ${esc(r.exam)}, ${esc(r.held)}
    </p>`;
}

const ICON_CLOSE = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>`;

function openModal(modal) {
  modal.classList.add("open");
  document.body.style.overflow = "hidden";
  const focusable = modal.querySelector("button, input, select");
  if (focusable) focusable.focus();
}
function closeModal(modal) {
  modal.classList.remove("open");
  if (!document.querySelector(".modal.open")) document.body.style.overflow = "";
}
// close a popup with the X, Escape key or a click on the dark background
document.addEventListener("click", (e) => {
  if (e.target.classList.contains("modal")) closeModal(e.target);
  const btn = e.target.closest("[data-close]");
  if (btn) closeModal(btn.closest(".modal"));
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") document.querySelectorAll(".modal.open").forEach(closeModal);
});

// Shows a message after a form is sent.
function setStatus(el, text, ok) {
  el.textContent = text;
  el.className = "form-status " + (ok ? "ok" : "err");
}
