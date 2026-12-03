/**
 * admission.js — renders admission information entered by administrators
 * and handles the inquiry form (client-side validation mirrors the Go
 * backend validation; the backend remains the source of truth).
 */
(function () {
  "use strict";
  const $ = (id) => document.getElementById(id);
  const PHONE_RE = /^(?:\+?88)?01[3-9]\d{8}$/;
  const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

  function list(id, items, empty) {
    $(id).innerHTML = items.length ? items.map((i) => "<li>" + SJ.esc(i) + "</li>").join("") : "<li>" + SJ.esc(empty) + "</li>";
  }

  function renderInfo(s) {
    $("admission-status").innerHTML = s.admission_open
      ? '<div class="alert alert-success"><b>Admission inquiries are open.</b> Submit the form and the school office will contact you.</div>'
      : '<div class="alert alert-info">Admission is not currently announced. You may still send an inquiry; check the Notice Board for the official admission notice.</div>';
    $("adm-intro").innerHTML = SJ.paragraphs(s.admission_intro) || "<p>Admission details will be published by the school office.</p>";
    list("adm-eligibility", SJ.lines(s.admission_eligibility), "To be announced by the school.");
    const classes = SJ.lines(s.admission_classes);
    list("adm-classes", classes, "To be announced by the school.");
    const sel = $("class_applying");
    (classes.length ? classes : ["Class 1", "Class 2", "Class 3", "Class 4", "Class 5", "Class 6", "Class 7", "Class 8", "Class 9"])
      .forEach((c) => sel.insertAdjacentHTML("beforeend", "<option>" + SJ.esc(c) + "</option>"));
    $("adm-procedure").innerHTML = SJ.lines(s.admission_procedure).map((l) => "<li>" + SJ.esc(l) + "</li>").join("");
    list("adm-documents", SJ.lines(s.admission_documents), "To be announced by the school.");
    $("adm-dates").innerHTML = SJ.pairs(s.admission_dates).map(([k, v]) => "<tr><td>" + SJ.esc(k) + "</td><td>" + SJ.esc(v || "To be announced") + "</td></tr>").join("") ||
      '<tr><td colspan="2">Dates will be announced on the Notice Board.</td></tr>';
    $("adm-faqs").innerHTML = SJ.pairs(s.admission_faqs).map(([q, a]) => '<details class="faq"><summary>' + SJ.esc(q) + "</summary><p>" + SJ.esc(a) + "</p></details>").join("");
    list("adm-contact", [s.address, "Phone: " + (s.phone || "to be confirmed"), "Email: " + (s.email || "to be confirmed")], "");
  }

  function setError(name, msg) {
    const input = document.querySelector('[name="' + name + '"]');
    if (!input) return;
    const field = input.closest(".field");
    field.classList.toggle("invalid", !!msg);
    field.querySelector(".error").textContent = msg || "";
    input.setAttribute("aria-invalid", msg ? "true" : "false");
  }

  function validate(data) {
    const errs = {};
    if (data.applicant_name.length < 3) errs.applicant_name = "Enter the applicant's full name.";
    if (!data.class_applying) errs.class_applying = "Select a class.";
    if (data.guardian_name.length < 3) errs.guardian_name = "Enter the guardian's full name.";
    if (!PHONE_RE.test(data.guardian_phone.replace(/[\s-]/g, ""))) errs.guardian_phone = "Enter a valid mobile number, e.g. 01712345678.";
    if (data.email && !EMAIL_RE.test(data.email)) errs.email = "Enter a valid email or leave it empty.";
    return errs;
  }

  async function onSubmit(e) {
    e.preventDefault();
    const form = e.target;
    const data = Object.fromEntries(new FormData(form).entries());
    Object.keys(data).forEach((k) => { data[k] = String(data[k]).trim(); });
    ["applicant_name", "class_applying", "guardian_name", "guardian_phone", "email", "previous_institution", "message"].forEach((k) => setError(k, ""));
    const errs = validate(data);
    if (Object.keys(errs).length) {
      Object.entries(errs).forEach(([k, v]) => setError(k, v));
      form.querySelector('[aria-invalid="true"]').focus();
      return;
    }
    const btn = form.querySelector("button[type=submit]");
    btn.disabled = true; btn.textContent = "Submitting…";
    try {
      const res = await API.post("/admissions", data);
      $("form-result").innerHTML = '<div class="alert alert-success" role="status"><b>' + SJ.esc(res.message) +
        "</b><br>Reference number: <b>" + SJ.esc(res.reference_no) + "</b></div>";
      form.reset();
    } catch (err) {
      Object.entries(err.fields || {}).forEach(([k, v]) => setError(k, v));
      $("form-result").innerHTML = '<div class="alert alert-error" role="alert">' + SJ.esc(err.message) + "</div>";
    } finally {
      btn.disabled = false; btn.textContent = "Submit inquiry";
    }
  }

  document.addEventListener("DOMContentLoaded", () => {
    SJ.school().then(renderInfo).catch((e) => SJ.errorBox($("adm-intro"), e));
    API.get("/notices", { category: "admission", limit: 5 })
      .then((r) => { $("adm-notices").innerHTML = r.items.length ? r.items.map(SJ.ui.noticeItem).join("") : "<li>" + SJ.empty("No admission notices at the moment.") + "</li>"; })
      .catch((e) => SJ.errorBox($("adm-notices"), e));
    $("admission-form").addEventListener("submit", onSubmit);
  });
})();
