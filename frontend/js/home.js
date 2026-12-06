// Home page: notices, teachers, stats, result checker, gallery, forms and the visitor counter.

const $ = (sel) => document.querySelector(sel);

// ---------- "Back to top" button and the mobile menu ----------
const toTop = document.createElement("a");
toTop.href = "#top";
toTop.className = "to-top";
toTop.setAttribute("aria-label", "Back to top");
toTop.innerHTML = "&#9650;";
document.body.appendChild(toTop);
const onScroll = () => toTop.classList.toggle("show", window.scrollY > 600);
window.addEventListener("scroll", onScroll, { passive: true });
onScroll();

$("#navToggle").addEventListener("click", () => {
  const open = $("#navLinks").classList.toggle("open");
  $("#navToggle").setAttribute("aria-expanded", open);
});
document.querySelectorAll("#navLinks a").forEach((a) =>
  a.addEventListener("click", () => $("#navLinks").classList.remove("open")));

// highlight the menu link of the section on screen
const sections = [...document.querySelectorAll("main section[id]")];
const navObserver = new IntersectionObserver((entries) => {
  entries.forEach((entry) => {
    if (!entry.isIntersecting) return;
    document.querySelectorAll("#navLinks a").forEach((a) =>
      a.classList.toggle("active", a.getAttribute("href") === "#" + entry.target.id));
  });
}, { rootMargin: "-45% 0px -50% 0px" });
sections.forEach((s) => navObserver.observe(s));

$("#year").textContent = new Date().getFullYear();
$("#yearsOld").textContent = new Date().getFullYear() - 1940;

// ---------- Grading table ----------
$("#gradeRows").innerHTML = GRADES.map(([marks, g, p]) =>
  `<tr><td>${marks}</td><td>${gradeBadge(g)}</td><td>${p}</td></tr>`).join("");

// ---------- Stats with a counting animation ----------
function countUp(el, target, suffix = "") {
  const decimals = Number.isInteger(target) ? 0 : 1;
  const start = performance.now();
  const step = (now) => {
    const t = Math.min(1, (now - start) / 1400);
    const eased = 1 - Math.pow(1 - t, 3);
    el.textContent = (target * eased).toFixed(decimals) + suffix;
    if (t < 1) requestAnimationFrame(step);
  };
  requestAnimationFrame(step);
}
api("/overview").then((data) => {
  document.querySelectorAll("[data-count]").forEach((el) =>
    countUp(el, data[el.dataset.count], el.dataset.suffix || ""));
}).catch(() => {});

// ---------- Teachers ----------
api("/teachers").then((teachers) => {
  $("#teacherGrid").innerHTML = teachers.map((t) => `
    <article class="teacher">
      ${avatar(t.name)}
      <h3>${esc(t.name)}</h3>
      <div class="role">${esc(t.designation)}</div>
      <span class="subject">${esc(t.subject)}</span>
      <p class="qual">${esc(t.qualification)}</p>
    </article>`).join("");
}).catch((e) => { $("#teacherGrid").innerHTML = `<p class="loading">${esc(e.message)}</p>`; });

// ---------- Notices ----------
let notices = [];
function dateTile(iso) {
  const d = new Date(iso + "T00:00:00");
  return `<b>${d.getDate()}</b><span>${d.toLocaleDateString("en-GB", { month: "short" })}</span>`;
}
function renderNotices(category) {
  const list = notices.filter((n) => category === "All" || n.category === category);
  $("#noticeList").innerHTML = list.length ? list.map((n) => `
    <article class="notice ${n.important ? "important" : ""}">
      <div class="date-tile">${dateTile(n.posted_on)}</div>
      <div>
        <div class="tags">
          <span class="tag tag-${esc(n.category)}">${esc(n.category)}</span>
          ${n.important ? `<span class="tag tag-important">Important</span>` : ""}
        </div>
        <h3>${esc(n.title)}</h3>
        <p>${esc(n.body)}</p>
      </div>
    </article>`).join("") : `<p class="loading">No ${esc(category.toLowerCase())} notices right now.</p>`;
}
api("/notices").then((data) => {
  notices = data;
  renderNotices("All");
  $("#heroNotices").innerHTML = data.slice(0, 3).map((n) => `
    <li><a href="#notice">
      <div class="date">${dateTile(n.posted_on)}</div>
      <div><strong>${esc(n.title)}</strong><small>${esc(n.category)} · ${formatDate(n.posted_on)}</small></div>
    </a></li>`).join("");
  if (data.length) {
    $("#tickerText").innerHTML = data.slice(0, 6).map((n) =>
      `<a href="#notice">${esc(n.title)}</a>`).join(`<span class="sep">&#9679;</span>`);
  }
}).catch((e) => {
  $("#noticeList").innerHTML = `<p class="loading">${esc(e.message)}. Is the Go server running?</p>`;
  $("#heroNotices").innerHTML = `<li><small>Start the Go server to see notices.</small></li>`;
});
$("#noticeFilters").addEventListener("click", (e) => {
  const btn = e.target.closest(".filter");
  if (!btn) return;
  $("#noticeFilters").querySelectorAll(".filter").forEach((b) => b.classList.toggle("active", b === btn));
  renderNotices(btn.dataset.cat);
});

