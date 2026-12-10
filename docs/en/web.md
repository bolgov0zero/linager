# Resources (the intermediary)

Many web interfaces can only be reached from one device: Grafana on `127.0.0.1:3000`, Portainer, the page of a router of the office. The **intermediary** opens them from the application without opening anything on the network: the page goes through the Linager server and the agent of that device.

![Web resources](../screenshots/en/web.png)

## How it works

1. An administrator turns the intermediary **on** for a device (the settings of the device, the section **Intermediary**).
2. In the section **Resources** an administrator adds a **resource** of the kind **Web page**: a name, an icon (more than 90 of the Lucide set; the block of icons scrolls), the device the connection goes through and the address (`http://127.0.0.1:3000/`). Who may open a resource is chosen in the window of a user. The other kind, **TCP port**, is described [below](#tcp-port).
3. A person opens the resource: it gets a tab in the Console (the mode **Resources**). Under the tab is a route: *this computer → the device → the resource*. To the right of the resource is a badge with a key and a dot: **green for https, amber for https whose certificate is not checked, red for http** (with http everything, a password too, goes unencrypted from the device to the resource). The dashes move while it connects and while the page reloads; where the way is closed the line breaks (the device is offline, or the resource does not answer). The button at the right edge refreshes the page.

The address is opened **from the device itself**: `127.0.0.1` in the address is that device, not your computer.

## Who may do what

- **Administrators** add, change and remove resources, turn the intermediary on and off, and open every resource.
- **Operators** only open. Access is given **to each resource separately**, in one place: in Settings → Users, "Role and access" of an operator has the step "Resources" with the list of the resources, web and TCP, to tick. An operator has no section "Resources": what is given is opened in the Console, in the mode "Resources". The access to a device does not give the access to its resources, and the access to a resource does not need the access to its device. A resource given to nobody is seen by administrators only.
- **Auditors** have none.
- Every opening and every change is in the audit journal (`web.open`, `web.close`, `web.create`, `web.update`, `web.delete`, `server.proxy`).

## TCP port

A port of the device, or of **any host the device can reach**, is opened on your computer, and you connect with your own program: a database, SSH, VNC, a printer, a camera of the office network.

```
your program → 127.0.0.1:15432 → Linager server → agent of the device → host:port
```

- **The resource:** the kind **TCP port**, a name, an icon, the intermediary device, **where to connect** (host and port as the device sees them: `127.0.0.1` is the device itself) and the **port on this computer** (empty: any free one; a busy one is replaced, and the tab says so).
- **The tab** in the Console (the mode "Resources"): the way of the connection with its animation, the address to copy, connections now and in total, bytes and speed both ways, a graph of a minute, the list of connections. States: waiting, data going, the device offline, the target not answering.
- **Closing:** "Close the tunnel" or the cross of the tab (with open connections the application asks first). The port also closes with the application, and by itself after an hour without a single connection. A revoked access or an ended sign-in cuts the connections.
- **Where it works:** only the desktop application opens the port (macOS, Windows, Linux); iPhone and Android do not show TCP resources. The agent may be on Linux, Windows or macOS.
- **Limits:** TCP only, no UDP; protocols that open further connections (passive FTP) do not work; a camera over RTSP needs the "over TCP" mode in the player; up to 40 connections per resource; the data goes through the common channel of the agent, so it is a tool for administration, not a fast way to move large amounts.
- **Security:** the port listens on `127.0.0.1` only, but while the tunnel is open any program of this computer may connect to it. The tunnel encrypts nothing from the device to the target. The list of allowed addresses of the device applies. The audit journal has the opening and, at closing, the duration, the number of connections and the bytes.
- **Availability:** the agent only opens a connection to the port. An old agent cannot check a port (the tunnel through it works): update it.

## The certificate of an https resource

For an `https://` address the administrator chooses in the dialog of the resource how its certificate is judged:

- **Pin the certificate (the default for a new resource).** Only the certificate with the accepted fingerprint (SHA-256) gets requests. The button **Check** shows the certificate that the agent reads from the address now (to whom and by whom it is issued, until when, the fingerprint); it is pinned when you save. If you do not press it, the fingerprint that the agent reads is pinned at saving. A self-signed certificate of an internal device is the usual case. When the certificate is renewed on purpose, press **Check** again and save: the new fingerprint is accepted. Until then the page is not opened, nothing is sent, and the tab says that the certificate is not the accepted one (the check of the resource shows `cert_changed`).
- **Verify against trusted authorities.** For a certificate of a public authority (Let's Encrypt and the like): it must be valid for the name in the address. A self-signed one does not pass (`cert_untrusted`). A renewal needs nothing from you.
- **Do not check (unsafe).** What every https resource did before the choice existed, so none of them stopped working when it was added: the saved resources keep this mode until an administrator changes it. Whoever stands on the way from the agent to the resource sees what goes through it, passwords and cookies included. The badge of the route is amber. Choose it only for a network you trust.

The check (every minute) and the opening judge the certificate in the same way: the agent for the check, the application for the page. The choice and the fingerprint are in the audit journal (`web.create`, `web.update`).

**The card of the certificate.** A click on the key in the route of the tab (next to the globe of the resource) opens a card: how the certificate is judged, to whom and by whom it was issued, until when it is valid, the fingerprint (it can be copied) and the verdict: whether the fingerprint is the pinned one, whether the certificate is valid for the name. The agent of the intermediary device reads the certificate again every time the card is opened: this is the connection of the device to the resource, not of your application. For an `http://` address the card says that the connection is not encrypted.

## Folders

A web resource stands in the folder of the device it is opened through until it is given one of its own: the field **Folder** in the window of the resource (by default "Same as the device it is opened through"), or Settings → Folders, where the resources lie in the tree next to the devices (a "web" mark on the ones that follow their device), are dragged with the mouse or moved with the item "Move" of the menu, and "Same as the device it is opened through" puts a resource back. A folder only orders the list: **the access is given to the resource itself**, even when an operator was given the folder it lies in. When a folder is deleted, its resources go to its parent. A move is written to the audit log (`web.move`).

## The list of the allowed addresses (optional)

By default the intermediary works **without any list**: a resource may have any address the device can reach. An administrator may limit it (the settings of the device, **Limit the addresses**): one entry per line, `host:port`, `host` (any port), an address, or a network like `10.0.0.0/24`. The agent refuses what is not in the list, in the check and in the tunnel (**The agent refused the address**). A host name is resolved once and the connection goes to the address that was checked.

## Availability

The Linager server asks the agent to make a **GET** to the address of every resource once a minute, when the section is opened, when a resource is opened, and with the button **Check**. An answer 2xx or 3xx is *Available*, any other code is shown as it is (*Answers with an error*, for example `503 Service Unavailable`), no connection is *No answer* (`connection refused`, `timeout`). When the device is offline or the intermediary is off, nothing can be checked. Only the last result is kept. The dialog of a resource has a **Check** button for an address that is not saved yet.

## Favorites

A resource can be marked **Favorite** in the menu of its row in the Console (right click). The Favorites mode lists the marked ones with the records of the other modes. The marks belong to the user and are kept on the server.

## The login form and the key

The **key** button is always at the right edge of the route. It opens a panel under itself: on the left the keys of the open vault (the types *Web*, *Any* and *RDP*; this resource's first, then those of its device, its folder and for all, as in the panel of the Assistant; make the key with the type **Web** in the Keys), on the right the card of the chosen one. The card has the login and the password, each with a **copy** button (the password is hidden, the eye shows it), the note, and the buttons **Login only**, **Password only** and **Sign in** (login, Tab, password, Enter) that fill the form of the page. When the page has no form, these three are off and copying still works: the login and the password can be pasted by hand. What was copied is taken out of the clipboard after 30 seconds (the button counts down); if the clipboard already holds another text by then, it is left alone. With the vault closed, the same window of unlocking as in the other lists of keys is under the button; the button "Close" at the foot of the list closes the vault (it does not close one with unsaved changes). The page is inspected on every load and while it changes, so a form that appears later (after the session ends) is found too. Nothing is bound to a record: every user fills the form with a key from their own vault, and nothing about the form or the key is stored on the server. Two-step logins are filled in two steps (the login, then the password); captcha and two-factor codes are not handled.

## Zoom

Next to **Refresh**: **−**, **Fit to width**, the scale (a click returns **100%**) and **+**, from 50% to 200%. The scale is kept for each resource. **Fit to width** is **on by default**: a page that scrolls sideways is made smaller until it does not (down to 25%), whenever it says so; choosing a scale by hand (**−**, **+**, **100%**) turns it off, the button turns it on again and fits the page at once (a page that already fits goes back to 100%). The button **Open in the browser** opens the same page in the browser of the system (it works while the tab is open): for a page that does not work in a frame.

## Limits and notes

- The intermediary works on **Linux and Windows** devices (the agent module `proxy`; on by default in `agent.yaml`; on Windows it came in 1.5.3, so the agent must be updated: an older agent has no such module, and the settings say to update it). The connections of a resource start at the computer of the agent, so `127.0.0.1` in the address is that very Windows computer.
- The page is shown in a frame behind a small proxy on a local address of the application. The proxy puts the right `Host` on the requests, turns the redirects of the resource back, keeps the cookies of the resource itself (the page does not see the ones marked HttpOnly; a cookie that scripts may read is given to the page too, because the pages of old devices read their own cookies, and such cookies are shared by the resources of the application, as all cookies of one host are) and takes off `X-Frame-Options` and `frame-ancestors`, so the page can be shown in the tab. It changes nothing in the pages except one thing: it puts a small script into HTML pages that finds the login form (see above). The address of a resource is not reachable by anyone else: it needs a secret that only the frame has.
- The cookies of a page: all resources are shown on addresses of the same host (`127.0.0.1`) and a browser does not tell its ports apart, so the proxy keeps them apart itself. A cookie that the page may read gets a prefix of its resource (a script in the page sees it without the prefix), and the resource gets only the cookies with its own prefix. The cookies that the page may not read (`HttpOnly`) never reach it. A page that uses the asynchronous `cookieStore` gets the old `document.cookie` instead.
- Another page cannot use the open address of a resource: a request that does not come from the page itself or from the application (a form or a script of another resource that is open, which the browser would send together with the cookie) is refused.
- The button **Refresh** loads the last page that was opened in the frame (a page of a single-page application starts from its start address).
- A link of a page of a resource "in a new tab" (`target="_blank"`, Ctrl/Cmd or the middle click, a GET form with such a target, `window.open` after a click) opens **a new tab of the Console of the same resource** with that page; a link to another site goes to the browser of the system. One proxy serves all the tabs of a resource and stops with the last one; "Refresh" reloads the page the tab is on. A window that a page opens and then talks to through `opener` (print popups, OAuth) does not work this way.
- A resource that sends http to https (or to another port) of the same host: the tunnel goes to the address that was saved and cannot follow, so instead of a redirect that would go round forever the intermediary shows a page with the right address. Put it into the resource (the pencil in the route).
- A page with an HTTP sign-in (Basic or Digest): the window of the browser for a name and a password may not appear in a frame, so the intermediary shows its own form ("Sign-in needed"); the name and the password are kept only in the memory of the opened resource and go to the resource with every request while the tab is open. The form can be filled with a key like any other login form (the key button in the route strip). Basic and Digest are supported (MD5, SHA-256, qop auth; the intermediary signs the Digest requests and signs again when the nonce has run out); NTLM and Negotiate (Kerberos) are not.
- Not yet: the iPhone application.
