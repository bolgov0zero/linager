#!/usr/bin/env python3
"""Builds the artboards of the mockup "Files window in the manner of the Windows Explorer" (Design canvas: *.dc.html + canvas.json): the
Windows 11 variant, one panel with the tree and two panels without it, in the two themes, all clickable (the logic is interactive.js).
Usage: python3 build.py OUTDIR  (writes OUTDIR/project/...). The palette is the one of the application (Milk and Graphite), the icons
are the ones of docs/design/icons/icons.json."""
import json, os, re, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', 'icons', 'icons.json'))
ICONS = json.load(open(ROOT))['icons']

def ic(name, size=14, cls='', extra=''):
    body = ICONS[name]
    c = f' class="{cls}"' if cls else ''
    return (f'<svg{c} width="{size}" height="{size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" '
            f'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="flex:none{extra}">{body}</svg>')

def expand(s):
    return re.sub(r'@@([a-z0-9-]+)(?::(\d+))?(?::([a-z-]*))?@@', lambda m: ic(m.group(1), int(m.group(2) or 14), m.group(3) or ''), s)

LIGHT = ('--bg:#f9f8f5;--bg2:#f2f1ec;--surface:#fff;--hover:rgba(36,35,31,.06);--border:#e6e3da;--border-h:#d8d4c8;--border-hh:#bab6aa;'
         '--text:#24231f;--text2:#5b5951;--text3:#6f6c63;--accent:#2f6fed;--accent-fg:#fff;--accent-t:#1d4fd8;--accent-soft:rgba(47,111,237,.13);'
         '--frame:#9d998d;--warn:#c9800a;--crit-t:#b42b29;--ok:#139a64;--input-bg:#fff;--th-bg:#f4f2ec;--panel-bg:#fcfbf8;--win-h-bg:#f2f1ec;--track:#eae7de')
DARK = ('--bg:#1e2024;--bg2:#1a1c20;--surface:#24262b;--hover:rgba(255,255,255,.06);--border:#2b2d32;--border-h:#363940;--border-hh:#454951;'
        '--text:#eceae8;--text2:#b2b2af;--text3:#8e9198;--accent:#6f9cff;--accent-fg:#0e1730;--accent-t:#6fa8ff;--accent-soft:rgba(111,156,255,.18);'
        '--frame:#767b85;--warn:#f0a93b;--crit-t:#f78785;--ok:#34c98b;--input-bg:#191b1f;--th-bg:rgba(255,255,255,.02);--panel-bg:#191b1f;--win-h-bg:#1a1c20;--track:#2a2c31')

