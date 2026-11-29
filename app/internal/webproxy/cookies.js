/* Linager: keeps the cookies that a page of a web resource reads and writes apart from the cookies of every other resource (internal/webproxy).
   All the resources are shown on addresses of the same host (127.0.0.1) and a browser does not tell the ports of a host apart, so a cookie
   that a page sets would be sent to, and read by, the pages of the other resources. The proxy gives the page its cookies with a prefix of
   this address; this script hides the prefix from the page: document.cookie shows the cookies of this resource only, without it, and a
   cookie the page writes gets it. The proxy passes on to the resource only the cookies that have the prefix. */
(function () {
  'use strict';
  var P = '__LGR_PREFIX__';
  var proto = Document.prototype;
  var desc = Object.getOwnPropertyDescriptor(proto, 'cookie');
  if (!desc && window.HTMLDocument) { proto = HTMLDocument.prototype; desc = Object.getOwnPropertyDescriptor(proto, 'cookie'); }
  if (!desc || !desc.get || !desc.set) return;
  Object.defineProperty(proto, 'cookie', {
    configurable: true,
    enumerable: desc.enumerable,
    get: function () {
      var raw = desc.get.call(this) || '';
      if (!raw) return '';
      return raw.split('; ').filter(function (c) { return c.indexOf(P) === 0; }).map(function (c) { return c.slice(P.length); }).join('; ');
    },
    set: function (v) {
      desc.set.call(this, P + String(v).replace(/^\s+/, ''));
    }
  });
  // the asynchronous interface reaches all the cookies of the host: a page that wants it gets the old way instead
  try { Object.defineProperty(window, 'cookieStore', { value: undefined, configurable: true }); } catch (e) { /* not there */ }
})();
