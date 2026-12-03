/**
 * teachers.js — teacher directory. Search and filters are sent to the Go API
 * (?q=, ?subject=, ?designation=) so filtering happens in PostgreSQL.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const state = { q: "", subject: "", designation: "" };

  function card(t) {
    return '<button type="button" class="card teacher-card" data-id="' + t.id + '" aria-label="View profile of ' + SJ.esc(t.full_name) + '">' +
      SJ.avatar(t.full_name, t.photo_url) +
      "<h3>" + SJ.esc(t.full_name) + "</h3>" +
      '<div class="designation">' + SJ.esc(t.designation) + "</div>" +
      '<div class="subject">' + SJ.esc(t.subject || "—") + "</div>" + SJ.demoBadge(t) + "</button>";
  }

  async function load() {
    const grid = $("teacher-grid");
    try {
      const res = await API.get("/teachers", { q: state.q, subject: state.subject, designation: state.designation, limit: 200 });
      $("teacher-count").textContent = res.total + (res.total === 1 ? " teacher" : " teachers");
      grid.innerHTML = res.items.length ? res.items.map(card).join("") : SJ.empty("No teachers match your search.");
    } catch (e) {
      SJ.errorBox(grid, e);
    }
  }

  async function fillFilters() {
    const res = await API.get("/teachers", { limit: 200 });
    const uniq = (k) => [...new Set(res.items.map((t) => t[k]).filter(Boolean))].sort();
    uniq("subject").forEach((s) => $("filter-subject").insertAdjacentHTML("beforeend", '<option>' + SJ.esc(s) + "</option>"));
    uniq("designation").forEach((s) => $("filter-designation").insertAdjacentHTML("beforeend", '<option>' + SJ.esc(s) + "</option>"));
  }

  async function showProfile(id) {
    try {
      const t = await API.get("/teachers/" + encodeURIComponent(id));
      SJ.openModal('<div class="modal-body"><div class="principal-head">' + SJ.avatar(t.full_name, t.photo_url) +
        "<div><h2 style=\"margin:0\">" + SJ.esc(t.full_name) + SJ.demoBadge(t) + "</h2>" +
        '<span class="designation" style="color:var(--red-700);font-weight:600">' + SJ.esc(t.designation) + "</span></div></div>" +
        '<table class="dates-table"><tbody>' +
        [["Subject", t.subject], ["Qualification", t.qualification || "Not yet verified"], ["Joined", t.joined_year || "—"]]
          .map(([k, v]) => "<tr><td>" + k + "</td><td>" + SJ.esc(v) + "</td></tr>").join("") +
        "</tbody></table>" + (t.bio ? '<div style="margin-top:1rem">' + SJ.paragraphs(t.bio) + "</div>" : "") +
        (t.is_demo ? '<p class="alert alert-info" style="margin-top:1rem">This is a demo profile used until verified information is added by the school.</p>' : "") +
        "</div>");
      history.replaceState(null, "", "?id=" + t.id);
    } catch (e) {
      SJ.openModal('<div class="modal-body"><div class="alert alert-error">' + SJ.esc(e.message) + "</div></div>");
    }
  }

  document.addEventListener("DOMContentLoaded", () => {
    load();
    fillFilters().catch(() => {});
    $("teacher-search").addEventListener("input", SJ.debounce((e) => { state.q = e.target.value.trim(); load(); }, 250));
    $("filter-subject").addEventListener("change", (e) => { state.subject = e.target.value; load(); });
    $("filter-designation").addEventListener("change", (e) => { state.designation = e.target.value; load(); });
    $("teacher-grid").addEventListener("click", (e) => {
      const c = e.target.closest("[data-id]");
      if (c) showProfile(c.dataset.id);
    });
    const id = SJ.params().get("id");
    if (id) showProfile(id);
  });
})();
