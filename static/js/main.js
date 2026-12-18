/* Building the Science of AI Evaluation — page interactivity. No build step; plain ES2017. */
(function () {
  "use strict";

  var $ = function (sel, root) { return (root || document).querySelector(sel); };
  var $$ = function (sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); };
  var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  /* Header: solid background once the page scrolls; back-to-top button. */
  var header = $("#header");
  var toTop = $("#scroll-top");
  function onScroll() {
    var y = window.scrollY;
    if (header) header.classList.toggle("scrolled", y > 40);
    if (toTop) toTop.classList.toggle("active", y > 400);
  }
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  var offcanvasEl = $("#nav-offcanvas");

  /* In-page links: scroll the window to the target ourselves. This honors
     the fixed-header offset (scroll-padding-top) and works even where the
     browser would resolve "#id" against another URL (e.g. embedded previews). */
  document.addEventListener("click", function (e) {
    var a = e.target.closest && e.target.closest('a[href^="#"]');
    if (!a || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var id = decodeURIComponent(a.getAttribute("href").slice(1));
    var target = id ? document.getElementById(id) : null;
    if (!target) return;
    e.preventDefault();
    var go = function () {
      target.scrollIntoView({ behavior: reduceMotion ? "auto" : "smooth", block: "start" });
      try { history.replaceState(null, "", "#" + id); } catch (err) { /* sandboxed frames */ }
    };
    // If the mobile menu is open, close it first and scroll once it has
    // released the page (Bootstrap locks body scrolling while it is open).
    var open = offcanvasEl && offcanvasEl.classList.contains("show") && window.bootstrap && bootstrap.Offcanvas.getInstance(offcanvasEl);
    if (open) {
      offcanvasEl.addEventListener("hidden.bs.offcanvas", go, { once: true });
      open.hide();
    } else {
      go();
    }
  });

  /* Countdown to the next deadline. The build picks the target; if the page
     is served long after a build, advance to the next future date here. */
  var card = $("[data-countdown]");
  if (card) {
    var units = {};
    $$("[data-unit]", card).forEach(function (el) { units[el.dataset.unit] = el; });
    var target = new Date(card.dataset.countdown).getTime();
    var pad = function (n) { return String(n).padStart(2, "0"); };
    var timer;
    var tick = function () {
      var ms = target - Date.now();
      if (ms <= 0) {
        var next = $$("[data-deadline]").map(function (el) { return new Date(el.dataset.deadline).getTime(); })
          .filter(function (t) { return t > Date.now(); })[0];
        if (next) { target = next; return tick(); }
        clearInterval(timer);
        ms = 0;
      }
      var s = Math.floor(ms / 1000);
      units.days.textContent = Math.floor(s / 86400);
      units.hours.textContent = pad(Math.floor(s / 3600) % 24);
      units.minutes.textContent = pad(Math.floor(s / 60) % 60);
      units.seconds.textContent = pad(s % 60);
    };
    tick();
    timer = setInterval(tick, 1000);
  }

  /* Mark deadlines that passed since the last build. */
  $$("[data-deadline]").forEach(function (el) {
    if (new Date(el.dataset.deadline).getTime() < Date.now()) el.classList.add("is-past");
  });

  /* Accepted papers: text search + tag filter. */
  var paperAnchor = window.location.hash.slice(1);
  if (paperAnchor) {
    var linkedPaper = document.getElementById(decodeURIComponent(paperAnchor));
    var linkedAbstract = linkedPaper && $("details", linkedPaper);
    if (linkedAbstract) {
      linkedAbstract.open = true;
      window.requestAnimationFrame(function () {
        linkedPaper.scrollIntoView({ block: "start" });
      });
    }
  }

  var list = $("#paper-list");
  if (list) {
    var papers = $$(".paper", list);
    var search = $("#paper-search");
    var empty = $("#paper-empty");
    var activeTag = "";
    var apply = function () {
      var q = (search.value || "").trim().toLowerCase();
      var shown = 0;
      papers.forEach(function (p) {
        var tags = (p.dataset.tags || "").split("|");
        var ok = (!q || p.textContent.toLowerCase().indexOf(q) !== -1) && (!activeTag || tags.indexOf(activeTag) !== -1);
        p.classList.toggle("is-hidden", !ok);
        if (ok) shown++;
      });
      if (empty) empty.classList.toggle("d-none", shown > 0);
    };
    search.addEventListener("input", apply);
    $$(".tag-chip").forEach(function (chip) {
      chip.addEventListener("click", function () {
        $$(".tag-chip").forEach(function (c) { c.classList.toggle("active", c === chip); });
        activeTag = chip.dataset.tag;
        apply();
      });
    });
  }
})();
