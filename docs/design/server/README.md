# Mockups: Settings → Server (health of the server itself)

- `desktop.html`: the desktop application. Open it with a state (`#ok`, `#warn`, `#crit`) and a theme (`/dark`, `/light`), for example `desktop.html#warn/light`; a third part (0 to 1) puts the pointer on the charts: `desktop.html#warn/dark/0.7`. The charts use the markup of the metrics charts of the server page (marker and tooltip).
- `ios.html`: the iPhone application (three phones: normal, warnings, a problem on the «База» tab; tabs and period are live).

The numbers are made up. Both pages are built from `*.template.html` by `python3 docs/design/server/build.py` (the font, the icons and the styles of the application come from the repository, so a page opens anywhere). Not implemented: there is no code behind them yet.
