/**
 * notices.js — notice board list (notices.html) and detail view (notice.html?id=).
 * Only published notices whose publish time has passed are returned by the API,
 * so scheduled notices appear automatically on their date.
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const CATEGORIES = ["academic", "examination", "admission", "events", "holidays", "general"];
  const PAGE_SIZE = 10;
  const state = { q: "", category: "", page: 1 };

  async function loadList() {
    const list = $("notice-list");
    try {
      const res = await API.get("/notices", { q: state.q, category: state.category, page: state.page, limit: PAGE_SIZE });
      $("notice-count").textContent = res.total + (res.total === 1 ? " notice" : " notices");
      list.innerHTML = res.items.length ? res.items.map(SJ.ui.noticeItem).join("") : "<li>" + SJ.empty("No notices match your search.") + "</li>";
      const pages = Math.ceil(res.total / PAGE_SIZE);
      $("notice-pager").innerHTML = pages > 1
        ? '<button class="chip" data-page="' + (state.page - 1) + '"' + (state.page === 1 ? " disabled" : "") + ">← Prev</button>" +
          '<span class="chip" aria-current="page">Page ' + state.page + " of " + pages + "</span>" +
          '<button class="chip" data-page="' + (state.page + 1) + '"' + (state.page === pages ? " disabled" : "") + ">Next →</button>"
        : "";
    } catch (e) {
      SJ.errorBox(list, e);
    }
  }

  function renderFilters() {
    $("notice-filters").innerHTML = [["", "All"], ...CATEGORIES.map((c) => [c, SJ.label(c)])]
      .map(([v, t]) => '<button class="chip" data-category="' + v + '" aria-pressed="' + (v === state.category) + '">' + t + "</button>").join("");
  }

  async function loadDetail() {
    const box = $("notice-detail");
    const id = SJ.params().get("id");
    if (!id) { box.innerHTML = SJ.empty("No notice selected."); return; }
    try {
      const n = await API.get("/notices/" + encodeURIComponent(id));
      document.title = n.title + " — Notice Board";
      $("page-title").textContent = n.title;
      $("page-lead").textContent = "Published " + SJ.formatDate(n.publish_at);
      const att = SJ.safeUrl(n.attachment_url);
      box.innerHTML = '<div class="meta"><span class="badge">' + SJ.esc(SJ.label(n.category)) + "</span>" +
        (n.is_important ? '<span class="badge badge-important">Important</span>' : "") +
        (n.is_pinned ? '<span class="badge badge-pinned">Pinned</span>' : "") +
        "<span>" + SJ.formatDate(n.publish_at) + "</span></div>" +
        '<div class="notice-body">' + SJ.esc(n.description) + "</div>" +
        (att ? '<div class="attachment"><span class="pdf">PDF</span><div style="flex:1"><b>' + SJ.esc(n.attachment_name || "Attachment") + "</b></div>" +
          '<a class="btn btn-outline" href="' + att + '" target="_blank" rel="noopener">Open</a></div>' : "");
    } catch (e) {
      $("page-title").textContent = "Notice not found";
      SJ.errorBox(box, e.status === 404 ? new Error("This notice does not exist or is not yet published.") : e);
    }
  }

  document.addEventListener("DOMContentLoaded", () => {
    if ($("notice-detail")) { loadDetail(); return; }
    renderFilters();
    loadList();
    $("notice-search").addEventListener("input", SJ.debounce((e) => { state.q = e.target.value.trim(); state.page = 1; loadList(); }, 250));
    $("notice-filters").addEventListener("click", (e) => {
      const b = e.target.closest("[data-category]");
      if (!b) return;
      state.category = b.dataset.category; state.page = 1;
      renderFilters(); loadList();
    });
    $("notice-pager").addEventListener("click", (e) => {
      const b = e.target.closest("button[data-page]");
      if (!b || b.disabled) return;
      state.page = Number(b.dataset.page); loadList();
      window.scrollTo({ top: 0, behavior: "smooth" });
    });
  });
})();
