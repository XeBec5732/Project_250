// Shared JavaScript for all pages

// api() calls the Go backend and returns the JSON answer.
// If the server sends an error, it throws it so we can show the message.
// If the Go server is not running (for example VS Code Live Server), it uses demo mode (js/demo.js).
async function api(url, method = "GET", data = null) {
  const options = { method, headers: {} };
  if (data) {
    options.headers["Content-Type"] = "application/json";
    options.body = JSON.stringify(data);
  }

  let response;
  try {
    response = await fetch(url, options);
  } catch {
    return demoApi(url, method, data); // no server at all (file opened directly)
  }
  if (!(response.headers.get("Content-Type") || "").includes("application/json")) {
    return demoApi(url, method, data); // a static server answered, not our Go API
  }

  const result = await response.json();
  if (!response.ok) throw new Error(result.error || "Something went wrong");
  return result;
}

// escapeHtml stops HTML tags inside data from running on the page
function escapeHtml(text) {
  const div = document.createElement("div");
  div.textContent = text ?? "";
  return div.innerHTML;
}

// "Mr. Subrata Mondal" -> "SM"
function initials(name) {
  const words = name.replace(/^(Mr|Mrs|Ms|Md|Dr)\.\s*/g, "").replace(/\b(Md)\.\s*/g, "").split(" ");
  return (words[0][0] + (words.length > 1 ? words[words.length - 1][0] : "")).toUpperCase();
}

// ---------- Build HTML for each kind of data ----------

function teacherCard(t) {
  return `
    <div class="card teacher">
      <div class="avatar">${initials(t.name)}</div>
      <h3>${escapeHtml(t.name)}</h3>
      <div class="role">${escapeHtml(t.designation)}</div>
      <p>${escapeHtml(t.subject)}</p>
      <p>${escapeHtml(t.qualification)}</p>
    </div>`;
}

function activityCard(a, index) {
  return `
    <div class="card activity">
      <div class="num">${String(index + 1).padStart(2, "0")}</div>
      <h3>${escapeHtml(a.title)}</h3>
      <p>${escapeHtml(a.description)}</p>
      <div class="meta"><span class="tag">${escapeHtml(a.category)}</span><span>${escapeHtml(a.schedule)}</span></div>
    </div>`;
}

function noticeRow(n) {
  const date = new Date(n.created_at);
  const month = date.toLocaleString("en", { month: "short" }) + " " + date.getFullYear();
  return `
    <div class="notice">
      <div class="date"><strong>${date.getDate()}</strong><span>${month}</span></div>
      <div>
        <h3>${escapeHtml(n.title)} ${n.important ? '<span class="tag tag-red">Important</span>' : ""}</h3>
        <p>${escapeHtml(n.body)}</p>
      </div>
    </div>`;
}

// ---------- Fill the page ----------
// Each page has empty boxes with these ids. We only fill the boxes that exist on the page.

async function fillPage() {
  const teachers = document.getElementById("teachers");
  const activities = document.getElementById("activities");
  const notices = document.getElementById("notices");

  // show "Loading..." until the data comes
  [teachers, activities, notices].forEach(box => {
    if (box) box.innerHTML = '<p class="muted">Loading…</p>';
  });

  try {
    if (teachers) {
      const list = await api("/api/teachers");
      const limit = Number(teachers.dataset.limit) || list.length;
      teachers.innerHTML = list.slice(0, limit).map(teacherCard).join("") || '<p class="muted">No teachers added yet.</p>';
    }
    if (activities) {
      const list = await api("/api/activities");
      const limit = Number(activities.dataset.limit) || list.length;
      activities.innerHTML = list.slice(0, limit).map(activityCard).join("") || '<p class="muted">No activities added yet.</p>';
    }
    if (notices) {
      const limit = notices.dataset.limit || 100;
      const list = await api("/api/notices?limit=" + limit);
      notices.innerHTML = list.length ? list.map(noticeRow).join("") : '<p class="muted">No notices yet.</p>';
    }
  } catch (err) {
    console.error(err);
    [teachers, activities, notices].forEach(box => {
      if (box) box.innerHTML = '<p class="message error">Could not load data. Please try again later.</p>';
    });
  }
}

// Mobile menu button
document.querySelector(".menu-btn")?.addEventListener("click", () => {
  document.querySelector(".nav-links").classList.toggle("open");
});

// Notices page: checkbox to show only important notices
document.getElementById("only-important")?.addEventListener("change", (e) => {
  document.querySelectorAll("#notices .notice").forEach(notice => {
    const important = notice.querySelector(".tag-red");
    notice.style.display = e.target.checked && !important ? "none" : "";
  });
});

// Footer year updates by itself
document.querySelectorAll(".year").forEach(el => (el.textContent = new Date().getFullYear()));

fillPage();
