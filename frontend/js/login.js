/**
 * login.js — one page, three login types. Each role posts to its own Go
 * endpoint and receives its own HttpOnly session cookie:
 *   student → POST /api/student/login  → student/portal.html
 *   teacher → POST /api/teacher/login  → teacher/portal.html
 *   admin   → POST /api/admin/login    → admin/dashboard.html
 */
(function () {
  "use strict";
  const ROLES = {
    student: { label: "Student ID", placeholder: "e.g. S202607A05", endpoint: "/student/login", field: "student_code", next: "student/portal.html", me: "/student/me",
               hint: "Demo: any student ID such as <b>S202607A05</b> (Class 7, Section A, Roll 5) with password <b>student123</b>." },
    teacher: { label: "Username", placeholder: "e.g. teacher1", endpoint: "/teacher/login", field: "username", next: "teacher/portal.html", me: "/teacher/me",
               hint: "Demo: <b>teacher1</b> … <b>teacher10</b> with password <b>teacher123</b>." },
    admin: { label: "Admin username", placeholder: "admin", endpoint: "/admin/login", field: "username", next: "admin/dashboard.html", me: "/admin/me",
             hint: "Use the ADMIN_USERNAME / ADMIN_PASSWORD from your .env file." },
  };
  const $ = (id) => document.getElementById(id);
  let role = "student";

  function select(r) {
    role = ROLES[r] ? r : "student";
    document.querySelectorAll(".role-tab").forEach((t) => t.setAttribute("aria-selected", String(t.dataset.role === role)));
    $("user-label").textContent = ROLES[role].label;
    $("user").placeholder = ROLES[role].placeholder;
    $("login-btn").textContent = "Sign in as " + role;
    $("demo-hint").innerHTML = ROLES[role].hint;
    $("login-msg").innerHTML = "";
    history.replaceState(null, "", "?role=" + role);
  }

  document.querySelectorAll(".role-tab").forEach((t) => t.addEventListener("click", () => { select(t.dataset.role); $("user").focus(); }));
  select(new URLSearchParams(location.search).get("role") || "student");

  // already signed in for this role? go straight in
  API.get(ROLES[role].me).then(() => { location.href = ROLES[role].next; }).catch(() => {});

  $("login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const user = $("user").value.trim();
    const password = $("password").value;
    if (!user || !password) {
      $("login-msg").innerHTML = '<div class="alert alert-error">Enter your ' + ROLES[role].label.toLowerCase() + " and password.</div>";
      return;
    }
    const btn = $("login-btn");
    btn.disabled = true; btn.textContent = "Checking…";
    try {
      const body = { password };
      body[ROLES[role].field] = user;
      await API.post(ROLES[role].endpoint, body);
      location.href = ROLES[role].next;
    } catch (err) {
      $("login-msg").innerHTML = '<div class="alert alert-error" role="alert"></div>';
      $("login-msg").firstChild.textContent = err.message;
      $("password").value = "";
      $("password").focus();
    } finally {
      btn.disabled = false; btn.textContent = "Sign in as " + role;
    }
  });
})();