# the common rules of the boards (classes; the colours come from the variables of the root)
CSS = '''
.w{display:flex;flex-direction:column;overflow:hidden;background:var(--bg);color:var(--text);font:400 13px/1.4 Ubuntu,system-ui,sans-serif;border:1px solid var(--border-hh)}
.w *{box-sizing:border-box}:where(.w button){font:inherit;color:inherit;background:none;border:0;padding:0;cursor:default}
.cap{height:32px;flex:none;display:flex;align-items:center;gap:8px;padding-left:12px;background:var(--win-h-bg);font-size:12px;color:var(--text2)}.cap .t{flex:1}.cap .cbtn{width:46px;height:32px;display:grid;place-items:center;color:var(--text2)}
.cmd{height:44px;flex:none;display:flex;align-items:center;gap:2px;padding:0 8px;background:var(--surface);border-bottom:1px solid var(--border)}
.cb{flex:none;display:flex;align-items:center;gap:8px;height:32px;padding:0 12px;border-radius:6px;font-size:12.5px;white-space:nowrap}.cb.i{width:34px;padding:0;justify-content:center}.cb.on{background:var(--accent-soft);color:var(--accent-t)}.cb.dis{color:var(--text3)}.cb.dng{color:var(--crit-t)}
.sep{width:1px;height:20px;background:var(--border);margin:0 6px;flex:none}.grow{flex:1}
.adr{height:44px;flex:none;display:flex;align-items:center;gap:4px;padding:0 10px;background:var(--bg)}.nb{width:30px;height:30px;border-radius:6px;display:grid;place-items:center;color:var(--text2)}.nb.dis{color:var(--text3);opacity:.55}
.addr{flex:1;min-width:0;height:30px;border:1px solid var(--border-h);border-radius:6px;background:var(--input-bg);display:flex;align-items:center;gap:2px;padding:0 6px;white-space:nowrap}.addr .c{display:flex;align-items:center;gap:6px;height:24px;padding:0 7px}.addr .c.dd{padding:0 4px}.addr .c{padding:2px 5px;border-radius:4px;color:var(--text)}.addr .c:hover{background:var(--hover)}.addr .ch{color:var(--text3);display:flex}
.srch{width:230px;flex:none;height:30px;border:1px solid var(--border-h);border-radius:6px;background:var(--input-bg);display:flex;align-items:center;gap:6px;padding:0 8px;color:var(--text3);font-size:12.5px}
.body{flex:1;min-height:0;display:flex}.nav{width:218px;flex:none;border-right:1px solid var(--border);background:var(--panel-bg);padding:8px 6px;overflow-y:auto;overflow-x:hidden;font-size:12.5px}
.nh{padding:8px 8px 4px;font-size:11.5px;color:var(--text3);letter-spacing:.02em}.ni{display:flex;align-items:center;gap:6px;height:26px;border-radius:5px;padding-right:6px;white-space:nowrap}.ni.on{background:var(--accent-soft);color:var(--accent-t)}.ni .cv{width:16px;flex:none;display:grid;place-items:center;color:var(--text3)}.fo{color:var(--warn)}
.list{flex:1;min-width:0;display:flex;flex-direction:column}.th{display:flex;height:28px;flex:none;border-bottom:1px solid var(--border);color:var(--text2);font-size:12px;background:var(--bg)}.th>div{padding:0 10px;display:flex;align-items:center;gap:4px;border-right:1px solid var(--border);white-space:nowrap}.th>div:last-child{border-right:0}
.rows{flex:1;min-height:0;padding:4px 0;overflow:hidden}.tr{display:flex;height:28px;align-items:center;border-radius:5px;margin:0 4px}.tr.sel{background:var(--accent-soft)}.tr.hv{background:var(--hover)}.tr>div{padding:0 10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.c1{flex:1;min-width:0;display:flex;align-items:center;gap:8px}.c2{width:150px}.c3{width:150px}.c4{width:84px;text-align:right}.c5{width:96px;font-family:"Ubuntu Mono",monospace}.c6{width:92px}.dim{color:var(--text3)}

.th .c4{justify-content:flex-end}.th .c5{font-family:inherit}
.st{height:26px;flex:none;display:flex;align-items:center;gap:14px;padding:0 12px;border-top:1px solid var(--border);font-size:12px;color:var(--text2);background:var(--surface)}
.tab{height:28px;flex:none;display:flex;align-items:flex-end;gap:2px;padding:0 8px;background:var(--win-h-bg)}.tab>div{padding:4px 14px;font-size:12.5px;color:var(--text2);border-radius:5px 5px 0 0}.tab>div.on{background:var(--surface);color:var(--text);border:1px solid var(--border);border-bottom:0}.tab>div.fil{background:var(--accent);color:var(--accent-fg);border-radius:4px 4px 0 0}
.rib{height:92px;flex:none;display:flex;gap:0;padding:6px 6px 0;background:var(--surface);border-bottom:1px solid var(--border)}.grp{display:flex;flex-direction:column;padding:0 8px;border-right:1px solid var(--border)}.grp:last-child{border-right:0}.gb{flex:1;display:flex;gap:4px;align-items:flex-start}.gl{height:18px;text-align:center;font-size:11.5px;color:var(--text3)}
.big{width:66px;height:64px;white-space:nowrap;border-radius:5px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:5px;font-size:12px}.sm2{display:flex;flex-direction:column;gap:0}.sm2 .cb{height:21px;font-size:12px;padding:0 6px}
.pane{flex:1;min-width:0;display:flex;flex-direction:column}.pane{position:relative}.pane.act::after{content:"";position:absolute;inset:0;border:1px solid var(--frame);pointer-events:none;z-index:3}.ph{height:34px;flex:none;display:flex;align-items:center;gap:6px;padding:0 8px;background:var(--bg);border-bottom:1px solid var(--border)}.who{display:flex;align-items:center;gap:6px;height:26px;padding:0 8px;border-radius:5px;background:var(--hover);font-size:12.5px;font-weight:500;white-space:nowrap}
.mid{width:40px;flex:none;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;background:var(--bg2);border-left:1px solid var(--border);border-right:1px solid var(--border)}.mid .cb{width:30px;height:30px;padding:0;justify-content:center;background:var(--surface);border:1px solid var(--border-h)}
.xf{height:38px;flex:none;display:flex;align-items:center;gap:12px;padding:0 12px;border-top:1px solid var(--border);background:var(--surface);font-size:12px;color:var(--text2)}.xf .bar{width:240px;height:6px;border-radius:3px;background:var(--track);overflow:hidden}.xf .bar i{display:block;height:100%;width:64%;background:var(--accent)}

.w .cb:hover,.w .nb:hover,.w .nl:hover,.w .cv:hover,.w .addr .c:hover{background:var(--hover)}button.tr{width:calc(100% - 8px);text-align:left;color:inherit;font:inherit}.tr:hover:not(.sel){background:var(--hover)}.tr.cutx{opacity:.5}
.tr>span{padding:0 10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.tr>span.c1{padding:0 10px;display:flex}.rows{display:flex;flex-direction:column}
.th>button{padding:0 10px;display:flex;align-items:center;gap:4px;border-right:1px solid var(--border);white-space:nowrap;height:100%;font-size:12px;color:var(--text2)}.th>button:last-child{border-right:0}.th>button:hover{background:var(--hover)}
.ni button.nl{display:flex;align-items:center;gap:6px;flex:1;min-width:0;height:100%;text-align:left;border-radius:5px;white-space:nowrap}.ni button.cv{width:18px;height:22px;flex:none;border-radius:4px}
.ri{height:22px;width:100%;border:1px solid var(--accent);border-radius:4px;background:var(--input-bg);color:var(--text);padding:0 6px;font:inherit;outline:0}
.si{flex:1;min-width:0;height:100%;border:0;background:none;color:var(--text);font:inherit;outline:0}.si::placeholder{color:var(--text3)}
.rel{position:relative}.turn{transform:rotate(90deg)}
.menu{position:absolute;top:36px;left:0;z-index:20;min-width:200px;padding:4px;border-radius:8px;background:var(--surface);border:1px solid var(--border-h);box-shadow:0 14px 36px rgba(0,0,0,.28)}.mi{display:flex;align-items:center;gap:8px;width:100%;height:30px;padding:0 10px 0 6px;border-radius:5px;text-align:left;font-size:12.5px;white-space:nowrap}.mi:hover{background:var(--hover)}.mk{width:18px;flex:none;display:grid;place-items:center;color:var(--accent-t)}.msep{display:block;height:1px;margin:4px 6px;background:var(--border)}
.scrim{position:absolute;inset:0;z-index:10;background:transparent}.scrim.dim2{background:rgba(0,0,0,.32);z-index:30;display:grid;place-items:center}.dlg{width:340px;border-radius:10px;background:var(--surface);border:1px solid var(--border-h);box-shadow:0 18px 50px rgba(0,0,0,.4);padding:16px;display:grid;gap:12px;font-size:13px}.dh{font-weight:500;font-size:14px}.df{display:flex;justify-content:flex-end;gap:8px}
.th .hd{padding:0 10px;display:flex;align-items:center}
.toast{position:absolute;left:50%;bottom:58px;transform:translateX(-50%);background:var(--text);color:var(--bg);padding:7px 14px;border-radius:6px;font-size:12.5px;z-index:5}
'''

