/**
 * main.js — shared layout (header, navigation, footer), helpers and the
 * cached school-information request used by every public page.
 */
(function () {
  "use strict";

  const NAV = [
    ["index.html", "Home"],
    ["about.html", "About Us"],
    ["teachers.html", "Teachers"],
    ["administration.html", "Administration"],
    ["sports.html", "Sports"],
    ["activities.html", "Co-curricular"],
    ["admission.html", "Admission"],
    ["notices.html", "Notice Board"],
  ];

  const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

  // ---------------- helpers ----------------
  const SJ = {
    esc(value) {
      return String(value ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
    },
    /** Only allow site paths or http(s) URLs into src/href attributes. */
    safeUrl(u) {
      if (!u) return "";
      if (/^\/(?!\/)/.test(u) || /^https?:\/\//i.test(u)) return SJ.esc(u);
      return "";
    },
    toDate(v) {
      if (!v) return null;
      if (/^\d{4}-\d{2}-\d{2}$/.test(v)) { const [y, m, d] = v.split("-").map(Number); return new Date(y, m - 1, d); }
      const d = new Date(v);
      return isNaN(d) ? null : d;
    },
    formatDate(v) {
      const d = SJ.toDate(v);
      return d ? d.getDate() + " " + MONTHS[d.getMonth()] + " " + d.getFullYear() : "";
    },
    dateParts(v) {
      const d = SJ.toDate(v);
      return d ? { day: d.getDate(), mon: MONTHS[d.getMonth()], year: d.getFullYear() } : { day: "–", mon: "", year: "" };
    },
    label(slug) {
      return String(slug || "").replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
    },
    initials(name) {
      const clean = String(name || "").replace(/\(.*?\)/g, "").replace(/\b(Mr|Mrs|Ms|Md|Dr|Most|Rev)\.?\s/gi, "").trim();
      return clean.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]).join("").toUpperCase() || "?";
    },
    lines(text) {
      return String(text || "").split("\n").map((l) => l.trim()).filter(Boolean);
    },
    pairs(text) {
      return SJ.lines(text).map((l) => { const i = l.indexOf("::"); return i < 0 ? [l, ""] : [l.slice(0, i).trim(), l.slice(i + 2).trim()]; });
    },
    paragraphs(text) {
      return SJ.lines(text).map((p) => "<p>" + SJ.esc(p) + "</p>").join("");
    },
    avatar(name, photo, cls) {
      const src = SJ.safeUrl(photo);
      return '<div class="avatar ' + (cls || "") + '">' +
        (src ? '<img src="' + src + '" alt="' + SJ.esc(name) + '" loading="lazy">' : '<span aria-hidden="true">' + SJ.esc(SJ.initials(name)) + "</span>") +
        "</div>";
    },
    media(url, alt, placeholderText) {
      const src = SJ.safeUrl(url);
      return src
        ? '<div class="card-media"><img src="' + src + '" alt="' + SJ.esc(alt) + '" loading="lazy"></div>'
        : '<div class="card-media placeholder" aria-hidden="true">' + SJ.esc(placeholderText || "Photo coming soon") + "</div>";
    },
    demoBadge(item) {
      return item && item.is_demo ? ' <span class="badge badge-demo" title="Sample data, not a real record">Demo</span>' : "";
    },
    debounce(fn, ms) {
      let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms || 300); };
    },
    fmtNumber(n) { return Number(n || 0).toLocaleString("en-US"); },
    params() { return new URLSearchParams(location.search); },
    errorBox(el, err) {
      el.innerHTML = '<div class="alert alert-error" role="alert">' + SJ.esc(err.message || err) + "</div>";
    },
    empty(text) { return '<div class="empty-state">' + SJ.esc(text) + "</div>"; },

    // ---------------- modal ----------------
    openModal(html, extraClass) {
      let modal = document.getElementById("sj-modal");
      if (!modal) {
        modal = document.createElement("div");
        modal.id = "sj-modal";
        modal.className = "modal";
        modal.setAttribute("role", "dialog");
        modal.setAttribute("aria-modal", "true");
        modal.innerHTML = '<div class="modal-dialog"><button class="modal-close" aria-label="Close">&times;</button><div class="modal-content"></div></div>';
        document.body.appendChild(modal);
        modal.addEventListener("click", (e) => { if (e.target === modal || e.target.closest(".modal-close")) SJ.closeModal(); });
        document.addEventListener("keydown", (e) => { if (e.key === "Escape") SJ.closeModal(); });
      }
      modal.className = "modal open " + (extraClass || "");
      modal.querySelector(".modal-content").innerHTML = html;
      SJ._lastFocus = document.activeElement;
      modal.querySelector(".modal-close").focus();
      document.body.style.overflow = "hidden";
    },
    closeModal() {
      const modal = document.getElementById("sj-modal");
      if (!modal || !modal.classList.contains("open")) return;
      modal.classList.remove("open");
      document.body.style.overflow = "";
      if (SJ._lastFocus) SJ._lastFocus.focus();
    },
    lightbox(src, caption) {
      SJ.openModal('<img src="' + SJ.safeUrl(src) + '" alt="' + SJ.esc(caption) + '">', "lightbox");
    },

    // ---------------- school info (cached) ----------------
    school() {
      if (!SJ._school) SJ._school = API.get("/school").catch((e) => { SJ._school = null; throw e; });
      return SJ._school;
    },
  };
  window.SJ = SJ;

  // ---------------- layout ----------------
  function currentPage() {
    const p = location.pathname.split("/").pop();
    return p === "" ? "index.html" : p;
  }

  function renderHeader() {
    const host = document.getElementById("site-header");
    if (!host) return;
    const page = currentPage();
    const active = page === "notice.html" ? "notices.html" : page;
    host.outerHTML =
      '<a class="skip-link" href="#main">Skip to content</a>' +
      '<div class="topbar"><div class="container">' +
      '<div class="topbar-items"><span data-school="address">Ahsan Ahmad Road, Khulna</span><span data-school-phone></span></div>' +
      '<div class="topbar-items"><span>Est. 1940</span><a class="login-link" href="login.html">Login</a></div>' +
      "</div></div>" +
      '<header class="site-header"><div class="container">' +
      '<a class="brand" href="index.html"><img src="assets/logo/logo.svg" alt="" data-school-logo>' +
      '<span class="brand-name"><span data-school="name">St. Joseph\'s High School</span><span class="brand-sub">Khulna · Since 1940</span></span></a>' +
      '<button class="nav-toggle" aria-label="Open menu" aria-expanded="false" aria-controls="main-nav"><span></span><span></span><span></span></button>' +
      '<nav class="main-nav" id="main-nav" aria-label="Main"><ul>' +
      NAV.map(([href, text]) => '<li><a href="' + href + '"' + (href === active ? ' aria-current="page"' : "") + ">" + text + "</a></li>").join("") +
      "</ul></nav></div></header>" +
      '<div class="demo-ribbon" data-school="disclaimer">Student academic project — not the official school website. Records marked "Demo" are sample data.</div>';

    const toggle = document.querySelector(".nav-toggle");
    const nav = document.getElementById("main-nav");
    toggle.addEventListener("click", () => {
      const open = nav.classList.toggle("open");
      toggle.setAttribute("aria-expanded", String(open));
      toggle.setAttribute("aria-label", open ? "Close menu" : "Open menu");
    });
  }

  function renderFooter() {
    const host = document.getElementById("site-footer");
    if (!host) return;
    host.outerHTML =
      '<footer class="site-footer"><div class="container"><div class="footer-grid">' +
      '<div><div class="footer-brand"><img src="assets/logo/logo.svg" alt="" data-school-logo><strong data-school="name">St. Joseph\'s High School, Khulna</strong></div>' +
      '<p data-school-intro-short>A Bengali-medium high school in the heart of Khulna, serving students since 1940.</p>' +
      '<div class="social" data-social></div></div>' +
      '<div><h4>Explore</h4><ul>' + NAV.slice(1, 5).map(([h, t]) => '<li><a href="' + h + '">' + t + "</a></li>").join("") + "</ul></div>" +
      '<div><h4>Students & Parents</h4><ul>' + NAV.slice(5).map(([h, t]) => '<li><a href="' + h + '">' + t + "</a></li>").join("") + "</ul></div>" +
      '<div><h4>Contact</h4><ul><li data-school="address">Ahsan Ahmad Road, Khulna</li><li data-footer-phone></li><li data-footer-email></li>' +
      '<li>Visitors: <b data-visitors-total>…</b></li></ul></div>' +
      "</div>" +
      '<div class="footer-bottom"><p>&copy; ' + new Date().getFullYear() + ' St. Joseph\'s High School, Khulna — student project website.</p>' +
      '<p>Built with HTML, CSS, JavaScript, Go &amp; PostgreSQL</p></div>' +
      '<div class="made-by">Made by <b>Mehrab</b></div></div></footer>';
  }

  function applySchool(s) {
    document.querySelectorAll('[data-school]').forEach((el) => {
      const v = s[el.dataset.school];
      if (v) el.textContent = v;
    });
    if (s.logo_url) document.querySelectorAll("[data-school-logo]").forEach((img) => { const u = SJ.safeUrl(s.logo_url); if (u) img.src = s.logo_url; });
    const tbPhone = document.querySelector("[data-school-phone]");
    if (tbPhone && s.phone) tbPhone.textContent = "☎ " + s.phone;
    const fp = document.querySelector("[data-footer-phone]");
    if (fp) fp.textContent = s.phone ? "Phone: " + s.phone : "Phone: to be confirmed";
    const fe = document.querySelector("[data-footer-email]");
    if (fe) fe.innerHTML = s.email ? 'Email: <a href="mailto:' + SJ.esc(s.email) + '">' + SJ.esc(s.email) + "</a>" : "Email: to be confirmed";
    const social = document.querySelector("[data-social]");
    if (social) {
      const links = [["facebook_url", "f", "Facebook"], ["youtube_url", "▶", "YouTube"], ["website_url", "www", "Website"]]
        .filter(([k]) => SJ.safeUrl(s[k]))
        .map(([k, icon, name]) => '<a href="' + SJ.safeUrl(s[k]) + '" target="_blank" rel="noopener" aria-label="' + name + '">' + icon + "</a>");
      social.innerHTML = links.join("");
    }
  }

  // fade sections in as they scroll into view
  function setupReveal() {
    const els = document.querySelectorAll("main .section > .container, main .stats-band > .container, .quick-links");
    if (!("IntersectionObserver" in window)) return;
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); } });
    }, { rootMargin: "0px 0px -60px 0px" });
    els.forEach((el) => { el.classList.add("reveal"); io.observe(el); });
  }

  document.addEventListener("DOMContentLoaded", () => {
    renderHeader();
    renderFooter();
    setupReveal();
    SJ.school().then(applySchool).catch(() => {});
  });
})();
