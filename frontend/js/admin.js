// admin.js - admin panel

const main = document.getElementById("main");
const title = document.getElementById("title");

// The fields of each table and how to show them in the form.
// type: text, textarea, number, date, checkbox, select, image (upload), pdf (upload)
const tables = {
  teachers: {
    title: "Teachers",
    fields: [
      { name: "name", label: "Name" },
      { name: "designation", label: "Designation" },
      { name: "subject", label: "Subject" },
      { name: "qualification", label: "Qualification" },
      { name: "photo", label: "Photo", type: "image" },
      { name: "username", label: "Login username (for teacher login)" },
    ],
  },
  notices: {
    title: "Notices",
    fields: [
      { name: "title", label: "Title" },
      { name: "category", label: "Category", type: "select", options: ["academic", "exam", "admission", "event", "holiday", "general"] },
      { name: "description", label: "Description", type: "textarea" },
      { name: "pdf", label: "PDF file", type: "pdf" },
      { name: "important", label: "Important (show on top)", type: "checkbox" },
    ],
  },
  events: {
    title: "Sports & Activities",
    fields: [
      { name: "title", label: "Title" },
      { name: "type", label: "Type", type: "select", options: ["sports", "activity"] },
      { name: "category", label: "Category (cricket, football, debate, science fair...)" },
      { name: "description", label: "Description", type: "textarea" },
      { name: "event_date", label: "Date", type: "date" },
      { name: "image", label: "Photo", type: "image" },
    ],
  },
  staff: {
    title: "Administration",
    fields: [
      { name: "name", label: "Name" },
      { name: "designation", label: "Designation" },
      { name: "category", label: "Group", type: "select", options: ["head", "office", "committee"] },
      { name: "description", label: "Description", type: "textarea" },
    ],
  },
  alumni: {
    title: "Alumni",
    fields: [
      { name: "name", label: "Name" },
      { name: "batch", label: "SSC batch (year)", type: "number" },
      { name: "profession", label: "Profession" },
      { name: "quote", label: "Quote" },
    ],
  },
  gallery: {
    title: "Gallery",
    fields: [
      { name: "title", label: "Caption" },
      { name: "image", label: "Image", type: "image" },
    ],
  },
};

// ---------- dashboard ----------
async function showDashboard() {
  title.textContent = "Dashboard";
  const c = await api("GET", "/api/admin/dashboard");
  main.innerHTML = `
    <div class="stat-cards">
      <div class="card"><b>${c.visitors}</b>Total visitors</div>
      <div class="card"><b>${c.teachers}</b>Teachers</div>
      <div class="card"><b>${c.students}</b>Students</div>
      <div class="card"><b>${c.notices}</b>Notices</div>
      <div class="card"><b>${c.events}</b>Sports & activities</div>
      <div class="card"><b>${c.alumni}</b>Alumni</div>
      <div class="card"><b>${c.pending}</b>Pending admissions</div>
      <div class="card"><b>${c.admissions}</b>All admissions</div>
    </div>
    <div class="card"><h3>Website content</h3><div id="dash-chart"></div></div>`;
  barChart(document.getElementById("dash-chart"), [
    { label: "Teachers", value: c.teachers }, { label: "Notices", value: c.notices },
    { label: "Events", value: c.events }, { label: "Alumni", value: c.alumni }, { label: "Admissions", value: c.admissions },
  ]);
}

// ---------- tables (list + add + edit + delete) ----------
let currentTable = "";
let currentRows = [];

async function showTable(name) {
  currentTable = name;
  const table = tables[name];
  title.textContent = table.title;
  currentRows = await api("GET", "/api/admin/" + name);

  const shownFields = table.fields.filter(f => f.type !== "textarea").slice(0, 4);
  let html = `<button class="btn" onclick="openForm(null)">+ Add new</button><br><br>
    <table><tr>${shownFields.map(f => `<th>${f.label}</th>`).join("")}<th></th></tr>`;

  currentRows.forEach((row, i) => {
    html += "<tr>" + shownFields.map(f => {
      if (f.type === "image") return `<td>${row[f.name] ? `<img src="${safe(row[f.name])}" width="50">` : "-"}</td>`;
      if (f.type === "checkbox") return `<td>${row[f.name] ? "✔" : ""}</td>`;
      return `<td>${safe(row[f.name])}</td>`;
    }).join("");
    html += `<td>
        <button class="btn btn-small btn-blue" onclick="openForm(${i})">Edit</button>
        ${name === "teachers" ? `<button class="btn btn-small btn-gray" onclick="teacherPassword(${row.id})">Password</button>` : ""}
        <button class="btn btn-small" onclick="deleteRow(${row.id})">Delete</button>
      </td></tr>`;
  });
  main.innerHTML = html + "</table>";
}

function fieldHTML(f, value) {
  value = value == null ? "" : value;
  if (f.type === "textarea") return `<textarea name="${f.name}">${safe(value)}</textarea>`;
  if (f.type === "checkbox") return `<input type="checkbox" name="${f.name}" ${value ? "checked" : ""} style="width:auto">`;
  if (f.type === "select") return `<select name="${f.name}">${f.options.map(o => `<option ${o === value ? "selected" : ""}>${o}</option>`).join("")}</select>`;
  if (f.type === "image" || f.type === "pdf") {
    return `<input name="${f.name}" value="${safe(value)}" placeholder="upload a file or paste a link">
            <input type="file" onchange="uploadTo(this, '${f.name}')" accept="${f.type === "pdf" ? ".pdf" : ".jpg,.jpeg,.png"}">`;
  }
  return `<input type="${f.type || "text"}" name="${f.name}" value="${safe(value)}">`;
}

