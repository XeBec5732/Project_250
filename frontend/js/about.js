/** about.js — About page: school story, timeline, facilities, achievements, gallery. */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  let gallery = [];
  let galleryFilter = "";

  function renderGallery() {
    const cats = [...new Set(gallery.map((g) => g.category))];
    $("gallery-filters").innerHTML = [["", "All"], ...cats.map((c) => [c, SJ.label(c)])]
      .map(([v, t]) => '<button class="chip" data-cat="' + v + '" aria-pressed="' + (v === galleryFilter) + '">' + t + "</button>").join("");
    const items = gallery.filter((g) => !galleryFilter || g.category === galleryFilter);
    $("gallery-grid").innerHTML = items.length
      ? items.map((g) => '<figure><img src="' + SJ.safeUrl(g.image_url) + '" alt="' + SJ.esc(g.title) + '" loading="lazy" data-full="' + SJ.safeUrl(g.image_url) + '"><figcaption>' + SJ.esc(g.title) + "</figcaption></figure>").join("")
      : SJ.empty("Photos will be added with the school's permission.");
  }

  document.addEventListener("DOMContentLoaded", () => {
    SJ.school().then((s) => {
      $("about-name").textContent = s.name;
      $("about-intro").innerHTML = SJ.paragraphs(s.intro);
      $("about-motto").textContent = s.motto ? "Motto: " + s.motto : "";
      $("about-history").innerHTML = SJ.paragraphs(s.history);
      $("about-timeline").innerHTML = SJ.pairs(s.milestones).map(([y, t]) => "<li><b>" + SJ.esc(y) + "</b><br>" + SJ.esc(t) + "</li>").join("") || "<li>Milestones will be added.</li>";
      $("about-mission").textContent = s.mission || "To be added.";
      $("about-vision").textContent = s.vision || "To be added.";
      $("about-philosophy").textContent = s.philosophy || "To be added.";
      $("about-campus").innerHTML = SJ.paragraphs(s.campus_info);
      $("about-academic").innerHTML = SJ.paragraphs(s.academic_environment);
      $("about-alumni").innerHTML = SJ.lines(s.notable_alumni).map((l) => "<li>" + SJ.esc(l) + "</li>").join("");
    }).catch((e) => SJ.errorBox($("about-intro"), e));

    API.get("/facilities", { limit: 50 })
      .then((r) => { $("facility-grid").innerHTML = r.items.map(SJ.ui.facilityCard).join("") || SJ.empty("Facilities will be added."); })
      .catch((e) => SJ.errorBox($("facility-grid"), e));

    API.get("/achievements", { limit: 6 })
      .then((r) => { $("about-achievements").innerHTML = r.items.map(SJ.ui.achievementCard).join("") || SJ.empty("Achievements will be added."); })
      .catch((e) => SJ.errorBox($("about-achievements"), e));

    API.get("/gallery", { limit: 200 })
      .then((r) => { gallery = r.items; renderGallery(); })
      .catch((e) => SJ.errorBox($("gallery-grid"), e));

    $("gallery-filters").addEventListener("click", (e) => {
      const b = e.target.closest("[data-cat]");
      if (b) { galleryFilter = b.dataset.cat; renderGallery(); }
    });
    $("gallery-grid").addEventListener("click", (e) => {
      const img = e.target.closest("img[data-full]");
      if (img) SJ.lightbox(img.dataset.full, img.alt);
    });
  });
})();
