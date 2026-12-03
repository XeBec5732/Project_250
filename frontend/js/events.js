/**
 * events.js — shared by sports.html and activities.html.
 * The section's data-events attribute selects the API resource
 * (/api/sports or /api/activities) and data-filter-field the enum to filter by.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);

  const OPTIONS = {
    sports: ["cricket", "football", "volleyball", "badminton", "athletics", "chess", "table_tennis", "annual_sports", "other"],
    activities: ["debate", "science_fair", "cultural", "art", "quiz", "tour", "literary", "national_day", "scouts", "other"],
  };
  const PAGE_SIZE = 9;

  let resource, field;
  const state = { filter: "", q: "", page: 1 };

  function card(e) {
    const tag = e[field];
    return '<article class="card"><button type="button" class="card-link" data-id="' + e.id + '" style="display:flex;flex-direction:column;height:100%">' +
      SJ.media(e.cover_image_url, e.title, SJ.label(tag)) +
      '<div class="card-body"><div class="card-meta"><span class="badge">' + SJ.esc(SJ.label(tag)) + "</span>" +
      (e.event_date ? "<span>" + SJ.formatDate(e.event_date) + "</span>" : "") + SJ.demoBadge(e) + "</div>" +
      "<h3>" + SJ.esc(e.title) + "</h3>" +
      "<p>" + SJ.esc((e.description || "").slice(0, 140)) + ((e.description || "").length > 140 ? "…" : "") + "</p>" +
      (e.result ? '<p><b>Result:</b> ' + SJ.esc(e.result) + "</p>" : "") + "</div></button></article>";
  }

  async function load() {
    const grid = $("event-grid");
    try {
      const params = { limit: PAGE_SIZE, page: state.page, q: state.q };
      params[field] = state.filter;
      const res = await API.get("/" + resource, params);
      grid.innerHTML = res.items.length ? res.items.map(card).join("") : SJ.empty("No events found for this filter yet.");
      renderPager(res.total);
    } catch (e) {
      SJ.errorBox(grid, e);
    }
  }

  function renderPager(total) {
    const pages = Math.ceil(total / PAGE_SIZE);
    const el = $("event-pager");
    if (pages <= 1) { el.innerHTML = ""; return; }
    let html = "";
    for (let i = 1; i <= pages; i++) html += '<button class="chip" data-page="' + i + '" aria-pressed="' + (i === state.page) + '">' + i + "</button>";
    el.innerHTML = html;
  }

  function renderFilters() {
    const opts = [["", "All"], ...OPTIONS[resource].map((o) => [o, SJ.label(o)])];
    $("event-filters").innerHTML = opts.map(([v, t]) => '<button class="chip" data-filter="' + v + '" aria-pressed="' + (v === state.filter) + '">' + t + "</button>").join("");
  }

  async function showDetail(id) {
    try {
      const e = await API.get("/" + resource + "/" + encodeURIComponent(id));
      const cover = SJ.safeUrl(e.cover_image_url);
      const photos = (e.gallery || []).filter((g) => g.image_url !== e.cover_image_url);
      SJ.openModal((cover ? '<div class="modal-media"><img src="' + cover + '" alt="' + SJ.esc(e.title) + '"></div>' : "") +
        '<div class="modal-body"><div class="card-meta"><span class="badge">' + SJ.esc(SJ.label(e[field])) + "</span>" +
        (e.event_date ? "<span>" + SJ.formatDate(e.event_date) + "</span>" : "") + (e.venue ? "<span>· " + SJ.esc(e.venue) + "</span>" : "") + SJ.demoBadge(e) + "</div>" +
        '<h2 style="margin-top:.5rem">' + SJ.esc(e.title) + "</h2>" + SJ.paragraphs(e.description) +
        (e.result ? "<p><b>Result:</b> " + SJ.esc(e.result) + "</p>" : "") +
        (photos.length ? '<h3>Photos</h3><div class="modal-gallery">' + photos.map((g) => '<img src="' + SJ.safeUrl(g.image_url) + '" alt="' + SJ.esc(g.title) + '" loading="lazy">').join("") + "</div>" : "") +
        "</div>");
      history.replaceState(null, "", "?id=" + e.id);
    } catch (err) {
      SJ.openModal('<div class="modal-body"><div class="alert alert-error">' + SJ.esc(err.message) + "</div></div>");
    }
  }

  async function loadAchievements() {
    const el = $("achievement-grid");
    if (!el) return;
    try {
      const cats = el.dataset.categories.split(",");
      const results = await Promise.all(cats.map((c) => API.get("/achievements", { category: c, limit: 20 })));
      const items = results.flatMap((r) => r.items).sort((a, b) => (b.year || 0) - (a.year || 0));
      el.innerHTML = items.length ? items.map(SJ.ui.achievementCard).join("") : SJ.empty("Achievements will be added soon.");
    } catch (e) { SJ.errorBox(el, e); }
  }

  async function loadFacilities() {
    const el = $("facility-grid");
    if (!el) return;
    try {
      const re = new RegExp(el.dataset.match, "i");
      const items = (await API.get("/facilities", { limit: 50 })).items.filter((f) => re.test(f.title + " " + f.description));
      el.innerHTML = items.length ? items.map(SJ.ui.facilityCard).join("") : SJ.empty("Facility details will be added soon.");
    } catch (e) { SJ.errorBox(el, e); }
  }

  document.addEventListener("DOMContentLoaded", () => {
    const section = document.querySelector("[data-events]");
    resource = section.dataset.events;
    field = section.dataset.filterField;
    renderFilters();
    load();
    loadAchievements();
    loadFacilities();

    $("event-filters").addEventListener("click", (e) => {
      const b = e.target.closest("[data-filter]");
      if (!b) return;
      state.filter = b.dataset.filter; state.page = 1;
      renderFilters(); load();
    });
    $("event-pager").addEventListener("click", (e) => {
      const b = e.target.closest("[data-page]");
      if (!b) return;
      state.page = Number(b.dataset.page); load();
      section.scrollIntoView({ behavior: "smooth" });
    });
    const search = $("event-search");
    if (search) search.addEventListener("input", SJ.debounce(() => { state.q = search.value.trim(); state.page = 1; load(); }, 250));
    $("event-grid").addEventListener("click", (e) => {
      const b = e.target.closest("[data-id]");
      if (b) showDetail(b.dataset.id);
    });
    const id = SJ.params().get("id");
    if (id) showDetail(id);
  });
})();