function openForm(index) {
  const table = tables[currentTable];
  const row = index === null ? {} : currentRows[index];
  document.getElementById("popup-box").innerHTML = `
    <h2>${index === null ? "Add" : "Edit"} - ${table.title}</h2>
    <div id="form-message"></div>
    <form id="row-form">
      ${table.fields.map(f => `<label>${f.label}</label>${fieldHTML(f, row[f.name])}`).join("")}
      <button class="btn">Save</button>
      <button type="button" class="btn btn-gray" onclick="closePopup()">Cancel</button>
    </form>`;
  document.getElementById("popup").classList.add("show");

  document.getElementById("row-form").onsubmit = async function (event) {
    event.preventDefault();
    const data = {};
    for (const f of table.fields) {
      const input = this.elements[f.name];
      data[f.name] = f.type === "checkbox" ? input.checked : input.value;
    }
    try {
      if (index === null) await api("POST", "/api/admin/" + currentTable, data);
      else await api("PUT", "/api/admin/" + currentTable + "/" + row.id, data);
      closePopup();
      showTable(currentTable);
    } catch (error) {
      document.getElementById("form-message").innerHTML = `<div class="message error">${safe(error.message)}</div>`;
    }
  };
}

// upload a file and put its link into the text box
async function uploadTo(fileInput, fieldName) {
  const form = new FormData();
  form.append("file", fileInput.files[0]);
  const response = await fetch("/api/upload", { method: "POST", body: form });
  const result = await response.json();
  if (response.ok) fileInput.form.elements[fieldName].value = result.url;
  else alert(result.error);
}

async function deleteRow(id) {
  if (!confirm("Are you sure you want to delete this?")) return;
  await api("DELETE", "/api/admin/" + currentTable + "/" + id);
  showTable(currentTable);
}

async function teacherPassword(id) {
  const password = prompt("New login password for this teacher (at least 6 characters):");
  if (!password) return;
  try {
    await api("PUT", "/api/admin/teachers/" + id + "/password", { password: password });
    alert("Password saved");
  } catch (error) {
    alert(error.message);
  }
}

function closePopup() {
  document.getElementById("popup").classList.remove("show");
}

// ---------- admissions ----------
async function showAdmissions() {
  title.textContent = "Admission Applications";
  const list = await api("GET", "/api/admin/admissions");
  main.innerHTML = `<table>
    <tr><th>Date</th><th>Applicant</th><th>Class</th><th>Guardian</th><th>Phone</th><th>Previous school</th><th>Message</th><th>Status</th><th></th></tr>
    ${list.map(a => `<tr>
      <td>${formatDate(a.created_at)}</td><td>${safe(a.applicant_name)}</td><td>${safe(a.class)}</td>
      <td>${safe(a.guardian_name)}</td><td>${safe(a.guardian_phone)}</td><td>${safe(a.previous_school)}</td><td>${safe(a.message)}</td>
      <td><select onchange="setAdmissionStatus(${a.id}, this.value)" style="margin:0">
        ${["pending", "accepted", "rejected"].map(s => `<option ${s === a.status ? "selected" : ""}>${s}</option>`).join("")}
      </select></td>
      <td><button class="btn btn-small" onclick="deleteAdmission(${a.id})">Delete</button></td>
    </tr>`).join("")}
  </table>${list.length === 0 ? "<p>No applications yet.</p>" : ""}`;
}

async function setAdmissionStatus(id, status) {
  await api("PUT", "/api/admin/admissions/" + id, { status: status });
}

async function deleteAdmission(id) {
  if (!confirm("Delete this application?")) return;
  await api("DELETE", "/api/admin/admissions/" + id);
  showAdmissions();
}

// ---------- school info ----------
async function showSchoolInfo() {
  title.textContent = "School Information";
  const s = await api("GET", "/api/school");
  const fields = [
    ["name", "School name"], ["motto", "Motto"], ["address", "Address"], ["phone", "Phone"], ["email", "Email"],
    ["facebook", "Facebook page link"], ["about", "Introduction"], ["history", "History"], ["mission", "Mission"],
    ["vision", "Vision"], ["philosophy", "Educational philosophy"], ["campus_info", "Campus information"],
    ["principal_name", "Headmaster name"], ["principal_message", "Headmaster's message"], ["admission_info", "Admission information"],
  ];
  main.innerHTML = `<div id="form-message"></div><form id="school-form" class="card">
    ${fields.map(([name, label]) => `<label>${label}</label>
      ${["about", "history", "mission", "vision", "philosophy", "campus_info", "principal_message", "admission_info"].includes(name)
        ? `<textarea name="${name}">${safe(s[name])}</textarea>` : `<input name="${name}" value="${safe(s[name])}">`}`).join("")}
    <button class="btn">Save</button></form>`;

  document.getElementById("school-form").onsubmit = async function (event) {
    event.preventDefault();
    try {
      await api("PUT", "/api/admin/school", Object.fromEntries(new FormData(this)));
      document.getElementById("form-message").innerHTML = '<div class="message success">Saved!</div>';
    } catch (error) {
      document.getElementById("form-message").innerHTML = `<div class="message error">${safe(error.message)}</div>`;
    }
  };
}

// ---------- password + logout (same idea in all three panels) ----------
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

// if the user is not logged in as admin, send them to the login page
api("GET", "/api/me").then(user => {
  if (user.role !== "admin") location.href = "login.html";
  else showDashboard();
}).catch(() => location.href = "login.html");
