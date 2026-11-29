/* Linager: finds the form of a login on a page of a web resource and fills it when the application asks (internal/webproxy).
   It runs only in the frame that sits right under the application; it says only whether a form is there, and it fills when the
   application, its parent, sends the login and the password after a person has chosen a key. Nothing is kept. */
(function () {
  'use strict';
  if (window.__linagerLogin || window.parent === window || window.top !== window.parent) return;
  window.__linagerLogin = true;

  function visible(el) {
    if (!el || el.disabled) return false;
    var r = el.getBoundingClientRect();
    if (!(r.width > 0 && r.height > 0)) return false;
    var cs = window.getComputedStyle(el);
    return cs.visibility !== 'hidden' && cs.display !== 'none';
  }
  function all(root, sel) { return Array.prototype.slice.call(root.querySelectorAll(sel)); }
  var after = Node.DOCUMENT_POSITION_FOLLOWING;

  // the password field, the field of the login before it, and the button that signs in
  function find() {
    var pw = all(document, 'input[type=password]').filter(visible)[0];
    if (!pw) return null;
    var root = pw.form || document;
    var texts = all(root, 'input').filter(function (i) {
      return visible(i) && /^(text|email|tel|)$/i.test(i.getAttribute('type') || '') && !!(i.compareDocumentPosition(pw) & after);
    });
    var named = texts.filter(function (i) { return /user|login|email|account|name/i.test((i.name || '') + ' ' + (i.id || '') + ' ' + (i.autocomplete || '')); });
    var user = (named.length ? named : texts).slice(-1)[0] || null;
    var btn = null;
    if (pw.form) {
      btn = all(pw.form, 'button[type=submit],input[type=submit]').filter(visible)[0] || all(pw.form, 'button').filter(visible)[0] || null;
    }
    if (!btn) {
      btn = all(document, 'button,input[type=submit],input[type=button]').filter(function (b) { return visible(b) && !!(pw.compareDocumentPosition(b) & after); })[0] || null;
    }
    return { pw: pw, user: user, btn: btn };
  }

  var last = '';
  function report() {
    var f = find();
    var de = document.documentElement;
    // the width the page needs and the width it has: when the first is bigger the page scrolls sideways (the button "fit to width")
    var sw = Math.max(de.scrollWidth, document.body ? document.body.scrollWidth : 0), cw = de.clientWidth;
    var path = location.pathname + location.search; // the page the frame is on: the button "Refresh" of a tab reloads this one
    var sig = (f ? 'y' + (f.user ? 1 : 0) + (f.btn ? 1 : 0) : 'n') + ':' + sw + 'x' + cw + ':' + path;
    if (sig === last) return;
    last = sig;
    window.parent.postMessage({ lgr: 'form', found: !!f, user: !!(f && f.user), submit: !!(f && f.btn), sw: sw, cw: cw, path: path }, '*');
  }
  // A link that asks for a new tab (target="_blank", Ctrl/Cmd or the middle button, a GET form with such a target, window.open after a
  // click) is not opened here: a window of its own would have no way to the resource. The application opens it in a tab of its own, or in
  // the browser of the system when it leads to another site. Only what a person did by a click counts.
  function ask(href) {
    var u;
    try { u = new URL(href, document.baseURI); } catch (e) { return false; }
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return false;
    u.hash = '';
    window.parent.postMessage({ lgr: 'open', url: u.href }, '*');
    return true;
  }
  function newTabClick(ev) {
    if (ev.defaultPrevented || ev.button > 1) return;
    var a = ev.target && ev.target.closest ? ev.target.closest('a[href]') : null;
    if (!a || a.hasAttribute('download')) return;
    var blank = (a.getAttribute('target') || '').toLowerCase() === '_blank';
    var modified = ev.ctrlKey || ev.metaKey || ev.button === 1;
    if ((blank || modified) && ask(a.href)) ev.preventDefault();
  }
  document.addEventListener('click', newTabClick, true);
  document.addEventListener('auxclick', newTabClick, true);
  document.addEventListener('submit', function (ev) {
    var f = ev.target;
    if (ev.defaultPrevented || !f || (f.target || '').toLowerCase() !== '_blank' || (f.method || 'get').toLowerCase() !== 'get') return;
    var q = new URLSearchParams(new FormData(f)).toString();
    var u = new URL(f.action || document.baseURI, document.baseURI);
    u.search = q;
    if (ask(u.href)) ev.preventDefault();
  }, true);
  var nativeOpen = window.open;
  window.open = function (href) {
    if (href && String(href) !== 'about:blank' && navigator.userActivation && navigator.userActivation.isActive && ask(String(href))) return null;
    return nativeOpen.apply(window, arguments);
  };

  var timer = 0;
  function soon() { if (!timer) timer = setTimeout(function () { timer = 0; report(); }, 250); }
  new MutationObserver(soon).observe(document.documentElement, { childList: true, subtree: true, attributes: true });
  window.addEventListener('load', soon);
  window.addEventListener('resize', soon); // the scale of the tab changes the width of the page
  setInterval(report, 2000);
  report();

  // the value goes in as a person's typing would, so that the forms of Vue, React and Angular see it
  function put(el, value) {
    el.focus();
    var set = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set;
    set.call(el, value);
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
  }
  window.addEventListener('message', function (ev) {
    var m = ev.data;
    if (ev.source !== window.parent || !m) return;
    if (m.lgr === 'measure') { last = ''; report(); return; } // the application wants the size now, whatever was said before
    if (m.lgr !== 'fill') return;
    var f = find();
    if (!f) return;
    if (typeof m.user === 'string' && f.user) put(f.user, m.user);
    if (typeof m.pass === 'string') put(f.pw, m.pass);
    if (m.submit) {
      setTimeout(function () {
        if (f.btn) f.btn.click();
        else if (f.pw.form && f.pw.form.requestSubmit) f.pw.form.requestSubmit();
        else f.pw.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 13, bubbles: true }));
      }, 150);
    }
  });
})();
