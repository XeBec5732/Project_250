/**
 * admin.js — administrator dashboard (single page, vanilla JS).
 *
 * Content sections (teachers, administration, sports, activities,
 * achievements, facilities, gallery) are generated from the field schema the
 * Go backend publishes at GET /api/admin/schema, so the form fields and the
 * server-side validation always agree. Notices, admissions, school
 * information and admin users have dedicated views.
 */
(function () {
  "use strict";

  // ---------------- helpers ----------------
  const $ = (id) => document.getElementById(id);
  const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const safeUrl = (u) => (u && (/^\/(?!\/)/.test(u) || /^https?:\/\//i.test(u)) ? esc(u) : "");
  const label = (s) => String(s || "").replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());
  const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  function fmtDate(v, withTime) {
    if (!v) return "—";
    let d;
    if (/^\d{4}-\d{2}-\d{2}$/.test(v)) { const [y, m, dd] = v.split("-").map(Number); d = new Date(y, m - 1, dd); } else d = new Date(v);
    if (isNaN(d)) return "—";
    let s = d.getDate() + " " + MONTHS[d.getMonth()] + " " + d.getFullYear();
    if (withTime) s += ", " + String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
    return s;
  }
  /** ISO timestamp → "YYYY-MM-DDTHH:MM" in Bangladesh time (UTC+6, no DST) for <input type=datetime-local>. */
  function toDhakaLocal(iso) {
    const d = iso ? new Date(iso) : new Date();
    return new Date(d.getTime() + 6 * 3600 * 1000).toISOString().slice(0, 16);
  }
  const initials = (n) => String(n || "").replace(/\(.*?\)/g, "").replace(/\b(Mr|Mrs|Ms|Md|Dr)\.?\s/gi, "").trim().split(/\s+/).slice(0, 2).map((w) => w[0] || "").join("").toUpperCase();

  function toast(text, isError) {
    const t = $("toast");
    t.textContent = text;
    t.className = "toast show" + (isError ? " error" : "");
    clearTimeout(toast._t);
    toast._t = setTimeout(() => { t.className = "toast"; }, 3200);
  }

  function handleError(err) {
    if (err.status === 401) { location.href = "../login.html?role=admin"; return; }
    toast(err.message || "Something went wrong.", true);
  }

  // ---------------- state ----------------
  let ME = null;
  let SCHEMA = null;
  const refCache = {};
  const viewState = {};
  const VIEW_TITLES = {
    overview: "Overview", notices: "Notices", admissions: "Admission Applications", school: "School Information",
    admins: "Admin Users", account: "My Account", teacherAccounts: "Teacher Logins",
  };

  const COLUMNS = {
    teachers: [["photo_url", "Photo", "avatar"], ["full_name", "Name"], ["designation", "Designation"], ["subject", "Subject"], ["is_featured", "Featured", "bool"], ["is_active", "Active", "bool"], ["is_demo", "Demo", "bool"]],
    administration: [["photo_url", "Photo", "avatar"], ["full_name", "Name"], ["designation", "Designation"], ["category", "Category", "label"], ["display_order", "Order"], ["is_demo", "Demo", "bool"]],
    activities: [["cover_image_url", "Image", "img"], ["title", "Title"], ["category", "Category", "label"], ["event_date", "Date", "date"], ["is_featured", "Featured", "bool"], ["is_demo", "Demo", "bool"]],
    sports: [["cover_image_url", "Image", "img"], ["title", "Title"], ["sport", "Sport", "label"], ["event_date", "Date", "date"], ["result", "Result"], ["is_featured", "Featured", "bool"], ["is_demo", "Demo", "bool"]],
    achievements: [["title", "Title"], ["student_name", "Student / team"], ["category", "Category", "label"], ["year", "Year"], ["is_featured", "Featured", "bool"], ["is_demo", "Demo", "bool"]],
    facilities: [["image_url", "Image", "img"], ["title", "Title"], ["display_order", "Order"], ["is_verified", "Verified", "bool"]],
    alumni: [["photo_url", "Photo", "avatar"], ["full_name", "Name"], ["batch_year", "Batch"], ["profession", "Profession"], ["is_featured", "Homepage", "bool"], ["is_demo", "Demo", "bool"]],
    gallery: [["image_url", "Image", "img"], ["title", "Caption"], ["category", "Category", "label"], ["reuse_authorized", "Reuse OK", "bool"], ["display_order", "Order"]],
  };

  function cell(item, [key, , type]) {
    const v = item[key];
    switch (type) {
      case "bool": return v ? '<span class="yes" aria-label="Yes">✓</span>' : '<span class="no" aria-label="No">—</span>';
      case "img": return safeUrl(v) ? '<img class="thumb" src="' + safeUrl(v) + '" alt="">' : '<div class="thumb"></div>';
      case "avatar": return '<div class="avatar">' + (safeUrl(v) ? '<img src="' + safeUrl(v) + '" alt="">' : esc(initials(item.full_name))) + "</div>";
      case "label": return esc(label(v));
      case "date": return fmtDate(v);
      default: return esc(v ?? "—");
    }
  }

  // ---------------- drawer (create/edit forms) ----------------
  let drawerSubmit = null;
  function openDrawer(title, body, foot, onSubmit) {
    $("drawer-title").textContent = title;
    $("drawer-body").innerHTML = body;
    $("drawer-foot").innerHTML = foot || '<button type="button" class="btn btn-outline" data-close>Cancel</button><button type="submit" class="btn btn-primary">Save</button>';
    drawerSubmit = onSubmit;
    $("drawer").classList.add("open");
    $("drawer").setAttribute("aria-hidden", "false");
    const first = $("drawer-body").querySelector("input:not([type=hidden]):not([type=file]), select, textarea");
    if (first) first.focus();
  }
  function closeDrawer() {
    $("drawer").classList.remove("open");
    $("drawer").setAttribute("aria-hidden", "true");
    drawerSubmit = null;
  }
  function showFieldErrors(root, fields) {
    root.querySelectorAll(".field").forEach((f) => { f.classList.remove("invalid"); const e = f.querySelector(".error"); if (e) e.textContent = ""; });
    Object.entries(fields || {}).forEach(([name, msg]) => {
      const input = root.querySelector('[name="' + name + '"]');
      const field = input && input.closest(".field");
      if (field) { field.classList.add("invalid"); field.querySelector(".error").textContent = msg; }
    });
    const bad = root.querySelector(".field.invalid");
    if (bad) bad.scrollIntoView({ block: "center" });
  }

  // ---------------- form building from schema ----------------
  async function refOptions(resName) {
    if (!refCache[resName]) {
      const titleField = SCHEMA.resources[resName].title_field;
      refCache[resName] = API.get("/admin/" + resName, { limit: 200 }).then((r) => r.items.map((i) => [i.id, i[titleField]]));
    }
    return refCache[resName];
  }

  function uploadKind(f) { return /attachment/.test(f.name) ? "pdf" : "image"; }

  async function fieldHtml(f, value) {
    const id = "f_" + f.name;
    const req = f.required ? ' <span class="req">*</span>' : "";
    const v = value ?? f.default ?? (f.type === "bool" ? false : "");
    let input;
    switch (f.type) {
      case "longtext":
        input = '<textarea id="' + id + '" name="' + f.name + '" maxlength="' + (f.max || "") + '" rows="' + (f.max > 3000 ? 7 : 4) + '">' + esc(v) + "</textarea>";
        break;
      case "bool":
        return '<div class="field"><label class="check"><input type="checkbox" name="' + f.name + '"' + (v ? " checked" : "") + "> " + esc(f.label) + '</label><div class="error"></div></div>';
      case "enum":
        input = '<select id="' + id + '" name="' + f.name + '">' + (f.required ? "" : '<option value=""></option>') +
          f.options.map((o) => '<option value="' + esc(o) + '"' + (o === v ? " selected" : "") + ">" + esc(label(o)) + "</option>").join("") + "</select>";
        break;
      case "date":
        input = '<input type="date" id="' + id + '" name="' + f.name + '" value="' + esc(v || "") + '">';
        break;
      case "int":
        if (f.ref) {
          const opts = await refOptions(f.ref);
          input = '<select id="' + id + '" name="' + f.name + '"><option value="">— none —</option>' +
            opts.map(([oid, t]) => '<option value="' + oid + '"' + (oid === v ? " selected" : "") + ">" + esc(t) + "</option>").join("") + "</select>";
        } else {
          input = '<input type="number" id="' + id + '" name="' + f.name + '" value="' + esc(v ?? "") + '"' + (f.min ? ' min="' + f.min + '"' : "") + (f.max ? ' max="' + f.max + '"' : "") + ">";
        }
        break;
      case "url": {
        const kind = uploadKind(f);
        input = '<div class="upload-row"><input type="text" id="' + id + '" name="' + f.name + '" value="' + esc(v) + '" placeholder="/uploads/... or https://...">' +
          '<label class="btn btn-outline btn-sm">Upload<input type="file" data-upload-for="' + f.name + '" data-kind="' + kind + '" accept="' + (kind === "pdf" ? "application/pdf" : "image/jpeg,image/png,image/webp,image/gif") + '"></label></div>' +
          (kind === "image" ? '<img class="preview" data-preview-for="' + f.name + '" src="' + safeUrl(v) + '" alt=""' + (safeUrl(v) ? "" : " hidden") + ">" : "");
        break;
      }
      default:
        input = '<input type="text" id="' + id + '" name="' + f.name + '" value="' + esc(v) + '" maxlength="' + (f.max || "") + '">';
    }
    return '<div class="field"><label for="' + id + '">' + esc(f.label) + req + "</label>" + input + '<div class="error"></div></div>';
  }

  async function buildForm(fields, item) {
    const parts = await Promise.all(fields.map((f) => fieldHtml(f, item ? item[f.name] : undefined)));
    return parts.join("");
  }

  function collect(root, fields) {
    const out = {};
    fields.forEach((f) => {
      const el = root.querySelector('[name="' + f.name + '"]');
      if (!el) return;
      out[f.name] = f.type === "bool" ? el.checked : el.value;
    });
    return out;
  }

  // uploads inside any form
  document.addEventListener("change", async (e) => {
    const input = e.target.closest("input[type=file][data-upload-for]");
    if (!input || !input.files.length) return;
    const form = input.closest("form") || document;
    const target = form.querySelector('[name="' + input.dataset.uploadFor + '"]');
    const btn = input.parentElement;
    btn.firstChild.textContent = "Uploading…";
    try {
      const res = await API.upload(input.files[0], input.dataset.kind);
      target.value = res.url;
      const prev = form.querySelector('[data-preview-for="' + input.dataset.uploadFor + '"]');
      if (prev) { prev.src = res.url; prev.hidden = false; }
      const nameField = form.querySelector('[name="attachment_name"]');
      if (input.dataset.kind === "pdf" && nameField && !nameField.value) nameField.value = res.name;
      toast("File uploaded.");
    } catch (err) {
      handleError(err);
    } finally {
      btn.firstChild.textContent = "Upload";
      input.value = "";
    }
  });

  // ---------------- generic resource view ----------------
  async function resourceView(name) {
    const res = SCHEMA.resources[name];
    const st = viewState[name] || (viewState[name] = { q: "", filter: "", page: 1 });
    const enumField = res.fields.find((f) => f.type === "enum" && f.options);
    const hasDemo = res.fields.some((f) => f.name === "is_demo");
    const view = $("view");
    view.innerHTML =
      '<div class="admin-toolbar"><input type="search" id="r-search" placeholder="Search ' + esc(res.label.toLowerCase()) + '…" value="' + esc(st.q) + '">' +
      (enumField ? '<select id="r-filter"><option value="">All ' + esc(enumField.label.toLowerCase()) + "</option>" +
        enumField.options.map((o) => '<option value="' + o + '"' + (st.filter === o ? " selected" : "") + ">" + esc(label(o)) + "</option>").join("") + "</select>" : "") +
      (hasDemo ? '<select id="r-demo"><option value="">Real + demo</option><option value="false"' + (st.demo === "false" ? " selected" : "") + '>Real only</option><option value="true"' + (st.demo === "true" ? " selected" : "") + ">Demo only</option></select>" : "") +
      '<span class="spacer"></span><button class="btn btn-primary btn-sm" id="r-new">+ Add ' + esc(res.label.replace(/s$/, "").toLowerCase()) + "</button></div>" +
      '<div class="table-wrap" id="r-table"><p class="loading" style="padding:1rem">Loading…</p></div><div class="pagination" id="r-pager"></div>';

    const reload = async () => {
      const params = { q: st.q, page: st.page, limit: 20 };
      if (enumField) params[enumField.name] = st.filter;
      if (hasDemo) params.is_demo = st.demo;
      try {
        const data = await API.get("/admin/" + name, params);
        const cols = COLUMNS[name];
        $("r-table").innerHTML = data.items.length
          ? '<table class="data"><thead><tr>' + cols.map((c) => "<th>" + c[1] + "</th>").join("") + '<th></th></tr></thead><tbody>' +
            data.items.map((it) => "<tr>" + cols.map((c) => "<td>" + cell(it, c) + "</td>").join("") +
              '<td class="actions"><button class="btn btn-outline btn-sm" data-edit="' + it.id + '">Edit</button> <button class="btn btn-danger btn-sm" data-del="' + it.id + '">Delete</button></td></tr>').join("") +
            "</tbody></table>"
          : '<div class="empty-state" style="border:0">No records yet. Use “Add” to create one.</div>';
        const pages = Math.ceil(data.total / 20);
        $("r-pager").innerHTML = pages > 1 ? Array.from({ length: pages }, (_, i) => '<button class="chip" data-page="' + (i + 1) + '" aria-pressed="' + (i + 1 === st.page) + '">' + (i + 1) + "</button>").join("") : "";
      } catch (err) { handleError(err); }
    };

    const edit = async (id) => {
      const item = id ? await API.get("/admin/" + name + "/" + id) : null;
      openDrawer((id ? "Edit " : "Add ") + res.label.replace(/s$/, "").toLowerCase(), await buildForm(res.fields, item), null, async () => {
        const body = collect($("drawer-form"), res.fields);
        try {
          if (id) await API.put("/admin/" + name + "/" + id, body); else await API.post("/admin/" + name, body);
          delete refCache[name];
          closeDrawer();
          toast("Saved.");
          reload();
        } catch (err) {
          if (err.status === 422) showFieldErrors($("drawer-form"), err.fields); else handleError(err);
        }
      });
    };

    $("r-search").addEventListener("input", debounce(() => { st.q = $("r-search").value.trim(); st.page = 1; reload(); }));
    if (enumField) $("r-filter").addEventListener("change", (e) => { st.filter = e.target.value; st.page = 1; reload(); });
    if (hasDemo) $("r-demo").addEventListener("change", (e) => { st.demo = e.target.value; st.page = 1; reload(); });
    $("r-new").addEventListener("click", () => edit(null).catch(handleError));
    view.addEventListener("click", async (e) => {
      const ed = e.target.closest("[data-edit]");
      const del = e.target.closest("[data-del]");
      const pg = e.target.closest("[data-page]");
      if (ed) edit(ed.dataset.edit).catch(handleError);
      if (pg) { st.page = Number(pg.dataset.page); reload(); }
      if (del && confirm("Delete this record permanently?")) {
        try { await API.del("/admin/" + name + "/" + del.dataset.del); delete refCache[name]; toast("Deleted."); reload(); } catch (err) { handleError(err); }
      }
    });
    reload();
  }

  function debounce(fn, ms) { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms || 300); }; }

  // ---------------- overview ----------------
  async function overviewView() {
    const s = await API.get("/admin/dashboard");
    const max = Math.max(1, ...s.visits_by_day.map((d) => d.count));
    const tiles = [
      ["Total visitors", s.visitors.total_visits, "accent"], ["Unique visitors", s.visitors.unique_visitors], ["Visits today", s.visitors.today],
      ["Teachers", s.teachers], ["Students", s.students, "brass"], ["Teacher logins", s.teacher_accounts], ["Alumni", s.alumni], ["Published notices", s.published_notices], ["Scheduled notices", s.scheduled_notices, "brass"],
      ["Activities", s.activities], ["Sports events", s.sports_events], ["Achievements", s.achievements], ["Gallery images", s.gallery_images],
      ["Pending applications", s.pending_admissions, "accent"], ["All applications", s.total_admissions],
    ];
    $("view").innerHTML =
      (s.demo_records ? '<div class="alert alert-info"><b>' + s.demo_records + " demo records</b> are visible on the website. Replace them with verified information, then delete them (use the “Demo only” filter in each section).</div>" : "") +
      '<div class="tiles">' + tiles.map(([t, v, c]) => '<div class="tile ' + (c || "") + '"><b>' + Number(v).toLocaleString("en-US") + "</b><span>" + t + "</span></div>").join("") + "</div>" +
      '<div class="panel"><h2>Visits — last 14 days</h2><div class="bars">' +
      s.visits_by_day.map((d) => '<div class="bar" style="height:' + (d.count / max) * 100 + '%" title="' + d.day + ": " + d.count + '"><span>' + (d.count || "") + "</span></div>").join("") +
      '</div><div class="bar-labels">' + s.visits_by_day.map((d) => "<span>" + d.day.slice(8) + "</span>").join("") + "</div></div>" +
      '<div class="panel"><h2>Recent applications</h2>' +
      (s.recent_admissions.length
        ? '<div class="table-wrap"><table class="data"><thead><tr><th>Ref</th><th>Applicant</th><th>Class</th><th>Status</th><th>Received</th></tr></thead><tbody>' +
          s.recent_admissions.map((a) => "<tr><td>" + esc(a.reference_no) + "</td><td>" + esc(a.applicant_name) + "</td><td>" + esc(a.class_applying) + '</td><td><span class="status status-' + a.status + '">' + a.status + "</span></td><td>" + fmtDate(a.created_at, true) + "</td></tr>").join("") +
          "</tbody></table></div>"
        : '<p class="card-meta">No applications yet.</p>') + "</div>";
    updatePending(s.pending_admissions);
  }

  function updatePending(n) {
    const el = $("pending-count");
    el.hidden = !n;
    el.textContent = n;
  }

  // ---------------- notices ----------------
  const NOTICE_FIELDS = () => [
    { name: "title", label: "Title", type: "text", required: true, max: 200 },
    { name: "category", label: "Category", type: "enum", required: true, options: SCHEMA.notice_categories },
    { name: "description", label: "Description", type: "longtext", max: 20000 },
    { name: "attachment_url", label: "PDF attachment", type: "url", max: 300 },
    { name: "attachment_name", label: "Attachment display name", type: "text", max: 200 },
    { name: "is_pinned", label: "Pin to top", type: "bool" },
    { name: "is_important", label: "Mark as important (highlighted)", type: "bool" },
    { name: "status", label: "Status", type: "enum", required: true, options: ["published", "draft"], default: "published" },
  ];

  function noticeStatus(n) {
    if (n.status === "draft") return "draft";
    return n.is_scheduled ? "scheduled" : "published";
  }

  async function noticesView() {
    const st = viewState.notices || (viewState.notices = { q: "", category: "", page: 1 });
    $("view").innerHTML =
      '<div class="admin-toolbar"><input type="search" id="n-search" placeholder="Search notices…" value="' + esc(st.q) + '">' +
      '<select id="n-cat"><option value="">All categories</option>' + SCHEMA.notice_categories.map((c) => '<option value="' + c + '"' + (c === st.category ? " selected" : "") + ">" + label(c) + "</option>").join("") + "</select>" +
      '<span class="spacer"></span><button class="btn btn-primary btn-sm" id="n-new">+ Publish notice</button></div>' +
      '<div class="table-wrap" id="n-table"></div><div class="pagination" id="n-pager"></div>';

    const reload = async () => {
      try {
        const data = await API.get("/admin/notices", { q: st.q, category: st.category, page: st.page, limit: 20 });
        $("n-table").innerHTML = data.items.length
          ? '<table class="data"><thead><tr><th>Title</th><th>Category</th><th>Status</th><th>Publish date</th><th>Pinned</th><th></th></tr></thead><tbody>' +
            data.items.map((n) => "<tr><td>" + (n.is_important ? '<span class="badge badge-important">!</span> ' : "") + esc(n.title) + (n.attachment_url ? ' <span class="badge">PDF</span>' : "") + "</td><td>" + label(n.category) +
              '</td><td><span class="status status-' + noticeStatus(n) + '">' + noticeStatus(n) + "</span></td><td>" + fmtDate(n.publish_at, true) +
              '</td><td><button class="btn btn-outline btn-sm" data-pin="' + n.id + '" data-pinned="' + n.is_pinned + '">' + (n.is_pinned ? "Unpin" : "Pin") + "</button></td>" +
              '<td class="actions"><button class="btn btn-outline btn-sm" data-edit="' + n.id + '">Edit</button> <button class="btn btn-danger btn-sm" data-del="' + n.id + '">Delete</button></td></tr>').join("") + "</tbody></table>"
          : '<div class="empty-state" style="border:0">No notices.</div>';
        const pages = Math.ceil(data.total / 20);
        $("n-pager").innerHTML = pages > 1 ? Array.from({ length: pages }, (_, i) => '<button class="chip" data-page="' + (i + 1) + '" aria-pressed="' + (i + 1 === st.page) + '">' + (i + 1) + "</button>").join("") : "";
      } catch (err) { handleError(err); }
    };

    const edit = async (id) => {
      const n = id ? await API.get("/admin/notices/" + id) : null;
      const fields = NOTICE_FIELDS();
      const body = (await buildForm(fields, n)) +
        '<div class="field"><label for="f_publish_at">Publish date & time (Bangladesh time)</label><input type="datetime-local" id="f_publish_at" name="publish_at" value="' + toDhakaLocal(n && n.publish_at) + '">' +
        '<div class="hint">Choose a future time to schedule the notice; it appears on the website automatically.</div><div class="error"></div></div>';
      openDrawer(id ? "Edit notice" : "Publish notice", body, null, async () => {
        const data = collect($("drawer-form"), fields);
        data.publish_at = $("drawer-form").querySelector('[name="publish_at"]').value;
        try {
          if (id) await API.put("/admin/notices/" + id, data); else await API.post("/admin/notices", data);
          closeDrawer(); toast("Notice saved."); reload();
        } catch (err) { if (err.status === 422) showFieldErrors($("drawer-form"), err.fields); else handleError(err); }
      });
    };

    $("n-search").addEventListener("input", debounce(() => { st.q = $("n-search").value.trim(); st.page = 1; reload(); }));
    $("n-cat").addEventListener("change", (e) => { st.category = e.target.value; st.page = 1; reload(); });
    $("n-new").addEventListener("click", () => edit(null).catch(handleError));
    $("view").addEventListener("click", async (e) => {
      const t = e.target;
      if (t.closest("[data-edit]")) edit(t.closest("[data-edit]").dataset.edit).catch(handleError);
      if (t.closest("[data-page]")) { st.page = Number(t.closest("[data-page]").dataset.page); reload(); }
      const pin = t.closest("[data-pin]");
      if (pin) { try { await API.patch("/admin/notices/" + pin.dataset.pin + "/pin", { is_pinned: pin.dataset.pinned !== "true" }); reload(); } catch (err) { handleError(err); } }
      const del = t.closest("[data-del]");
      if (del && confirm("Delete this notice?")) { try { await API.del("/admin/notices/" + del.dataset.del); toast("Notice deleted."); reload(); } catch (err) { handleError(err); } }
    });
    reload();
  }

  // ---------------- admissions ----------------
  async function admissionsView() {
    const st = viewState.admissions || (viewState.admissions = { q: "", status: "pending", page: 1 });
    $("view").innerHTML =
      '<div class="admin-toolbar"><input type="search" id="a-search" placeholder="Search name, phone or reference…" value="' + esc(st.q) + '">' +
      '<select id="a-status"><option value="">All statuses</option>' + SCHEMA.admission_statuses.map((s) => '<option value="' + s + '"' + (s === st.status ? " selected" : "") + ">" + label(s) + "</option>").join("") + "</select></div>" +
      '<div class="table-wrap" id="a-table"></div><div class="pagination" id="a-pager"></div>';

    const reload = async () => {
      try {
        const data = await API.get("/admin/admissions", { q: st.q, status: st.status, page: st.page, limit: 20 });
        $("a-table").innerHTML = data.items.length
          ? '<table class="data"><thead><tr><th>Reference</th><th>Applicant</th><th>Class</th><th>Guardian</th><th>Phone</th><th>Status</th><th>Received</th><th></th></tr></thead><tbody>' +
            data.items.map((a) => "<tr><td>" + esc(a.reference_no) + "</td><td>" + esc(a.applicant_name) + "</td><td>" + esc(a.class_applying) + "</td><td>" + esc(a.guardian_name) +
              "</td><td>" + esc(a.guardian_phone) + '</td><td><span class="status status-' + a.status + '">' + a.status + "</span></td><td>" + fmtDate(a.created_at, true) +
              '</td><td class="actions"><button class="btn btn-outline btn-sm" data-view-app="' + a.id + '">Review</button></td></tr>').join("") + "</tbody></table>"
          : '<div class="empty-state" style="border:0">No applications in this list.</div>';
        const pages = Math.ceil(data.total / 20);
        $("a-pager").innerHTML = pages > 1 ? Array.from({ length: pages }, (_, i) => '<button class="chip" data-page="' + (i + 1) + '" aria-pressed="' + (i + 1 === st.page) + '">' + (i + 1) + "</button>").join("") : "";
      } catch (err) { handleError(err); }
    };

    const review = async (id) => {
      const a = await API.get("/admin/admissions/" + id);
      const rows = [["Reference", a.reference_no], ["Applicant", a.applicant_name], ["Class", a.class_applying], ["Guardian", a.guardian_name],
        ["Guardian phone", a.guardian_phone], ["Email", a.email || "—"], ["Previous institution", a.previous_institution || "—"], ["Message", a.message || "—"],
        ["Received", fmtDate(a.created_at, true)], ["Last reviewed", a.reviewed_at ? fmtDate(a.reviewed_at, true) + " by " + (a.reviewed_by_name || "—") : "Not yet"]];
      const body = '<table class="detail-table"><tbody>' + rows.map(([k, v]) => "<tr><th>" + k + "</th><td>" + esc(v) + "</td></tr>").join("") + "</tbody></table>" +
        '<div class="field"><label for="f_status">Status</label><select id="f_status" name="status">' + SCHEMA.admission_statuses.map((s) => '<option value="' + s + '"' + (s === a.status ? " selected" : "") + ">" + label(s) + "</option>").join("") + '</select><div class="error"></div></div>' +
        '<div class="field"><label for="f_note">Internal note</label><textarea id="f_note" name="admin_note" maxlength="2000">' + esc(a.admin_note) + '</textarea><div class="error"></div></div>';
      const foot = (ME.role === "superadmin" ? '<button type="button" class="btn btn-danger" id="app-delete" style="margin-right:auto">Delete</button>' : "") +
        '<button type="button" class="btn btn-outline" data-close>Close</button><button type="submit" class="btn btn-primary">Update status</button>';
      openDrawer("Application " + a.reference_no, body, foot, async () => {
        const f = $("drawer-form");
        try {
          await API.patch("/admin/admissions/" + id, { status: f.status.value, admin_note: f.admin_note.value });
          closeDrawer(); toast("Application updated."); reload();
          API.get("/admin/dashboard").then((s) => updatePending(s.pending_admissions)).catch(() => {});
        } catch (err) { if (err.status === 422) showFieldErrors(f, err.fields); else handleError(err); }
      });
      const delBtn = $("app-delete");
      if (delBtn) delBtn.addEventListener("click", async () => {
        if (!confirm("Delete this application permanently? This cannot be undone.")) return;
        try { await API.del("/admin/admissions/" + id); closeDrawer(); toast("Application deleted."); reload(); } catch (err) { handleError(err); }
      });
    };

    $("a-search").addEventListener("input", debounce(() => { st.q = $("a-search").value.trim(); st.page = 1; reload(); }));
    $("a-status").addEventListener("change", (e) => { st.status = e.target.value; st.page = 1; reload(); });
    $("view").addEventListener("click", (e) => {
      const v = e.target.closest("[data-view-app]");
      if (v) review(v.dataset.viewApp).catch(handleError);
      const pg = e.target.closest("[data-page]");
      if (pg) { st.page = Number(pg.dataset.page); reload(); }
    });
    reload();
  }

  // ---------------- school information ----------------
  const SCHOOL_GROUPS = [
    ["Identity & contact", ["name", "name_bn", "motto", "established_year", "address", "phone", "email"]],
    ["Online presence", ["website_url", "facebook_url", "youtube_url", "map_embed_url"]],
    ["Images", ["logo_url", "hero_image_url"]],
    ["Homepage & About page", ["welcome_title", "intro", "history", "milestones", "mission", "vision", "philosophy", "campus_info", "academic_environment", "notable_alumni"]],
    ["Headteacher", ["principal_name", "principal_title", "principal_photo_url", "principal_message"]],
    ["Admission page", ["admission_open", "admission_intro", "admission_eligibility", "admission_classes", "admission_procedure", "admission_documents", "admission_dates", "admission_faqs"]],
    ["Footer", ["disclaimer"]],
  ];

  async function schoolView() {
    const info = await API.get("/school");
    const byName = Object.fromEntries(SCHEMA.school.fields.map((f) => [f.name, f]));
    let html = '<form id="school-form" novalidate>';
    for (const [title, names] of SCHOOL_GROUPS) {
      html += '<div class="panel"><h2>' + title + "</h2>" + (await buildForm(names.map((n) => byName[n]).filter(Boolean), info)) + "</div>";
    }
    html += '<div style="position:sticky;bottom:0;background:#f2f4f8;padding:1rem 0"><button class="btn btn-primary" type="submit">Save school information</button> <span class="card-meta">Last updated ' + fmtDate(info.updated_at, true) + "</span></div></form>";
    $("view").innerHTML = html;
    $("school-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      try {
        await API.put("/admin/school", collect(e.target, SCHEMA.school.fields));
        toast("School information saved.");
      } catch (err) { if (err.status === 422) showFieldErrors(e.target, err.fields); else handleError(err); }
    });
  }

  // ---------------- admin users ----------------
  async function adminsView() {
    const reload = async () => {
      const data = await API.get("/admin/admins");
      $("u-table").innerHTML = '<table class="data"><thead><tr><th>Username</th><th>Name</th><th>Role</th><th>Status</th><th>Last login</th><th></th></tr></thead><tbody>' +
        data.items.map((u) => "<tr><td>" + esc(u.username) + "</td><td>" + esc(u.full_name) + "</td><td>" + esc(label(u.role)) + '</td><td><span class="status ' + (u.is_active ? "status-accepted" : "status-draft") + '">' + (u.is_active ? "active" : "disabled") + "</span></td><td>" + fmtDate(u.last_login_at, true) +
          '</td><td class="actions">' + (u.id === ME.id ? '<span class="card-meta">You</span>' :
            '<button class="btn btn-outline btn-sm" data-toggle="' + u.id + '" data-active="' + u.is_active + '">' + (u.is_active ? "Disable" : "Enable") + '</button> <button class="btn btn-danger btn-sm" data-del="' + u.id + '">Delete</button>') + "</td></tr>").join("") + "</tbody></table>";
    };
    $("view").innerHTML = '<div class="admin-toolbar"><span class="card-meta">Editors can manage content; only superadmins can manage users and delete applications.</span><span class="spacer"></span><button class="btn btn-primary btn-sm" id="u-new">+ Add admin</button></div><div class="table-wrap" id="u-table"></div>';
    $("u-new").addEventListener("click", () => {
      openDrawer("Add administrator",
        '<div class="field"><label for="u1">Username <span class="req">*</span></label><input id="u1" name="username" maxlength="50" autocomplete="off"><div class="error"></div></div>' +
        '<div class="field"><label for="u2">Full name</label><input id="u2" name="full_name" maxlength="120"><div class="error"></div></div>' +
        '<div class="field"><label for="u3">Password <span class="req">*</span></label><input id="u3" name="password" type="password" minlength="8" maxlength="72" autocomplete="new-password"><div class="hint">At least 8 characters.</div><div class="error"></div></div>' +
        '<div class="field"><label for="u4">Role</label><select id="u4" name="role"><option value="editor">Editor</option><option value="superadmin">Superadmin</option></select><div class="error"></div></div>',
        null, async () => {
          const f = $("drawer-form");
          try {
            await API.post("/admin/admins", { username: f.username.value.trim(), full_name: f.full_name.value, password: f.password.value, role: f.role.value });
            closeDrawer(); toast("Administrator added."); reload();
          } catch (err) { if (err.status === 422) showFieldErrors(f, err.fields); else handleError(err); }
        });
    });
    $("view").addEventListener("click", async (e) => {
      const tg = e.target.closest("[data-toggle]");
      const del = e.target.closest("[data-del]");
      try {
        if (tg) { await API.patch("/admin/admins/" + tg.dataset.toggle, { is_active: tg.dataset.active !== "true" }); reload(); }
        if (del && confirm("Delete this administrator?")) { await API.del("/admin/admins/" + del.dataset.del); toast("Administrator deleted."); reload(); }
      } catch (err) { handleError(err); }
    });
    await reload();
  }

  // ---------------- teacher login accounts ----------------
  async function teacherAccountsView() {
    const reload = async () => {
      const data = await API.get("/admin/teacher-accounts");
      $("ta-table").innerHTML = data.items.length ? '<table class="data"><thead><tr><th>Teacher</th><th>Designation</th><th>Username</th><th>Status</th><th>Last login</th><th></th></tr></thead><tbody>' +
        data.items.map((a) => "<tr><td>" + esc(a.full_name) + "</td><td>" + esc(a.designation) + "</td><td><code>" + esc(a.username) + '</code></td><td><span class="status ' + (a.is_active ? "status-accepted" : "status-draft") + '">' + (a.is_active ? "active" : "disabled") + "</span>" +
          (a.has_password ? "" : ' <span class="status status-pending">no password</span>') + "</td><td>" + fmtDate(a.last_login_at, true) +
          '</td><td class="actions"><button class="btn btn-outline btn-sm" data-ta-pw="' + a.id + '">Reset password</button> <button class="btn btn-outline btn-sm" data-ta-toggle="' + a.id + '" data-active="' + a.is_active + '">' + (a.is_active ? "Disable" : "Enable") +
          '</button> <button class="btn btn-danger btn-sm" data-ta-del="' + a.id + '">Delete</button></td></tr>').join("") + "</tbody></table>"
        : '<div class="empty-state" style="border:0">No teacher logins yet.</div>';
    };
    $("view").innerHTML = '<div class="admin-toolbar"><span class="card-meta">Teachers use these logins on the Teacher portal to manage student records and results.</span><span class="spacer"></span><button class="btn btn-primary btn-sm" id="ta-new">+ Create teacher login</button></div><div class="table-wrap" id="ta-table"></div>';
    $("ta-new").addEventListener("click", async () => {
      const teachers = (await API.get("/admin/teachers", { limit: 200 })).items;
      openDrawer("Create teacher login",
        '<div class="field"><label for="ta1">Teacher</label><select id="ta1" name="teacher_id">' + teachers.map((t) => '<option value="' + t.id + '">' + esc(t.full_name) + " — " + esc(t.designation) + "</option>").join("") + '</select><div class="error"></div></div>' +
        '<div class="field"><label for="ta2">Username</label><input id="ta2" name="username" maxlength="50" autocomplete="off"><div class="error"></div></div>' +
        '<div class="field"><label for="ta3">Password</label><input id="ta3" name="password" type="password" minlength="8" autocomplete="new-password"><div class="hint">At least 8 characters. Share it with the teacher privately.</div><div class="error"></div></div>',
        null, async () => {
          const f = $("drawer-form");
          try { await API.post("/admin/teacher-accounts", { teacher_id: Number(f.teacher_id.value), username: f.username.value.trim(), password: f.password.value }); closeDrawer(); toast("Teacher login created."); reload(); }
          catch (err) { if (err.status === 422) showFieldErrors(f, err.fields); else handleError(err); }
        });
    });
    $("view").addEventListener("click", async (e) => {
      const t = e.target;
      try {
        const pw = t.closest("[data-ta-pw]");
        if (pw) {
          openDrawer("Reset teacher password", '<div class="field"><label for="tp">New password</label><input id="tp" name="password" type="password" minlength="8" autocomplete="new-password"><div class="error"></div></div>', null, async () => {
            const f = $("drawer-form");
            try { await API.patch("/admin/teacher-accounts/" + pw.dataset.taPw, { password: f.password.value }); closeDrawer(); toast("Password reset; the teacher's sessions were signed out."); reload(); }
            catch (err) { if (err.status === 422) showFieldErrors(f, err.fields); else handleError(err); }
          });
        }
        const tg = t.closest("[data-ta-toggle]");
        if (tg) { await API.patch("/admin/teacher-accounts/" + tg.dataset.taToggle, { is_active: tg.dataset.active !== "true" }); reload(); }
        const del = t.closest("[data-ta-del]");
        if (del && confirm("Delete this teacher login? The teacher profile stays on the website.")) { await API.del("/admin/teacher-accounts/" + del.dataset.taDel); toast("Login deleted."); reload(); }
      } catch (err) { handleError(err); }
    });
    await reload();
  }

  // ---------------- my account ----------------
  function accountView() {
    $("view").innerHTML = '<div class="panel" style="max-width:520px"><h2>Change password</h2><form id="pw-form" novalidate>' +
      '<p class="card-meta">Signed in as <b>' + esc(ME.username) + "</b> (" + esc(label(ME.role)) + ").</p>" +
      '<div class="field"><label for="p1">Current password</label><input id="p1" name="current_password" type="password" autocomplete="current-password"><div class="error"></div></div>' +
      '<div class="field"><label for="p2">New password</label><input id="p2" name="new_password" type="password" autocomplete="new-password" minlength="8" maxlength="72"><div class="hint">At least 8 characters. You will be signed out of all devices.</div><div class="error"></div></div>' +
      '<button class="btn btn-primary" type="submit">Change password</button></form></div>';
    $("pw-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      try {
        await API.put("/admin/me/password", { current_password: e.target.current_password.value, new_password: e.target.new_password.value });
        toast("Password changed. Please log in again.");
        setTimeout(() => { location.href = "../login.html?role=admin"; }, 1200);
      } catch (err) { if (err.status === 422) showFieldErrors(e.target, err.fields); else handleError(err); }
    });
  }

  // ---------------- router ----------------
  const VIEWS = { teacherAccounts: teacherAccountsView, overview: overviewView, notices: noticesView, admissions: admissionsView, school: schoolView, admins: adminsView, account: accountView };

  async function show(name) {
    if (!VIEWS[name] && !SCHEMA.resources[name]) name = "overview";
    if (name === "admins" && ME.role !== "superadmin") name = "overview";
    document.querySelectorAll("#admin-nav button").forEach((b) => b.setAttribute("aria-current", String(b.dataset.view === name)));
    $("view-title").textContent = VIEW_TITLES[name] || SCHEMA.resources[name].label;
    // replace the view element to drop old event listeners
    const fresh = $("view").cloneNode(false);
    $("view").replaceWith(fresh);
    fresh.innerHTML = '<p class="loading">Loading…</p>';
    if (location.hash !== "#" + name) history.replaceState(null, "", "#" + name);
    $("admin-side").classList.remove("open");
    try {
      if (VIEWS[name]) await VIEWS[name](); else await resourceView(name);
    } catch (err) { handleError(err); }
  }

  async function init() {
    try {
      ME = await API.get("/admin/me");
    } catch (e) {
      location.href = "../login.html?role=admin";
      return;
    }
    $("who").textContent = (ME.full_name || ME.username) + " · " + label(ME.role);
    if (ME.role !== "superadmin") document.querySelectorAll("[data-super]").forEach((b) => b.closest("li").remove());
    SCHEMA = await API.get("/admin/schema");

    $("admin-nav").addEventListener("click", (e) => { const b = e.target.closest("[data-view]"); if (b) show(b.dataset.view); });
    $("menu-toggle").addEventListener("click", () => $("admin-side").classList.toggle("open"));
    $("logout").addEventListener("click", async () => { try { await API.post("/admin/logout"); } finally { location.href = "../login.html?role=admin"; } });
    $("drawer").addEventListener("click", (e) => { if (e.target.id === "drawer" || e.target.closest("[data-close]")) closeDrawer(); });
    document.addEventListener("keydown", (e) => { if (e.key === "Escape") closeDrawer(); });
    $("drawer-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      if (!drawerSubmit) return;
      const btn = $("drawer-foot").querySelector("[type=submit]");
      if (btn) btn.disabled = true;
      try { await drawerSubmit(); } finally { if (btn) btn.disabled = false; }
    });
    show(location.hash.slice(1) || "overview");
  }

  document.addEventListener("DOMContentLoaded", init);
})();