SCRIPT_HEAD = '''<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>@TITLE@</title>
<script src="./support.js"></script>
</head>
<body>
<x-dc>
<helmet>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Ubuntu:wght@400;500;700&amp;family=Ubuntu+Mono&amp;display=swap">
<style>
body{margin:0}
@@CSS@@
</style>
</helmet>
'''

def page(title, theme, w, h, body, data, script_src=None, root_extra=''):
    vars_ = LIGHT if theme == 'light' else DARK
    head = SCRIPT_HEAD.replace('@TITLE@', title).replace('@@CSS@@', CSS.strip())
    root = f'<div class="w" style="{vars_};width:{w}px;height:{h}px;{root_extra}">\n{body}\n</div>\n</x-dc>\n'
    if script_src is not None:
        script = ('<script type="text/x-dc" data-dc-script data-props=\'{"$preview":{"width":%d,"height":%d}}\'>\n%s\n</script>\n</body>\n</html>\n' % (w, h, script_src))
        return head + expand(root) + script
    script = ('<script type="text/x-dc" data-dc-script data-props=\'{"$preview":{"width":%d,"height":%d}}\'>\nclass Component extends DCLogic {\n  renderVals() {\n    return %s;\n  }\n}\n</script>\n</body>\n</html>\n'
              % (w, h, json.dumps(data, ensure_ascii=False)))
    return head + expand(root) + script


