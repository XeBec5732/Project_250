/**
 * administration.js — leadership, staff and managing committee, plus an
 * organisational chart built from each person's reports_to_id link.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);

  const GROUPS = [
    ["head", "Headteacher"],
    ["assistant_head", "Assistant Headteacher"],
    ["officer", "Administrative Officers"],
    ["office_staff", "Office Staff"],
    ["committee", "Managing Committee"],
  ];

  function person(p) {
    return '<div class="person-card">' + SJ.avatar(p.full_name, p.photo_url) + "<div>" +
      "<h3>" + SJ.esc(p.full_name) + SJ.demoBadge(p) + "</h3>" +
      '<div class="designation">' + SJ.esc(p.designation) + "</div>" +
      (p.description ? "<p>" + SJ.esc(p.description) + "</p>" : "") + "</div></div>";
  }

  function orgChart(people) {
    const staff = people.filter((p) => p.category !== "committee");
    const byId = new Map(staff.map((p) => [p.id, p]));
    const roots = staff.filter((p) => !p.reports_to_id || !byId.has(p.reports_to_id));
    if (!staff.length) return SJ.empty("The organisational structure will be published when verified.");
    // breadth-first levels
    const levels = [];
    let current = roots;
    const seen = new Set();
    while (current.length && levels.length < 6) {
      current.forEach((p) => seen.add(p.id));
      levels.push(current);
      current = staff.filter((p) => !seen.has(p.id) && current.some((c) => c.id === p.reports_to_id));
    }
    return levels.map((lvl, i) => '<div class="org-level">' + lvl.map((p) =>
      '<div class="org-node' + (i === 0 ? " head" : "") + '"><strong>' + SJ.esc(p.designation) + "</strong><span>" + SJ.esc(p.full_name) + "</span></div>").join("") + "</div>").join("");
  }

  document.addEventListener("DOMContentLoaded", async () => {
    try {
      const { items } = await API.get("/administration", { limit: 200 });
      $("org-chart").innerHTML = orgChart(items);
      $("admin-groups").innerHTML = GROUPS.map(([cat, title]) => {
        const group = items.filter((p) => p.category === cat);
        if (!group.length) return "";
        return '<div class="info-block"><span class="kicker">' + SJ.esc(title) + '</span><div class="grid grid-2">' + group.map(person).join("") + "</div></div>";
      }).join("") || SJ.empty("Administration details will be added by the school.");
    } catch (e) {
      SJ.errorBox($("org-chart"), e);
    }
  });
})();
