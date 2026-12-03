/**
 * visitor.js — registers the visit with the Go backend and shows the count.
 * The backend decides whether this is a *new* visit using two HttpOnly cookies
 * (a 1-year visitor id and a 30-minute session id), so refreshing the page or
 * moving between pages does not inflate the counter. The number shown always
 * comes from PostgreSQL — nothing is hard-coded here.
 */
(function () {
  "use strict";

  function render(stats) {
    document.querySelectorAll("[data-visitors-total]").forEach((el) => { el.textContent = SJ.fmtNumber(stats.total_visits); });
    document.querySelectorAll("[data-visitors-unique]").forEach((el) => { el.textContent = SJ.fmtNumber(stats.unique_visitors); });
    document.querySelectorAll("[data-visitors-today]").forEach((el) => { el.textContent = SJ.fmtNumber(stats.today); });
  }

  document.addEventListener("DOMContentLoaded", () => {
    API.post("/visitors/track", { path: location.pathname })
      .catch(() => API.get("/visitors"))
      .then(render)
      .catch(() => {
        document.querySelectorAll("[data-visitors-total]").forEach((el) => { el.textContent = "—"; });
      });
  });
})();