def caption(title):
    return ('<div class="cap">@@folder:14:fo@@<span class="t">' + title + '</span>'
            '<span class="cbtn">@@minus:14@@</span><span class="cbtn">@@square:12@@</span><span class="cbtn">@@x:14@@</span></div>')

def board(theme, two):
    ico = lambda name, size=14, cls='': '@@' + name + ':' + str(size) + (':' + cls if cls else '') + '@@'
    sif = lambda flag, inner: '<sc-if value="{{ ' + flag + ' }}" hint-placeholder-val="{{ false }}">' + inner + '</sc-if>'
    chev = lambda flag, name: sif(flag, '<span style="color:var(--accent-t)">' + ico(name, 12) + '</span>')
    sortmark = lambda k: chev('p.' + k + 'Up', 'chevron-up') + chev('p.' + k + 'Down', 'chevron-down')
    menu = lambda items, extra='': ('<div class="menu"' + (' style="' + extra + '"' if extra else '') + ' role="menu"><sc-for list="{{ ' + items + ' }}" as="m" hint-placeholder-count="4">'
                                    '<button class="mi" role="menuitem" onClick="{{ m.pick }}"><span class="mk">' + sif('m.on', ico('check', 13)) + '</span><span>{{ m.label }}</span></button></sc-for></div>')
    lab = lambda t: '<sc-if value="{{ single }}" hint-placeholder-val="{{ true }}"><span>' + t + '</span></sc-if>'
    drop = '<span style="color:var(--text3)">' + ico('chevron-down', 12) + '</span>'

    # the command bar of Windows 11
    cmd = ('<div class="cmd"><div class="rel"><button class="cb" onClick="{{ create }}">' + ico('plus', 15) + 'Создать' + drop + '</button>'
           '<sc-if value="{{ createOpen }}" hint-placeholder-val="{{ false }}"><div class="menu" role="menu"><button class="mi" role="menuitem" onClick="{{ newDir }}"><span class="mk">' + ico('folder', 14, 'fo') + '</span><span>Папку</span></button>'
           '<button class="mi" role="menuitem" onClick="{{ newFile }}"><span class="mk">' + ico('file-text', 14) + '</span><span>Текстовый документ</span></button></div></sc-if></div><span class="sep"></span>'
           '<button class="cb i" aria-label="Вырезать" onClick="{{ cut }}">' + ico('scissors', 16) + '</button><button class="cb i" aria-label="Копировать" onClick="{{ copy }}">' + ico('copy', 16) + '</button>'
           '<button class="cb i" aria-label="Вставить" onClick="{{ paste }}">' + ico('clipboard-paste', 16) + '</button><button class="cb i" aria-label="Переименовать" onClick="{{ rename }}">' + ico('pencil', 16) + '</button>'
           '<button class="cb i dng" aria-label="Удалить" onClick="{{ del }}">' + ico('trash-2', 16) + '</button><span class="sep"></span>'
           + sif('two', '<button class="cb" onClick="{{ copyOther }}" title="Копировать на другую панель (F5)">' + ico('copy', 15) + 'Копировать</button>'
                 '<button class="cb" onClick="{{ moveOther }}" title="Переместить на другую панель (F6)">' + ico('folder-input', 15) + 'Переместить</button><span class="sep"></span>')
           + '<button class="cb" onClick="{{ upload }}" aria-label="Загрузить" title="Загрузить">' + ico('upload', 15) + lab('Загрузить') + '</button><button class="cb" onClick="{{ download }}" aria-label="Скачать" title="Скачать">' + ico('download', 15) + lab('Скачать') + '</button><span class="sep"></span>'
           '<div class="rel"><button class="cb" onClick="{{ sortToggle }}" aria-label="Сортировка" title="Сортировка">' + ico('arrow-left-right', 15, 'turn') + lab('Сортировка') + '<sc-if value="{{ single }}" hint-placeholder-val="{{ true }}">' + drop + '</sc-if></button>'
           '<sc-if value="{{ sortOpen }}" hint-placeholder-val="{{ false }}"><div class="menu" role="menu"><sc-for list="{{ sorts }}" as="m" hint-placeholder-count="4"><button class="mi" role="menuitem" onClick="{{ m.pick }}"><span class="mk">' + sif('m.on', ico('check', 13)) + '</span><span>{{ m.label }}</span></button></sc-for>'
           '<span class="msep"></span><sc-for list="{{ orders }}" as="m" hint-placeholder-count="2"><button class="mi" role="menuitem" onClick="{{ m.pick }}"><span class="mk">' + sif('m.on', ico('check', 13)) + '</span><span>{{ m.label }}</span></button></sc-for></div></sc-if></div>'
           '<div class="rel"><button class="cb" onClick="{{ viewToggle }}" aria-label="Вид" title="Вид">' + ico('rows-3', 15) + lab('Вид') + '<sc-if value="{{ single }}" hint-placeholder-val="{{ true }}">' + drop + '</sc-if></button><sc-if value="{{ viewOpen }}" hint-placeholder-val="{{ false }}">' + menu('views') + '</sc-if></div>'
           '<div class="rel"><button class="cb i" aria-label="Ещё" onClick="{{ more }}">' + ico('ellipsis', 16) + '</button><sc-if value="{{ moreOpen }}" hint-placeholder-val="{{ false }}"><div class="menu" role="menu">'
           '<button class="mi" role="menuitem" onClick="{{ moreProps }}"><span class="mk">' + ico('info', 14) + '</span><span>Свойства</span></button>'
           '</div></sc-if></div>'
           '<span class="grow"></span>'
           + sif('two', '<div class="srch" style="width:130px;height:30px">' + ico('search') + '<input class="si" value="{{ q }}" onChange="{{ setQ }}" placeholder="Поиск в панели" aria-label="Поиск в панели"></div><span class="sep"></span>')
           + '<button class="{{ twoCls }}" onClick="{{ toggleTwo }}">' + ico('columns-2', 15) + '{{ twoLabel }}</button></div>')

    # the tree (one panel only): no favourites, the root is the server
    tree = ('<sc-if value="{{ single }}" hint-placeholder-val="{{ true }}"><div class="nav"><sc-for list="{{ tree }}" as="n" hint-placeholder-count="14"><div class="{{ n.cls }}" style="padding-left:{{ n.pad }}px">'
            '<button class="cv" onClick="{{ n.toggle }}" aria-label="Развернуть или свернуть">' + sif('n.caretOpen', ico('chevron-down', 12)) + sif('n.caretClosed', ico('chevron-right', 12)) + '</button>'
            '<button class="nl" onClick="{{ n.go }}">' + sif('n.pc', ico('laptop', 15)) + sif('n.srv', ico('server', 15)) + sif('n.dir', ico('folder', 15, 'fo')) + sif('n.dirOpen', ico('folder-open', 15, 'fo'))
            + '<span>{{ n.label }}</span></button></div></sc-for></div></sc-if>')

    th = ('<div class="th"><button class="c1" style="flex:1" onClick="{{ p.sortName }}">Имя' + sortmark('name') + '</button>'
          + sif('p.details', '<button class="c2" onClick="{{ p.sortDate }}">Дата изменения' + sortmark('date') + '</button>')
          + sif('p.wide', '<button class="c3" onClick="{{ p.sortType }}">Тип' + sortmark('type') + '</button>')
          + sif('p.details', '<button class="c4" style="justify-content:flex-end" onClick="{{ p.sortSize }}">Размер' + sortmark('size') + '</button>')
          + sif('p.wide', '<span class="c5 hd">Права</span><span class="c6 hd">Владелец</span>') + '</div>')
    iconset = sif('r.dir', ico('folder', 16, 'fo')) + sif('r.code', ico('file-code', 16)) + sif('r.plain', ico('file-text', 16))
    row = ('<sc-if value="{{ r.shown }}" hint-placeholder-val="{{ true }}"><button class="{{ r.cls }}" onClick="{{ r.pick }}" onDoubleClick="{{ r.open }}"><span class="c1">' + iconset + '<span>{{ r.name }}</span></span>'
           + sif('p.details', '<span class="c2 dim">{{ r.date }}</span>') + sif('p.wide', '<span class="c3 dim">{{ r.type }}</span>') + sif('p.details', '<span class="c4">{{ r.size }}</span>')
           + sif('p.wide', '<span class="c5 dim">{{ r.rights }}</span><span class="c6 dim">{{ r.owner }}</span>') + '</button></sc-if>'
           '<sc-if value="{{ r.editing }}" hint-placeholder-val="{{ false }}"><div class="tr sel"><span class="c1">' + iconset
           + '<input class="ri" value="{{ r.value }}" onChange="{{ r.typing }}" onKeyDown="{{ r.keys }}" onBlur="{{ r.done }}" autoFocus="{{ true }}" aria-label="Новое имя"></span></div></sc-if>')

    menuitems = lambda lst, check=True: ('<sc-for list="{{ ' + lst + ' }}" as="m" hint-placeholder-count="4"><button class="mi" role="menuitem" onClick="{{ m.pick }}"><span class="mk">' + sif('m.on', ico('check', 13)) + '</span><span>{{ m.label }}</span></button></sc-for>')
    srcitems = ('<sc-for list="{{ p.sources }}" as="m" hint-placeholder-count="3"><button class="mi" role="menuitem" onClick="{{ m.pick }}"><span class="mk">' + sif('m.on', ico('check', 13)) + '</span><span class="mk" style="color:var(--text2)">'
                + sif('m.pc', ico('laptop', 14)) + sif('m.srv', ico('server', 14)) + '</span><span>{{ m.label }}</span></button></sc-for>')
    sep = '<span class="ch">' + ico('chevron-right', 13) + '</span>'
    crumbs = ('<div class="addr"><button class="c" onClick="{{ p.rootGo }}" aria-label="Корень">' + sif('p.rootPc', ico('laptop')) + sif('p.rootSrv', ico('server')) + '<span>{{ p.rootLabel }}</span></button>'
              + sif('p.canPick', '<div class="rel"><button class="c dd" aria-label="Выбрать другой источник" onClick="{{ p.srcToggle }}">' + ico('chevron-down', 12) + '</button>'
                    '<sc-if value="{{ p.srcOpen }}" hint-placeholder-val="{{ false }}"><div class="menu" role="menu" style="top:28px">' + srcitems + '</div></sc-if></div>')
              + sif('p.hasHidden', sep + '<div class="rel"><button class="c dd" aria-label="Скрытые папки пути" onClick="{{ p.hidToggle }}">' + ico('ellipsis', 14) + '</button>'
                    '<sc-if value="{{ p.hidOpen }}" hint-placeholder-val="{{ false }}"><div class="menu" role="menu" style="top:28px">' + menuitems('p.hidden') + '</div></sc-if></div>')
              + '<sc-for list="{{ p.crumbs }}" as="c" hint-placeholder-count="3">' + sep + '<button class="c" onClick="{{ c.go }}">{{ c.label }}</button></sc-for><span class="grow"></span></div>')
    head = ('<div class="adr"><button class="nb" aria-label="Назад" onClick="{{ p.back }}" style="width:30px">' + ico('arrow-left', 16) + '</button><button class="{{ p.fwdCls }}" aria-label="Вперёд" onClick="{{ p.fwd }}">' + ico('arrow-right', 16) + '</button>'
            '<button class="{{ p.upCls }}" aria-label="Вверх" onClick="{{ p.up }}">' + ico('arrow-up', 16) + '</button>' + crumbs
            + '<button class="nb" aria-label="Обновить" onClick="{{ p.refresh }}">' + ico('refresh-cw', 15) + '</button>'
            + sif('p.single', '<div class="srch">' + ico('search') + '<input class="si" value="{{ p.q }}" onChange="{{ p.setQ }}" placeholder="Поиск: {{ p.rootLabel }}" aria-label="Поиск"></div>') + '</div>')
    status = ('<div class="st"><span>{{ p.status }}</span>' + sif('p.single', '<span class="grow"></span><span style="color:var(--text3)">{{ p.where }}</span><span class="sep" style="margin:0"></span>'
              '<button class="cb i on" style="height:22px;width:24px" aria-label="Подробно">' + ico('rows-3', 14) + '</button>') + '</div>')
    panes = ('<sc-for list="{{ panes }}" as="p" hint-placeholder-count="2">'
             '<sc-if value="{{ p.midBefore }}" hint-placeholder-val="{{ true }}"><div class="mid"><button class="cb" aria-label="Копировать на правую панель" onClick="{{ p.toRight }}">' + ico('arrow-right', 15) + '</button>'
             '<button class="cb" aria-label="Копировать на левую панель" onClick="{{ p.toLeft }}">' + ico('arrow-left', 15) + '</button></div></sc-if>'
             '<div class="{{ p.cls }}" onMouseDown="{{ p.activate }}">' + head + '<div class="list">' + th + '<div class="rows"><sc-for list="{{ p.rows }}" as="r" hint-placeholder-count="12">' + row + '</sc-for>'
             '<sc-if value="{{ p.empty }}" hint-placeholder-val="{{ false }}"><div class="dim" style="padding:18px 14px">В этой папке пусто</div></sc-if></div></div>' + status + '</div></sc-for>')
    xfer = ('<sc-if value="{{ hasXfer }}" hint-placeholder-val="{{ false }}"><div class="xf">' + ico('arrow-left-right', 15) + '<span>{{ xferText }}</span><span class="bar"><i style="width:{{ xferPct }}%"></i></span>'
            '<span class="dim">{{ xferInfo }}</span><span class="grow"></span><button class="cb" style="height:24px;border:1px solid var(--border-h)" onClick="{{ cancel }}">Отмена</button></div></sc-if>')
    toast = '<sc-if value="{{ hasToast }}" hint-placeholder-val="{{ false }}"><div class="toast" role="status">{{ toast }}</div></sc-if>'
    confirm = ('<sc-if value="{{ hasConfirm }}" hint-placeholder-val="{{ false }}"><div class="scrim dim2"><div class="dlg" role="alertdialog" aria-label="Подтверждение"><div class="dh">Удаление</div><p style="margin:0">{{ confirmText }}</p>'
               '<div class="df"><button class="cb" style="border:1px solid var(--border-h)" onClick="{{ confirmNo }}">Отмена</button><button class="cb" style="background:var(--crit);color:#fff" onClick="{{ confirmYes }}">Удалить</button></div></div></div></sc-if>')
    scrim = '<sc-if value="{{ anyMenu }}" hint-placeholder-val="{{ false }}"><button class="scrim" aria-label="Закрыть меню" onClick="{{ closeMenus }}"></button></sc-if>'
    body = (caption('Файлы · web-01') + cmd + '<div class="body">' + tree + '<div class="body" style="flex:1;min-width:0">' + panes + '</div></div>' + xfer + toast + confirm + scrim)
    js = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'interactive.js')).read().replace('/*TWO*/ true', 'true' if two else 'false')
    name = ('Две панели' if two else 'Одна панель') + (', светлая тема' if theme == 'light' else ', тёмная тема')
    return page('Файлы: ' + name, theme, 1100, 680, body, None, js, 'position:relative')

