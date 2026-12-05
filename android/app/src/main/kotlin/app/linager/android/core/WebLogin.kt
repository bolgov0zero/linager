package app.linager.android.core

import kotlinx.serialization.json.JsonPrimitive

/**
 * The script that finds the login form of a page and fills it, the way the desktop application does (internal/webproxy/loginform.js, ported as
 * ios/App/Web/WebLogin.swift): the password field, the field of the login before it, and the button that signs in. It runs only when a person
 * has chosen a key, leaves nothing in the page, and the value goes in as typing would, so that the forms of Vue, React and Angular see it.
 */
object WebLogin {
    private const val FIND = """
function visible(el) {
  if (!el || el.disabled) return false;
  var r = el.getBoundingClientRect();
  if (!(r.width > 0 && r.height > 0)) return false;
  var cs = window.getComputedStyle(el);
  return cs.visibility !== 'hidden' && cs.display !== 'none';
}
function all(root, sel) { return Array.prototype.slice.call(root.querySelectorAll(sel)); }
var after = Node.DOCUMENT_POSITION_FOLLOWING;
function find() {
  var pw = all(document, 'input[type=password]').filter(visible)[0] || null;
  var root = pw ? (pw.form || document) : document;
  var texts = all(root, 'input').filter(function (i) {
    return visible(i) && /^(text|email|tel|)$/i.test(i.getAttribute('type') || '') && (!pw || !!(i.compareDocumentPosition(pw) & after));
  });
  var named = texts.filter(function (i) { return /user|login|email|account|name/i.test((i.name || '') + ' ' + (i.id || '') + ' ' + (i.autocomplete || '')); });
  var pool = named.length ? named : texts;
  // with a password field the login is the nearest field before it; a login that comes alone (a form of two steps) is the first one
  var user = pw ? (pool.slice(-1)[0] || null) : (pool[0] || null);
  if (!pw && !user) return null;
  var anchor = pw || user, btn = null;
  if (anchor.form) {
    btn = all(anchor.form, 'button[type=submit],input[type=submit]').filter(visible)[0] || all(anchor.form, 'button').filter(visible)[0] || null;
  }
  if (!btn) {
    btn = all(document, 'button,input[type=submit],input[type=button]').filter(function (b) { return visible(b) && !!(anchor.compareDocumentPosition(b) & after); })[0] || null;
  }
  return { pw: pw, user: user, btn: btn };
}
"""

    private const val FILL = """
function put(el, value) {
  el.focus();
  var set = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set;
  set.call(el, value);
  el.dispatchEvent(new Event('input', { bubbles: true }));
  el.dispatchEvent(new Event('change', { bubbles: true }));
}
var f = find();
if (!f) return false;
var did = false;
if (typeof user === 'string' && f.user) { put(f.user, user); did = true; }
if (typeof pass === 'string' && f.pw) { put(f.pw, pass); did = true; }
if (submit && did) {
  setTimeout(function () {
    if (f.btn) f.btn.click();
    else if (f.pw && f.pw.form && f.pw.form.requestSubmit) f.pw.form.requestSubmit();
    else if (f.pw) f.pw.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 13, bubbles: true }));
  }, 150);
}
return did;
"""

    /** What the page has for a sign-in now: the answer is JSON with `found`, `user` and `pw`. */
    val probe = "(function(){'use strict';$FIND var f=find();return f?{found:true,user:!!f.user,pw:!!f.pw}:{found:false,user:false,pw:false};})()"

    /** Fills the form; the answer says whether there was one. The values are written as literals of a script, escaped whole. */
    fun fill(user: String?, password: String?, submit: Boolean): String {
        fun literal(v: String?) = if (v == null) "null" else JsonPrimitive(v).toString().replace("\u2028", "\\u2028").replace("\u2029", "\\u2029")
        return "(function(user,pass,submit){'use strict';$FIND$FILL})(${literal(user)},${literal(password)},$submit)"
    }
}

/** What the page has for a sign-in. */
data class WebForm(val found: Boolean = false, val user: Boolean = false, val password: Boolean = false)
