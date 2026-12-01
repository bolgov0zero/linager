import SwiftUI
import UIKit
import WebKit

/// The script that finds the login form of a page and fills it, the way the desktop application does (internal/webproxy/loginform.js): the password
/// field, the field of the login before it, and the button that signs in. It only offers two calls, `probe` and `fill`; it runs when the application asks
/// after a person chose a key, and keeps nothing. The value goes in as a person's typing would, so that the forms of Vue, React and Angular see it.
enum WebLogin {
    /// The scripts of a page: the one that finds the login form, and the one that scales the page before it is drawn.
    @MainActor
    static func install(on ucc: WKUserContentController, zoom: Double) {
        ucc.removeAllUserScripts()
        ucc.addUserScript(WKUserScript(source: source, injectionTime: .atDocumentEnd, forMainFrameOnly: true))
        ucc.addUserScript(WKUserScript(source: zoomScript(zoom), injectionTime: .atDocumentStart, forMainFrameOnly: true))
    }

    /// Sets the scale of the document that is open now.
    static func zoomNow(_ z: Double) -> String { "if (document.documentElement) document.documentElement.style.zoom = '\(zoomText(z))'" }

    /// Sets the scale of every document that opens next: at its start, and again when its markup has been read (a page may replace the style of its root).
    static func zoomScript(_ z: Double) -> String {
        "(function(){function a(){if(document.documentElement)document.documentElement.style.zoom='\(zoomText(z))'}a();document.addEventListener('DOMContentLoaded',a)})()"
    }

    /// A number for a script: a point, never a comma, whatever the language of the phone.
    static func zoomText(_ z: Double) -> String { String(format: "%.3f", locale: Locale(identifier: "en_US_POSIX"), z) }

    static let source = #"""
    (function () {
      'use strict';
      if (window.__lgr) return;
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
      function put(el, value) {
        el.focus();
        var set = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set;
        set.call(el, value);
        el.dispatchEvent(new Event('input', { bubbles: true }));
        el.dispatchEvent(new Event('change', { bubbles: true }));
      }
      window.__lgr = {
        probe: function () {
          var f = find();
          return f ? { found: true, user: !!f.user, pw: !!f.pw } : { found: false, user: false, pw: false };
        },
        fill: function (user, pass, submit) {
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
        }
      };
    })();
    """#
}

/// What the page has for a sign-in now.
struct WebForm: Equatable {
    var found = false
    var user = false
    var password = false
}

/// The steps of the scale of a page.
enum WebZoom {
    static let steps: [Double] = [0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3]

    static func next(_ v: Double, up: Bool) -> Double {
        if up { return steps.first { $0 > v + 0.001 } ?? v }
        return steps.last { $0 < v - 0.001 } ?? v
    }
}

/// What the screen of a resource shows about its page, and what it asks the page to do.
@MainActor
@Observable
final class WebPageState {
    var progress = 0.0
    var loading = false
    var reloadTick = 0
    /// The scale of the page (1 is 100 %), kept for each resource.
    var zoom = 1.0 {
        didSet {
            apply(animated: true)
            if let key = zoomKey { UserDefaults.standard.set(zoom, forKey: key) }
        }
    }

    weak var view: WKWebView?
    private var zoomKey: String?

    /// Scales the page by the CSS property `zoom` of its root, not by the zoom of the scroll view. The zoom of the scroll view is forgotten by WebKit
    /// whenever the view changes its size (a menu, a bar, the keyboard, a turn), and it scales nothing of a page that sizes itself by the width of
    /// the window; the property stays in the page, reflows it to the width of the screen (no sideways scroll) and scales what is in `vw` too.
    /// A page that comes up is scaled before it is drawn, by the script that is kept for the next documents (`WebLogin.install`).
    func apply(animated: Bool = false) {
        guard let v = view else { return }
        WebLogin.install(on: v.configuration.userContentController, zoom: zoom)
        v.evaluateJavaScript(WebLogin.zoomNow(zoom), completionHandler: nil)
    }

    func bind(resourceID: Int64) {
        zoomKey = nil
        let key = "web.zoom.\(resourceID)"
        let saved = UserDefaults.standard.double(forKey: key)
        zoom = saved > 0 ? saved : 1
        zoomKey = key
    }

    func probe() async -> WebForm {
        guard let v = view,
              let r = try? await v.callAsyncJavaScript("return window.__lgr ? window.__lgr.probe() : null", contentWorld: .page) as? [String: Any] else { return WebForm() }
        return WebForm(found: r["found"] as? Bool == true, user: r["user"] as? Bool == true, password: r["pw"] as? Bool == true)
    }

    /// Fills the form of the page; false when there is none to fill. The login and the password go as arguments, never as text of a script.
    func fill(user: String?, password: String?, submit: Bool) async -> Bool {
        guard let v = view else { return false }
        let args: [String: Any] = ["u": user ?? NSNull(), "p": password ?? NSNull(), "s": submit]
        let r = try? await v.callAsyncJavaScript("return window.__lgr ? window.__lgr.fill(u, p, s) : false", arguments: args, contentWorld: .page)
        return r as? Bool == true
    }
}