BOARDS = [
    ('Single-light.dc.html', 'light', False, 0, 0, '1 · Одна панель с деревом · светлая тема «Молоко»'),
    ('Single-dark.dc.html', 'dark', False, 1180, 0, '2 · Одна панель с деревом · тёмная тема «Графит»'),
    ('Dual-light.dc.html', 'light', True, 0, 800, '3 · Две панели без дерева · светлая тема «Молоко»'),
    ('Dual-dark.dc.html', 'dark', True, 1180, 800, '4 · Две панели без дерева · тёмная тема «Графит»'),
]

def main(out):
    d = os.path.join(out, 'project')
    os.makedirs(d, exist_ok=True)
    boards = {}
    for fn, theme, two, x, y, title in BOARDS:
        open(os.path.join(d, fn), 'w').write(board(theme, two))
        boards[fn] = {'x': x, 'y': y, 'w': 1100, 'h': 680, 'is_interactive': True, 'title': title}
    index = {'v': 3, 'createdOnFiles': {'v': 1, 'at': '2026-12-15T12:00:00Z'}, 'title': 'Окно «Файлы» в стиле проводника Windows 11: одна и две панели',
             'launch': {'view': 'canvas'}, 'pages': [], 'boards': boards, 'order': [b[0] for b in BOARDS],
             'notes': {'t1': {'x': 0, 'y': -300, 'text': 'Окно «Файлы» в духе проводника Windows 11: одна панель с деревом и две панели', 'kind': 'title1', 'maxW': 2280}},
             'designSystems': []}
    json.dump(index, open(os.path.join(d, 'canvas.json'), 'w'), ensure_ascii=False, indent=1)

if __name__ == '__main__':
    main(sys.argv[1])
