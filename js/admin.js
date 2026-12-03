// Admin panel

// ---------- Sidebar tabs ----------
document.querySelectorAll(".sidebar button").forEach(button => {
  button.addEventListener("click", () => {
    document.querySelectorAll(".sidebar button").forEach(b => b.classList.toggle("active", b === button));
    document.querySelectorAll(".tab").forEach(t => t.classList.toggle("active", t.id === "tab-" + button.dataset.tab));
  });
});

function deleteButton(url) {
  return `<button class="btn btn-small btn-danger" data-delete="${url}">Delete</button>`;
}

// ---------- Load each table ----------

async function loadStats() {
  const stats = await api("/api/admin/stats");
  for (const name in stats) document.getElementById("count-" + name).textContent = stats[name];
}

async function loadStudents() {
  const list = await api("/api/admin/students");
  document.getElementById("students-table").innerHTML = list.map(s => `
    <tr><td>${escapeHtml(s.student_id)}</td><td>${escapeHtml(s.name)}</td><td>${s.class}</td>
        <td>${escapeHtml(s.section)}</td><td>${s.roll}</td><td>${escapeHtml(s.guardian)}</td>
        <td>${deleteButton("/api/admin/students/" + s.id)}</td></tr>`).join("");
}

async function loadTeachers() {
  const list = await api("/api/teachers");
  document.getElementById("teachers-table").innerHTML = list.map(t => `
    <tr><td>${escapeHtml(t.name)}</td><td>${escapeHtml(t.designation)}</td><td>${escapeHtml(t.subject)}</td>
        <td>${escapeHtml(t.qualification)}</td><td>${deleteButton("/api/admin/teachers/" + t.id)}</td></tr>`).join("");
}

async function loadNotices() {
  const list = await api("/api/notices");
  document.getElementById("notices-table").innerHTML = list.map(n => `
    <tr><td>${new Date(n.created_at).toLocaleDateString("en-GB")}</td><td>${escapeHtml(n.title)}</td>
        <td>${n.important ? '<span class="tag tag-red">Important</span>' : ""}</td>
        <td>${deleteButton("/api/admin/notices/" + n.id)}</td></tr>`).join("");
}

async function loadActivities() {
  const list = await api("/api/activities");
  document.getElementById("activities-table").innerHTML = list.map(a => `
    <tr><td>${escapeHtml(a.title)}</td><td>${escapeHtml(a.category)}</td><td>${escapeHtml(a.schedule)}</td>
        <td>${deleteButton("/api/admin/activities/" + a.id)}</td></tr>`).join("");
}

// Search box above the students table: hide rows that don't match
document.getElementById("student-search").addEventListener("input", (e) => {
  const text = e.target.value.toLowerCase();
  document.querySelectorAll("#students-table tr").forEach(row => {
    row.style.display = row.textContent.toLowerCase().includes(text) ? "" : "none";
  });
});

// ---------- Results of one student ----------

let currentStudent = "";

async function loadResults() {
  if (!currentStudent) return;
  const message = document.getElementById("find-message");
  try {
    const data = await api("/api/admin/results?student=" + encodeURIComponent(currentStudent));
    const s = data.student;
    message.textContent = "";
    document.getElementById("result-area").style.display = "block";
    document.getElementById("result-student").textContent = `${s.name} · Class ${s.class}${s.section} · Roll ${s.roll}`;
    document.getElementById("marks-student-id").value = s.student_id;

    document.getElementById("result-tables").innerHTML = data.exams.map(e => `
      <div class="panel">
        <h3>${escapeHtml(e.exam)} <span class="muted" style="font-size:15px">· GPA ${e.gpa.toFixed(2)} (${e.grade})</span></h3>
        <table>
          <thead><tr><th>Subject</th><th>Marks</th><th>Grade</th><th></th></tr></thead>
          <tbody>${e.subjects.map(sub => `
            <tr><td>${escapeHtml(sub.subject)}</td><td>${sub.marks}</td><td class="grade ${sub.grade === "F" ? "F" : ""}">${sub.grade}</td>
                <td>${deleteButton("/api/admin/results/" + sub.id)}</td></tr>`).join("")}
          </tbody>
        </table>
      </div>`).join("") || '<p class="muted">No marks yet for this student.</p>';
  } catch (err) {
    document.getElementById("result-area").style.display = "none";
    message.className = "message error";
    message.textContent = err.message;
  }
}

document.getElementById("find-student").addEventListener("submit", (e) => {
  e.preventDefault();
  currentStudent = document.getElementById("find-id").value.trim();
  loadResults();
});

// ---------- Reload everything ----------

async function loadAll() {
  try {
    await Promise.all([loadStats(), loadStudents(), loadTeachers(), loadNotices(), loadActivities()]);
    await loadResults();
  } catch (err) {
    location.href = "login.html?admin"; // not logged in as admin
  }
}

// ---------- Every "Add" form works the same way ----------
// It reads the inputs, sends them as JSON to the URL in data-url, then reloads the tables.

document.querySelectorAll(".add-form").forEach(form => {
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const data = {};
    form.querySelectorAll("input, textarea").forEach(input => {
      if (input.type === "checkbox") data[input.name] = input.checked;
      else if (input.type === "number") data[input.name] = Number(input.value);
      else data[input.name] = input.value.trim();
    });

    const message = form.querySelector(".message");
    try {
      const result = await api(form.dataset.url, "POST", data);
      message.className = "message success";
      message.textContent = result.message;
      form.querySelectorAll("input:not([type=hidden]), textarea").forEach(input => {
        if (input.name !== "exam") input.type === "checkbox" ? (input.checked = false) : (input.value = "");
      });
      loadAll();
    } catch (err) {
      message.className = "message error";
      message.textContent = err.message;
    }
  });
});

// ---------- Delete buttons ----------
document.addEventListener("click", async (e) => {
  const url = e.target.dataset?.delete;
  if (!url) return;
  if (!confirm("Are you sure you want to delete this?")) return;
  await api(url, "DELETE");
  loadAll();
});

document.querySelector(".logout").addEventListener("click", async () => {
  await api("/api/logout", "POST");
  location.href = "login.html";
});

loadAll();