// ---------- Result checker ----------
const modal = $("#resultModal");
async function showResult(roll) {
  $("#rollError").textContent = "";
  if (!/^\d{6}$/.test(roll)) {
    $("#rollError").textContent = "A roll number has 6 digits: class, section and roll (e.g. 090103).";
    return;
  }
  try {
    const data = await api("/results/" + roll);
    const render = (active) => {
      $("#resultBox").innerHTML = `
        <div class="modal-head">
          ${avatar(data.name)}
          <div>
            <h3 id="resultTitle">${esc(data.name)}</h3>
            <p>Roll ${esc(data.roll)} · Class ${data.class} · Section ${pad2(data.section)}</p>
          </div>
          <button class="modal-close" data-close aria-label="Close">${ICON_CLOSE}</button>
        </div>
        <div class="modal-body">
          ${marksheetHTML(data.results, active)}
          <div class="no-print" style="margin-top:20px;display:flex;gap:10px;justify-content:flex-end">
            <button class="btn btn-ghost btn-sm" onclick="window.print()">Print marksheet</button>
          </div>
        </div>`;
      $("#resultBox").querySelectorAll("[data-exam-tab]").forEach((t) =>
        t.addEventListener("click", () => render(+t.dataset.examTab)));
    };
    render(0);
    openModal(modal);
  } catch (e) {
    $("#rollError").textContent = e.message;
  }
}
$("#rollForm").addEventListener("submit", (e) => {
  e.preventDefault();
  showResult($("#rollInput").value.trim());
});
document.querySelectorAll(".try-rolls button").forEach((b) =>
  b.addEventListener("click", () => { $("#rollInput").value = b.textContent; showResult(b.textContent); }));

// ---------- Gallery: filter buttons and a simple photo viewer ----------
const photos = [...document.querySelectorAll("#galleryGrid figure")];
$("#galleryFilters").addEventListener("click", (e) => {
  const btn = e.target.closest(".filter");
  if (!btn) return;
  $("#galleryFilters").querySelectorAll(".filter").forEach((b) => b.classList.toggle("active", b === btn));
  photos.forEach((f) => { f.hidden = btn.dataset.cat !== "all" && f.dataset.cat !== btn.dataset.cat; });
});

const photoModal = $("#photoModal");
let photoIndex = 0;
function showPhoto(i) {
  const visible = photos.filter((f) => !f.hidden);
  photoIndex = (i + visible.length) % visible.length;
  const fig = visible[photoIndex];
  const img = fig.querySelector("img");
  $("#photoImg").src = fig.querySelector("a").href;
  $("#photoImg").alt = img.alt;
  $("#photoCaption").innerHTML = fig.querySelector("figcaption").innerHTML;
}
photos.forEach((fig) => fig.querySelector("a").addEventListener("click", (e) => {
  e.preventDefault();
  showPhoto(photos.filter((f) => !f.hidden).indexOf(fig));
  openModal(photoModal);
}));
$("#photoPrev").addEventListener("click", () => showPhoto(photoIndex - 1));
$("#photoNext").addEventListener("click", () => showPhoto(photoIndex + 1));
document.addEventListener("keydown", (e) => {
  if (!photoModal.classList.contains("open")) return;
  if (e.key === "ArrowLeft") showPhoto(photoIndex - 1);
  if (e.key === "ArrowRight") showPhoto(photoIndex + 1);
});

// ---------- Forms ----------
function hookForm(form, path, toBody) {
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const status = form.querySelector(".form-status");
    const button = form.querySelector("button[type=submit]");
    button.disabled = true;
    try {
      const data = await api(path, { method: "POST", body: toBody(new FormData(form)) });
      setStatus(status, data.message, true);
      form.reset();
    } catch (err) {
      setStatus(status, err.message, false);
    } finally {
      button.disabled = false;
    }
  });
}
hookForm($("#admissionForm"), "/admissions", (f) => ({ ...Object.fromEntries(f), class: Number(f.get("class")) }));
hookForm($("#contactForm"), "/messages", (f) => Object.fromEntries(f));

// ---------- Visitor counter ----------
api("/visitors", { method: "POST" }).then(({ visitors }) => {
  $("#visitorCount").innerHTML = String(visitors).padStart(6, "0").split("")
    .map((d, i) => `<span style="animation-delay:${i * 0.08}s">${d}</span>`).join("");
  $("#visitorCount").setAttribute("aria-label", visitors + " visitors");
}).catch(() => {});
