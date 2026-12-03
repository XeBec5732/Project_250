/**
 * charts.js — tiny dependency-free SVG charts (bar, grouped bar, line, donut).
 * Used by the homepage, student portal and teacher portal.
 */
(function () {
  "use strict";
  const NS = "http://www.w3.org/2000/svg";
  const PALETTE = ["#1f3a63", "#b58a3c", "#8e1f2f", "#3f7d5c", "#6b5ca5"];
  const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const fmt = (v) => (Math.round(v * 100) / 100).toString();

  function niceMax(v) {
    if (v <= 0) return 1;
    const p = Math.pow(10, Math.floor(Math.log10(v)));
    const n = v / p;
    return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * p;
  }

  function frame(w, h, label) {
    return '<svg xmlns="' + NS + '" viewBox="0 0 ' + w + " " + h + '" role="img" aria-label="' + esc(label) + '" class="chart-svg" preserveAspectRatio="xMidYMid meet">';
  }

  function legend(series) {
    if (series.length < 2) return "";
    return '<div class="chart-legend">' + series.map((s, i) =>
      '<span><i style="background:' + (s.color || PALETTE[i % PALETTE.length]) + '"></i>' + esc(s.name) + "</span>").join("") + "</div>";
  }

  /**
   * bars(el, { labels: [...], series: [{name, values, color}], max, height, label, unit })
   */
  function bars(el, o) {
    const series = o.series;
    const W = o.width || 640, H = o.height || 280, L = 40, R = 10, T = 18, B = 46;
    const max = o.max || niceMax(Math.max(1, ...series.flatMap((s) => s.values)));
    const n = o.labels.length;
    const band = (W - L - R) / Math.max(1, n);
    const gap = band * 0.22;
    const bw = (band - gap) / series.length;
    let svg = frame(W, H, o.label || "Bar chart");
    for (let g = 0; g <= 4; g++) {
      const v = (max / 4) * g;
      const y = T + (H - T - B) * (1 - v / max);
      svg += '<line x1="' + L + '" x2="' + (W - R) + '" y1="' + y + '" y2="' + y + '" class="chart-grid"/>' +
        '<text x="' + (L - 6) + '" y="' + (y + 4) + '" class="chart-axis" text-anchor="end">' + fmt(v) + "</text>";
    }
    o.labels.forEach((lab, i) => {
      const x0 = L + i * band + gap / 2;
      series.forEach((s, si) => {
        const v = s.values[i] ?? 0;
        const h = (H - T - B) * Math.min(1, v / max);
        const x = x0 + si * bw, y = H - B - h;
        const color = (s.colors && s.colors[i]) || s.color || PALETTE[si % PALETTE.length];
        svg += '<rect class="chart-bar" x="' + x.toFixed(1) + '" y="' + y.toFixed(1) + '" width="' + Math.max(2, bw - 3).toFixed(1) +
          '" height="' + h.toFixed(1) + '" rx="3" fill="' + color + '" style="--d:' + (i * 40) + 'ms"><title>' + esc(lab) + " — " + esc(s.name) + ": " + fmt(v) + (o.unit || "") + "</title></rect>";
        if (o.showValues && series.length === 1) {
          svg += '<text x="' + (x + (bw - 3) / 2).toFixed(1) + '" y="' + (y - 5).toFixed(1) + '" text-anchor="middle" class="chart-value">' + fmt(v) + "</text>";
        }
      });
      const lx = L + i * band + band / 2;
      const short = String(lab).length > 10 && n > 6 ? String(lab).slice(0, 8) + "…" : lab;
      svg += '<text x="' + lx.toFixed(1) + '" y="' + (H - B + 18) + '" text-anchor="middle" class="chart-axis">' + esc(short) + "</text>";
    });
    svg += "</svg>";
    el.innerHTML = svg + legend(series);
  }

  /** line(el, { labels, values, min, max, label, unit }) */
  function line(el, o) {
    const W = o.width || 640, H = o.height || 240, L = 40, R = 20, T = 20, B = 46;
    const min = o.min ?? 0, max = o.max ?? niceMax(Math.max(...o.values));
    const n = o.values.length;
    const x = (i) => L + (n === 1 ? (W - L - R) / 2 : (i * (W - L - R)) / (n - 1));
    const y = (v) => T + (H - T - B) * (1 - (v - min) / (max - min || 1));
    let svg = frame(W, H, o.label || "Line chart");
    for (let g = 0; g <= 4; g++) {
      const v = min + ((max - min) / 4) * g;
      svg += '<line x1="' + L + '" x2="' + (W - R) + '" y1="' + y(v) + '" y2="' + y(v) + '" class="chart-grid"/>' +
        '<text x="' + (L - 6) + '" y="' + (y(v) + 4) + '" class="chart-axis" text-anchor="end">' + fmt(v) + "</text>";
    }
    const pts = o.values.map((v, i) => x(i).toFixed(1) + "," + y(v).toFixed(1)).join(" ");
    svg += '<polygon points="' + x(0) + "," + (H - B) + " " + pts + " " + x(n - 1) + "," + (H - B) + '" class="chart-area"/>';
    svg += '<polyline points="' + pts + '" class="chart-line"/>';
    o.values.forEach((v, i) => {
      svg += '<circle cx="' + x(i).toFixed(1) + '" cy="' + y(v).toFixed(1) + '" r="5" class="chart-dot"><title>' + esc(o.labels[i]) + ": " + fmt(v) + (o.unit || "") + "</title></circle>" +
        '<text x="' + x(i).toFixed(1) + '" y="' + (y(v) - 10).toFixed(1) + '" text-anchor="middle" class="chart-value">' + fmt(v) + "</text>" +
        '<text x="' + x(i).toFixed(1) + '" y="' + (H - B + 18) + '" text-anchor="middle" class="chart-axis">' + esc(o.labels[i]) + "</text>";
    });
    el.innerHTML = svg + "</svg>";
  }

  /** donut(el, { value, max, label, sub, color }) */
  function donut(el, o) {
    const r = 52, c = 2 * Math.PI * r;
    const pct = Math.max(0, Math.min(1, o.value / (o.max || 1)));
    el.innerHTML = frame(140, 140, o.label || "Progress") +
      '<circle cx="70" cy="70" r="' + r + '" class="donut-track"/>' +
      '<circle cx="70" cy="70" r="' + r + '" class="donut-value" stroke="' + (o.color || PALETTE[0]) + '" stroke-dasharray="' + (c * pct).toFixed(1) + " " + c.toFixed(1) + '" transform="rotate(-90 70 70)"/>' +
      '<text x="70" y="70" text-anchor="middle" class="donut-num">' + esc(o.text ?? fmt(o.value)) + "</text>" +
      '<text x="70" y="92" text-anchor="middle" class="donut-sub">' + esc(o.sub || "") + "</text></svg>";
  }

  /** Animated count-up for any element with data-count. */
  function countUp(el, target, ms) {
    const start = performance.now();
    const dur = ms || 900;
    const step = (t) => {
      const p = Math.min(1, (t - start) / dur);
      el.textContent = Math.round(target * (1 - Math.pow(1 - p, 3))).toLocaleString("en-US");
      if (p < 1) requestAnimationFrame(step);
    };
    if (window.matchMedia && matchMedia("(prefers-reduced-motion: reduce)").matches) { el.textContent = target.toLocaleString("en-US"); return; }
    requestAnimationFrame(step);
  }

  window.SJChart = { bars, line, donut, countUp, PALETTE };
})();
