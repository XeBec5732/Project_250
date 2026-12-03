/** components.js — HTML renderers for cards shared by several pages. */
(function () {
  "use strict";

  function noticeItem(n) {
    const d = SJ.dateParts(n.publish_at);
    return '<li class="notice-item' + (n.is_important ? " important" : "") + '">' +
      '<div class="date-block"><b>' + d.day + "</b><span>" + d.mon + " " + d.year + "</span></div>" +
      '<div><h3><a href="notice.html?id=' + n.id + '">' + SJ.esc(n.title) + "</a></h3>" +
      '<div class="notice-tags"><span class="badge">' + SJ.esc(SJ.label(n.category)) + "</span>" +
      (n.is_pinned ? '<span class="badge badge-pinned">Pinned</span>' : "") +
      (n.is_important ? '<span class="badge badge-important">Important</span>' : "") + "</div></div>" +
      (n.attachment_url ? '<span class="badge" title="Has attachment">PDF</span>' : "<span></span>") + "</li>";
  }

  function eventCard(e, kind) {
    const href = kind === "sports" ? "sports.html?id=" + e.id : "activities.html?id=" + e.id;
    const tag = kind === "sports" ? e.sport : e.category;
    return '<article class="card"><a class="card-link" href="' + href + '">' + SJ.media(e.cover_image_url, e.title, SJ.label(tag)) +
      '<div class="card-body"><div class="card-meta"><span class="badge">' + SJ.esc(SJ.label(tag)) + "</span>" +
      (e.event_date ? "<span>" + SJ.formatDate(e.event_date) + "</span>" : "") + SJ.demoBadge(e) + "</div>" +
      "<h3>" + SJ.esc(e.title) + "</h3>" +
      (e.result ? "<p><b>Result:</b> " + SJ.esc(e.result) + "</p>" : "") + "</div></a></article>";
  }

  function teacherCard(t) {
    return '<a class="card teacher-card card-link" href="teachers.html?id=' + t.id + '">' + SJ.avatar(t.full_name, t.photo_url) +
      "<h3>" + SJ.esc(t.full_name) + "</h3>" +
      '<div class="designation">' + SJ.esc(t.designation) + "</div>" +
      '<div class="subject">' + SJ.esc(t.subject) + "</div>" + SJ.demoBadge(t) + "</a>";
  }

  function achievementCard(a) {
    return '<div class="achievement"><div class="medal" aria-hidden="true">' + SJ.esc(String(a.year || "★").slice(-2)) + "</div><div>" +
      "<h3>" + SJ.esc(a.title) + SJ.demoBadge(a) + "</h3>" +
      "<p>" + SJ.esc([a.student_name, a.class_name, a.year].filter(Boolean).join(" · ")) + "</p>" +
      (a.description ? "<p>" + SJ.esc(a.description) + "</p>" : "") + "</div></div>";
  }

  function facilityCard(f) {
    const img = SJ.safeUrl(f.image_url);
    return '<div class="facility"><div class="thumb">' + (img ? '<img src="' + img + '" alt="" loading="lazy">' : "") + "</div><div>" +
      "<h3>" + SJ.esc(f.title) + "</h3><p>" + SJ.esc(f.description) + "</p></div></div>";
  }

  SJ.ui = { noticeItem, eventCard, teacherCard, achievementCard, facilityCard };
})();
