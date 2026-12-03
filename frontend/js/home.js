/** home.js — renders every dynamic homepage section from the API. */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);

  const { noticeItem, eventCard, teacherCard, achievementCard, facilityCard } = SJ.ui;

  async function section(id, loader, render, emptyText) {
    const el = $(id);
    try {
      const items = await loader();
      el.innerHTML = items.length ? items.map(render).join("") : SJ.empty(emptyText);
    } catch (e) {
      SJ.errorBox(el, e);
    }
  }

  document.addEventListener("DOMContentLoaded", () => {
    SJ.school().then((s) => {
      if (s.welcome_title) $("hero-title").textContent = s.welcome_title;
      $("hero-lead").textContent = s.established_year
        ? "Founded in " + s.established_year + " on " + (s.address || "Ahsan Ahmad Road, Khulna") + ", educating students of every background for " + (new Date().getFullYear() - s.established_year) + " years."
        : s.address;
      const hero = SJ.safeUrl(s.hero_image_url);
      if (hero) $("hero-image").src = s.hero_image_url;
      $("welcome-heading").textContent = "Welcome to " + s.name;
      $("intro-text").innerHTML = SJ.paragraphs(s.intro) + SJ.paragraphs(s.academic_environment);
      if (s.established_year) {
        $("stat-founded").textContent = s.established_year;
        $("stat-years").textContent = new Date().getFullYear() - s.established_year;
      }
      if (s.principal_message) {
        $("principal-head").innerHTML = SJ.avatar(s.principal_name, s.principal_photo_url) +
          "<div><strong>" + SJ.esc(s.principal_name || "Headteacher") + "</strong><span>" + SJ.esc(s.principal_title) + "</span></div>";
        $("principal-message").innerHTML = SJ.paragraphs(s.principal_message);
      } else {
        $("principal-message").innerHTML = '<p class="loading">The headteacher\'s message will be published soon.</p>';
      }
      const contact = [["Address", s.address], ["Phone", s.phone || "To be confirmed"], ["Email", s.email || "To be confirmed"]];
      $("contact-list").innerHTML = contact.map(([k, v]) => "<li><b>" + k + ":</b> " + SJ.esc(v) + "</li>").join("") +
        '<li><a href="admission.html">Admission inquiry form →</a></li>';
      const map = SJ.safeUrl(s.map_embed_url);
      $("map-holder").innerHTML = map
        ? '<iframe class="map-frame" src="' + map + '" title="Map" loading="lazy" referrerpolicy="no-referrer-when-downgrade"></iframe>'
        : '<img src="assets/gallery/campus.svg" alt="Illustration of the campus" style="border-radius:10px;border:1px solid var(--line)">';
    }).catch((e) => SJ.errorBox($("intro-text"), e));

    section("home-notices", async () => (await API.get("/notices", { limit: 5 })).items, noticeItem, "No notices published yet.");

    section("home-events", async () => {
      const [a, s] = await Promise.all([API.get("/activities", { limit: 2 }), API.get("/sports", { limit: 1 })]);
      return [...a.items.map((x) => ({ ...x, _k: "activities" })), ...s.items.map((x) => ({ ...x, _k: "sports" }))]
        .sort((x, y) => String(y.event_date).localeCompare(String(x.event_date)));
    }, (e) => eventCard(e, e._k), "No events published yet.");

    section("home-teachers", async () => {
      const r = await API.get("/teachers", { is_featured: true, limit: 4 });
      const all = await API.get("/teachers", { limit: 1 });
      $("stat-teachers").textContent = all.total;
      return r.items;
    }, teacherCard, "Teacher profiles will be added soon.");

    section("home-highlights", async () => {
      const [s, a] = await Promise.all([API.get("/sports", { is_featured: true, limit: 2 }), API.get("/activities", { is_featured: true, limit: 3 })]);
      return [...s.items.map((x) => ({ ...x, _k: "sports" })), ...a.items.map((x) => ({ ...x, _k: "activities" }))].slice(0, 3);
    }, (e) => eventCard(e, e._k), "Highlights will be added soon.");

    section("home-achievements", async () => (await API.get("/achievements", { is_featured: true, limit: 4 })).items, achievementCard, "Achievements will be added soon.");

    // school in numbers + students-by-class chart
    API.get("/stats").then((st) => {
      const years = new Date().getFullYear() - 1940;
      $("badge-years").textContent = years;
      const vals = { students: st.students, teachers: st.teachers, years, alumni: st.alumni };
      const els = document.querySelectorAll("[data-stat]");
      const run = () => els.forEach((el) => SJChart.countUp(el, vals[el.dataset.stat] || 0));
      if ("IntersectionObserver" in window) {
        const io = new IntersectionObserver((en) => { if (en.some((x) => x.isIntersecting)) { run(); io.disconnect(); } });
        io.observe(els[0]);
      } else run();
      $("stats-session").textContent = "· Session " + st.session;
      if (st.classes.length) {
        SJChart.bars($("class-chart"), {
          labels: st.classes.map((c) => "Class " + c.class_level),
          series: [{ name: "Students", values: st.classes.map((c) => c.students),
                     colors: st.classes.map((c, i) => SJChart.PALETTE[i % 2 === 0 ? 0 : 1]) }],
          showValues: true, height: 240, label: "Students by class",
        });
      } else {
        $("class-chart").innerHTML = SJ.empty("Enrollment figures will appear here.");
      }
    }).catch((e) => SJ.errorBox($("class-chart"), e));

    // alumni
    section("home-alumni", async () => (await API.get("/alumni", { is_featured: true, limit: 20 })).items, (a) =>
      '<article class="alumni-card">' + (a.batch_year ? '<span class="batch">SSC ' + SJ.esc(a.batch_year) + "</span>" : "") +
      SJ.avatar(a.full_name, a.photo_url) + "<h3>" + SJ.esc(a.full_name) + SJ.demoBadge(a) + "</h3>" +
      '<div class="prof">' + SJ.esc(a.profession) + "</div>" +
      (a.quote ? "<blockquote>“" + SJ.esc(a.quote) + "”</blockquote>" : "<p class=\"card-meta\">" + SJ.esc(a.description) + "</p>") +
      (SJ.safeUrl(a.source_url) ? '<a class="card-meta" href="' + SJ.safeUrl(a.source_url) + '" target="_blank" rel="noopener">Source</a>' : "") +
      "</article>", "Alumni profiles will be added soon.");
    document.querySelectorAll("[data-scroll]").forEach((b) => b.addEventListener("click", () => {
      $("home-alumni").scrollBy({ left: Number(b.dataset.scroll) * 300, behavior: "smooth" });
    }));

    section("home-facilities", async () => (await API.get("/facilities", { limit: 6 })).items, facilityCard, "Facility information will be added soon.");
  });
})();
