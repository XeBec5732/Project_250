/**
 * api.js — thin wrapper around fetch() for the Go REST API.
 * All requests are same-origin; the session cookie is HttpOnly so JavaScript
 * never sees it. The X-Requested-With header is required by the backend for
 * state-changing admin requests (CSRF protection).
 */
(function () {
  "use strict";

  const BASE = (window.SJ_API_BASE || "") + "/api";

  class ApiError extends Error {
    constructor(message, status, fields) {
      super(message);
      this.status = status;
      this.fields = fields || {};
    }
  }

  function buildQuery(params) {
    if (!params) return "";
    const q = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== "") q.set(k, v);
    });
    const s = q.toString();
    return s ? "?" + s : "";
  }

  async function request(method, path, body, isForm) {
    const headers = { "X-Requested-With": "fetch", Accept: "application/json" };
    const opts = { method, headers, credentials: "same-origin" };
    if (body !== undefined) {
      if (isForm) {
        opts.body = body; // browser sets multipart boundary
      } else {
        headers["Content-Type"] = "application/json";
        opts.body = JSON.stringify(body);
      }
    }
    let res;
    try {
      res = await fetch(BASE + path, opts);
    } catch (e) {
      throw new ApiError("Cannot reach the server. Check your connection.", 0);
    }
    if (res.status === 204) return null;
    let data = null;
    const text = await res.text();
    if (text) {
      try { data = JSON.parse(text); } catch (e) { data = { error: text }; }
    }
    if (!res.ok) {
      throw new ApiError((data && data.error) || "Request failed (" + res.status + ")", res.status, data && data.fields);
    }
    return data;
  }

  window.API = {
    ApiError,
    get: (path, params) => request("GET", path + buildQuery(params)),
    post: (path, body) => request("POST", path, body),
    put: (path, body) => request("PUT", path, body),
    patch: (path, body) => request("PATCH", path, body),
    del: (path) => request("DELETE", path),
    upload(file, kind, path) {
      const fd = new FormData();
      fd.append("file", file);
      if (kind) fd.append("kind", kind);
      return request("POST", path || "/admin/uploads", fd, true);
    },
  };
})();
