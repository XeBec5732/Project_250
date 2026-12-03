// app.js - code shared by every page

// Call the Go backend. Example: await api("GET", "/api/teachers")
async function api(method, url, data) {
  const options = { method: method, headers: {} };
  if (data) {
    options.headers["Content-Type"] = "application/json";
    options.body = JSON.stringify(data);
  }
  const response = await fetch(url, options);
  const result = await response.json();
  if (!response.ok) {
    throw new Error(result.error || "Something went wrong");
  }
  return result;
}

// Escape text before putting it inside HTML (stops people from injecting HTML/JavaScript)
function safe(text) {
  const div = document.createElement("div");
  div.textContent = text == null ? "" : text;
  return div.innerHTML;
}

// First letters of a name, used when there is no photo. "Shirin Akter" -> "SA"
function initials(name) {
  return name.replace(/(Mr|Mrs|Ms|Md|Dr)\.\s*/g, "").split(" ").slice(0, 2).map(w => w[0]).join("").toUpperCase();
}

function formatDate(dateText) {
  if (!dateText) return "";
  const d = new Date(dateText);
  return d.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}

// Draws a simple bar chart. items = [{label: "Class 3", value: 20}, ...]
function barChart(element, items, maxValue) {
  const max = maxValue || Math.max(...items.map(i => i.value), 1);
  let bars = "";
  let labels = "";
  for (const item of items) {
    const height = (item.value / max) * 100;
    bars += `<div class="bar" style="height:${height}%"><span>${item.value}</span></div>`;
    labels += `<span>${safe(item.label)}</span>`;
  }
  element.innerHTML = `<div class="chart">${bars}</div><div class="chart-labels">${labels}</div>`;
}

// Header and footer are the same on every public page, so we add them here
function addHeaderAndFooter() {
  const page = location.pathname.split("/").pop() || "index.html";
  const links = [
    ["index.html", "Home"], ["about.html", "About"], ["teachers.html", "Teachers"],
    ["administration.html", "Administration"], ["sports.html", "Sports"],
    ["activities.html", "Activities"], ["admission.html", "Admission"], ["notices.html", "Notices"],
  ];
  let nav = "";
  for (const [url, text] of links) {
    nav += `<a href="${url}" class="${url === page ? "active" : ""}">${text}</a>`;
  }

  document.body.insertAdjacentHTML("afterbegin", `
    <div class="topbar"><div class="container">
      <span>Ahsan Ahmad Road, Khulna &nbsp;|&nbsp; Since 1940</span>
      <a href="login.html">Login</a>
    </div></div>
    <header><div class="container">
      <a class="logo" href="index.html"><img src="images/logo.svg" alt="logo">
        <span><b>St. Joseph's High School</b><small>KHULNA</small></span></a>
      <button id="menu-btn">☰</button>
      <nav id="nav">${nav}</nav>
    </div></header>
    <div class="notice-strip">Student project website - not the official website of the school. Teachers, students and marks are test data.</div>
  `);

  document.body.insertAdjacentHTML("beforeend", `
    <footer><div class="container">
      <div class="footer-cols">
        <div><h3>St. Joseph's High School, Khulna</h3>
          <p>A Bengali-medium high school on Ahsan Ahmad Road, Khulna, started in 1940.</p>
          <p>Total visitors: <b id="visitor-count">...</b></p></div>
        <div><h3>School</h3><a href="about.html">About</a><a href="teachers.html">Teachers</a><a href="administration.html">Administration</a></div>
        <div><h3>Students</h3><a href="sports.html">Sports</a><a href="activities.html">Activities</a><a href="notices.html">Notices</a></div>
        <div><h3>Portal</h3><a href="admission.html">Admission</a><a href="login.html">Login</a></div>
      </div>
      <div class="made-by">Made by <b>Mehrab</b></div>
    </div></footer>
  `);

  document.getElementById("menu-btn").onclick = () => document.getElementById("nav").classList.toggle("open");
}

// Visitor counter: the server counts a new visit only once every 30 minutes per browser
async function updateVisitorCounter() {
  try {
    const data = await api("POST", "/api/visit");
    document.querySelectorAll("#visitor-count, #visitor-count-big").forEach(el => {
      el.textContent = data.total.toLocaleString();
    });
  } catch (e) {
    console.log("Visitor counter error", e);
  }
}

// Only public pages have <body class="public">; the panels build their own layout
if (document.body.classList.contains("public")) {
  addHeaderAndFooter();
  updateVisitorCounter();
}
