<script lang="ts">
  import { visibleInterval } from '../live';
  import { onMount } from 'svelte';
  import { serverApi2, type DockerContainer, type DockerEditConfig, type DockerImage, type DockerInfo, type ServerDetail } from '../api';
  import CustomSelect from '../CustomSelect.svelte';
  import ContextMenu, { type CtxItem } from '../ContextMenu.svelte';
  import { confirmAsk } from '../dialogs.svelte';
  import { portList, portsShort } from '../docker-ports';
  import { cpuText, errorText as dockerError, groupContainers, imageTitle, isRunning, ramText, shortId, stateTone, unavailable, type ContainerGroup } from '../docker-util';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import { fmtBytes } from '../status';
  import DockerEditModal from './DockerEditModal.svelte';
  import StreamModal from './StreamModal.svelte';

  let { s }: { s: ServerDetail } = $props();

  type Section = 'containers' | 'images';
  interface Stream { kind: 'logs' | 'pull' | 'update'; title: string; sk: string; params: Record<string, string | number> }

  let section = $state<Section>('containers');
  let info = $state<DockerInfo | null>(null);
  let loadState = $state<'loading' | 'ready' | 'offline' | 'disabled' | 'error'>('loading');
  let loadError = $state('');
  let busy = $state<string | null>(null);
  let stream = $state<Stream | null>(null);
  let updateFor = $state<{ c: DockerContainer; image: string } | null>(null);
  let editFor = $state<{ c: DockerContainer; config: DockerEditConfig } | null>(null);
  /** The container of the open dialog (by id): the record is read from the list, which is refreshed meanwhile. */
  let openId = $state('');
  let pulling = $state(false);
  let pruning = $state(false);
  let checking = $state(false);
  let pullInput = $state('');
  let pullError = $state('');
  let menu = $state<{ x: number; y: number; items: CtxItem[] } | null>(null);
  let note = $state<{ text: string; bad: boolean } | null>(null);
  let noteTimer: ReturnType<typeof setTimeout> | undefined;
  let seq = 0;

  const sid = $derived(s.id);
  const online = $derived(s.online);
  const containers = $derived<DockerContainer[]>(info?.containers ?? []);
  const images = $derived<DockerImage[]>(info?.images ?? []);
  const groups = $derived(groupContainers(containers));
  const opened = $derived(containers.find((c) => c.id === openId) ?? null);
  const unused = $derived(images.filter((i) => !i.used));
  const sizeOf = (list: readonly DockerImage[]): string => fmtBytes(list.reduce((n, i) => n + i.size, 0));
  const updatable = $derived(containers.filter((c) => c.upd === 'new' && !c.ignored));
  const readOnly = $derived(!online || loadState === 'offline' || loadState === 'disabled');

  function say(text: string, bad = false): void {
    note = { text, bad };
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => (note = null), bad ? 8000 : 4000);
  }

  async function refresh(): Promise<void> {
    const my = ++seq;
    try {
      const data = await serverApi2.docker(sid);
      if (my !== seq) return;
      info = data;
      loadState = 'ready';
      loadError = '';
    } catch (e) {
      if (my !== seq) return;
      const kind = unavailable(e);
      if (kind) return void (loadState = kind);
      loadState = 'error';
      loadError = dockerError(e, t);
    }
  }
  onMount(() => {
    void refresh();
    const i = visibleInterval(() => void refresh(), 5000);
    return () => clearInterval(i);
  });

  const rowBusy = (c: DockerContainer): boolean => busy !== null && busy.startsWith(`${c.id}:`);

  async function containerAction(c: DockerContainer, action: 'start' | 'stop' | 'restart' | 'remove'): Promise<void> {
    busy = `${c.id}:${action}`;
    try {
      await serverApi2.dockerContainerAction(sid, c.id, action);
      say(t('docker.done', { action: t(`docker.act.${action}`), name: c.name }));
      await refresh();
    } catch (e) {
      say(dockerError(e, t), true);
    } finally {
      busy = null;
    }
  }
  async function removeContainer(c: DockerContainer): Promise<void> {
    if (await confirmAsk({ title: t('docker.removeTitle'), text: t('docker.removeText', { name: c.name }), ok: t('docker.act.remove'), danger: true })) await containerAction(c, 'remove');
  }
  async function removeImage(img: DockerImage): Promise<void> {
    if (!(await confirmAsk({ title: t('docker.removeImageTitle'), text: t('docker.removeImageText', { name: imageTitle(img) }), ok: t('docker.act.remove'), danger: true }))) return;
    try {
      await serverApi2.dockerRemoveImage(sid, img.id);
      say(t('docker.imageDeleted'));
      await refresh();
    } catch (e) {
      say(dockerError(e, t), true);
    }
  }
  /** Removes the images no container uses, one by one with the call that removes one: those Docker refuses stay. */
  async function prune(): Promise<void> {
    const list = unused;
    if (pruning || list.length === 0) return;
    if (!(await confirmAsk({ title: t('docker.prune.title'), text: t('docker.prune.text', { n: list.length, size: sizeOf(list) }), ok: t('docker.act.remove'), danger: true }))) return;
    pruning = true;
    let failed = 0;
    for (const img of list) {
      try {
        await serverApi2.dockerRemoveImage(sid, img.id);
      } catch {
        failed++;
      }
    }
    pruning = false;
    say(failed ? t('docker.prune.partly', { n: list.length - failed, failed }) : t('docker.prune.done', { n: list.length }), failed > 0);
    await refresh();
  }
  async function toggleIgnore(c: DockerContainer): Promise<void> {
    try {
      await serverApi2.dockerIgnore(sid, c.name, !c.ignored);
      await refresh();
    } catch (e) {
      say(dockerError(e, t), true);
    }
  }
  async function checkImages(): Promise<void> {
    if (checking || readOnly) return;
    checking = true;
    try {
      const res = await serverApi2.dockerCheck(sid);
      say(t('docker.check.done', { n: res.new }));
      await refresh();
    } catch (e) {
      say(dockerError(e, t), true);
    } finally {
      checking = false;
    }
  }
  async function requestEdit(c: DockerContainer): Promise<void> {
    if (busy !== null || editFor) return;
    busy = `${c.id}:edit`;
    try {
      editFor = { c, config: await serverApi2.dockerConfig(sid, c.id) };
    } catch (e) {
      say(dockerError(e, t), true);
    } finally {
      busy = null;
    }
  }

  // ---- streams (logs, pull, update, edit) ----
  const logs = (c: DockerContainer): void => void (stream = { kind: 'logs', title: t('docker.logsTitle', { name: c.name }), sk: 'docker-logs', params: { container: c.id, lines: 200 } });
  function startPull(): void {
    const image = pullInput.trim();
    if (!image) return void (pullError = t('docker.pull.emptyError'));
    pullError = '';
    pulling = false;
    stream = { kind: 'pull', title: t('docker.pull.title', { image }), sk: 'docker-pull', params: { image } };
  }
  function startUpdate(): void {
    const u = updateFor;
    if (!u) return;
    updateFor = null;
    const params: Record<string, string> = { container: u.c.id };
    if (!u.c.compose && u.image.trim() && u.image.trim() !== u.c.image) params.image = u.image.trim();
    stream = { kind: 'update', title: t('docker.update.streamTitle', { name: u.c.name }), sk: 'docker-update', params };
  }
  async function updateMarked(): Promise<void> {
    const list = updatable;
    if (list.length === 0) return;
    if (!(await confirmAsk({ title: t('docker.marked.title'), text: t('docker.marked.text', { names: list.map((c) => c.name).join(', ') }), ok: t('docker.update.go') }))) return;
    stream = { kind: 'update', title: t('docker.marked.title'), sk: 'docker-update', params: { containers: list.map((c) => c.id).join(',') } };
  }
  function openProject(g: ContainerGroup, what: 'logs' | 'update'): void {
    if (what === 'logs') stream = { kind: 'logs', title: t('docker.grp.logsTitle', { name: g.key }), sk: 'docker-project-logs', params: { container: g.items[0].id, lines: 200 } };
    else void confirmAsk({ title: t('docker.grp.updateTitle', { name: g.key }), text: t('docker.grp.updateText'), ok: t('docker.update.go') }).then((ok) => {
      if (ok) stream = { kind: 'update', title: t('docker.grp.updateTitle', { name: g.key }), sk: 'docker-update', params: { container: g.items[0].id, project: 1 } };
    });
  }
  async function projectAction(g: ContainerGroup, action: 'start' | 'restart'): Promise<void> {
    busy = `group:${g.key}`;
    try {
      for (const c of g.items) {
        if (action === 'restart' && !isRunning(c)) continue;
        if (action === 'start' && isRunning(c)) continue;
        await serverApi2.dockerContainerAction(sid, c.id, action);
      }
      say(t('docker.grp.done', { name: g.key, action: t(`docker.act.${action}`) }));
      await refresh();
    } catch (e) {
      say(dockerError(e, t), true);
    } finally {
      busy = null;
    }
  }
  function closeStream(): void {
    stream = null;
    void refresh();
  }
  function startEdit(token: string): void {
    const c = editFor?.c;
    editFor = null;
    if (c) stream = { kind: 'update', title: t('dockerEdit.streamTitle', { name: c.name }), sk: 'docker-edit', params: { token } };
  }

  // ---- menus ----
  function containerItems(c: DockerContainer): CtxItem[] {
    const running = isRunning(c);
    const b = readOnly || rowBusy(c);
    return [
      { key: 'logs', label: t('docker.logs'), icon: 'scroll-text', disabled: readOnly, onselect: () => logs(c) },
      running ? { key: 'stop', label: t('docker.act.stop'), icon: 'square', disabled: b, onselect: () => void containerAction(c, 'stop') } : { key: 'start', label: t('docker.act.start'), icon: 'play', disabled: b, onselect: () => void containerAction(c, 'start') },
      { key: 'restart', label: t('docker.act.restart'), icon: 'rotate-ccw', disabled: b || !running, onselect: () => void containerAction(c, 'restart') },
      { key: 'update', label: t('docker.act.update'), icon: 'download', separated: true, disabled: b, onselect: () => (updateFor = { c, image: c.image }) },
      { key: 'edit', label: t('docker.act.edit'), icon: 'pencil', disabled: b, onselect: () => void requestEdit(c) },
      { key: 'ignore', label: c.ignored ? t('docker.ignore.off') : t('docker.ignore.on'), icon: 'eye', disabled: readOnly, onselect: () => void toggleIgnore(c) },
      { key: 'remove', label: t('docker.act.remove'), icon: 'trash-2', danger: true, separated: true, disabled: b, onselect: () => void removeContainer(c) },
    ];
  }
  function openMenu(items: CtxItem[], ev: MouseEvent): void {
    ev.preventDefault();
    ev.stopPropagation();
    menu = { x: ev.clientX, y: ev.clientY, items };
  }
  /** Start, stop, restart and "ignore" leave the dialog open (the state changes in it); the rest open something of their own. */
  function pick(a: CtxItem): void {
    if (!['start', 'stop', 'restart', 'ignore'].includes(a.key)) openId = '';
    a.onselect?.();
  }
  const checkedText = (at: number | undefined): string => (at ? t('docker.check.at', { time: new Date(at * 1000).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }) }) : t('docker.check.never'));
  const dotTone = (st: string): string => ({ good: '', warn: 'warn', crit: 'crit', muted: 'off' })[stateTone(st)];
  const stateText = (c: DockerContainer): string => (c.state === 'running' ? t('docker.state.running') : c.state === 'exited' ? t('docker.state.exited') : c.state);
</script>

{#snippet stateOf(c: DockerContainer)}
  <span class="state"><span class="dot {dotTone(c.state)}"></span>{stateText(c)}</span>
{/snippet}
{#snippet registry(c: DockerContainer)}
  {#if c.upd === 'new'}<span class="badge {c.ignored ? 'b-mute' : 'b-warn'}">{c.ignored ? t('docker.badge.ignored') : t('docker.upd.new')}</span>
  {:else if c.upd === 'current'}<span class="dim">{t('docker.upd.current')}</span>
  {:else if c.upd === 'unknown'}<span class="badge b-mute" title={c.upd_error || t('docker.upd.unknownHint')}>{t('docker.upd.unknown')}</span>
  {:else}<span class="dim">{t('docker.upd.none')}</span>{/if}
{/snippet}

{#if !info}
  {#if loadState === 'error'}<div class="err">{t('docker.loadFailed')}: {loadError} <button class="btn sm" type="button" onclick={refresh}>{t('docker.retry')}</button></div>
  {:else if loadState === 'offline'}<p class="dim">{t('docker.offline')}</p>
  {:else if loadState === 'disabled'}<p class="dim">{t('docker.disabled')}</p>
  {:else}<p class="dim">{t('dash.loading')}</p>{/if}
{:else if !info.available}<p class="dim">{t('docker.unavailable')}</p>{:else}
  <div class="sp-fill">
    <div class="sp-tools">
      <div class="seg sm">
        <button type="button" aria-pressed={section === 'containers'} onclick={() => (section = 'containers')}>{t('docker.tabs.containers')} {containers.length}</button>
        <button type="button" aria-pressed={section === 'images'} onclick={() => (section = 'images')}>{t('docker.tabs.images')} {images.length}</button>
      </div>
      <span class="grow"></span>
      {#if section === 'containers'}
        <span class="dim" title={t('docker.check.help')}>{checkedText(info.checked_at)}{#if info.checked_at && updatable.length > 0}{' · '}{t('docker.check.avail', { n: updatable.length })}{/if}</span>
        <button class="btn sm" type="button" disabled={readOnly || checking} onclick={checkImages}><Icon name="refresh-cw" size={14} />{checking ? t('docker.check.busy') : t('docker.check.btn')}</button>
        <button class="btn sm primary" type="button" disabled={readOnly || updatable.length === 0} onclick={updateMarked}><Icon name="download" size={14} />{t('docker.updateMarked')}</button>
      {:else}
        <span class="dim">{t('docker.images.summary', { n: images.length, size: sizeOf(images), unused: sizeOf(unused) })}</span>
        <button class="btn sm" type="button" disabled={readOnly || pruning || unused.length === 0} onclick={() => void prune()}>{t('docker.prune.button')}</button>
        <button class="btn sm primary" type="button" disabled={readOnly} onclick={() => { pullError = ''; pulling = true; }}><Icon name="download" size={14} />{t('docker.pull.submit')}</button>
      {/if}
    </div>
    {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
    {#if readOnly}<div class="banner">{t(online ? 'docker.disabled' : 'docker.offline')}</div>{:else if loadState === 'error'}<div class="banner">{t('docker.refreshFailed')}: {loadError}</div>{/if}

    {#if section === 'containers'}
      {#if containers.length === 0}<p class="dim">{t('docker.noContainers')}</p>{/if}
      {#each groups as g (g.key)}
        <section class="proj" aria-label={g.key || t('docker.grp.plain')}>
          <div class="proj-h">
            <h4>{g.key || t('docker.grp.plain')}</h4>
            {#if g.key}
              <span class="state" title={g.running === g.items.length ? t('docker.grp.allRunning') : t('docker.grp.running', { running: g.running, total: g.items.length })}><span class="dot" class:warn={g.running < g.items.length}></span><span class="dim">{t('docker.grp.ofTotal', { running: g.running, total: g.items.length })}</span></span>
              {#if g.updatable > 0}<span class="badge b-warn">{t('docker.grp.updatable', { n: g.updatable })}</span>{/if}
              <span class="grow"></span>
              <button class="btn sm ghost" type="button" disabled={readOnly} onclick={() => openProject(g, 'logs')}><Icon name="scroll-text" size={14} />{t('docker.grp.logs')}</button>
              {#if g.running > 0}<button class="btn sm ghost" type="button" disabled={readOnly || busy === `group:${g.key}`} onclick={() => projectAction(g, 'restart')}><Icon name="rotate-ccw" size={14} />{t('docker.grp.restart')}</button>{/if}
              {#if g.running < g.items.length}<button class="btn sm ghost" type="button" disabled={readOnly || busy === `group:${g.key}`} onclick={() => projectAction(g, 'start')}><Icon name="play" size={14} />{t('docker.grp.start')}</button>{/if}
              <button class="btn sm" type="button" disabled={readOnly} onclick={() => openProject(g, 'update')}><Icon name="download" size={14} />{t('docker.grp.update')}</button>
            {/if}
          </div>
          <table class="tbl rows tall">
            <colgroup><col /><col style="width:130px" /><col class="col-ports" style="width:210px" /><col style="width:72px" /><col style="width:96px" /><col style="width:130px" /><col style="width:104px" /></colgroup>
            <tbody>
              {#each g.items as c (c.id)}
                <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
                <tr data-row tabindex="0" onclick={() => (openId = c.id)} oncontextmenu={(e) => openMenu(containerItems(c), e)} onkeydown={(e) => e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), (openId = c.id))}>
                  <td title={c.image}><span class="two-l"><b class="mono">{c.name}</b><small class="mono">{c.image}</small></span></td>
                  <td title={c.status}>{@render stateOf(c)}</td>
                  <td class="mono dim col-ports" title={portList(c.ports).join(', ')}>{portsShort(c.ports)}</td>
                  <td class="mono r" title="CPU">{cpuText(c)}</td>
                  <td class="mono r" title={ramText(c)}>{isRunning(c) ? fmtBytes(c.mem_used) : '—'}</td>
                  <td>{@render registry(c)}</td>
                  <td class="end"><span class="hov">
                    <button class="btn flat icon sm" type="button" title={t('docker.logs')} aria-label={t('docker.logs')} disabled={readOnly} onclick={(e) => { e.stopPropagation(); logs(c); }}><Icon name="scroll-text" size={14} /></button>
                    {#if isRunning(c)}
                      <button class="btn flat icon sm" type="button" title={t('docker.act.restart')} aria-label={t('docker.act.restart')} disabled={readOnly || rowBusy(c)} onclick={(e) => { e.stopPropagation(); void containerAction(c, 'restart'); }}><Icon name="rotate-ccw" size={14} /></button>
                      <button class="btn flat icon sm danger" type="button" title={t('docker.act.stop')} aria-label={t('docker.act.stop')} disabled={readOnly || rowBusy(c)} onclick={(e) => { e.stopPropagation(); void containerAction(c, 'stop'); }}><Icon name="square" size={14} /></button>
                    {:else}
                      <button class="btn flat icon sm" type="button" title={t('docker.act.start')} aria-label={t('docker.act.start')} disabled={readOnly || rowBusy(c)} onclick={(e) => { e.stopPropagation(); void containerAction(c, 'start'); }}><Icon name="play" size={14} /></button>
                    {/if}
                  </span></td>
                </tr>
              {/each}
            </tbody>
          </table>
          {#if g.file}<div class="proj-f mono" title={g.file}>{g.file}</div>{/if}
        </section>
      {/each}
    {:else}
      {#if images.length === 0}<p class="dim">{t('docker.noImages')}</p>{:else}
        <div class="panel flush fill"><table class="tbl rows">
          <thead><tr><th>{t('docker.col.image')}</th><th style="width:130px">ID</th><th class="r" style="width:100px">{t('docker.col.size')}</th><th style="width:180px">{t('docker.col.created')}</th><th style="width:56px"></th></tr></thead>
          <tbody>{#each images as img (img.id)}
            <tr><td class="mono" title={(img.repo_tags ?? []).join('\n')}><b>{imageTitle(img)}</b>{#if img.used}<span class="badge b-info mini">{t('docker.used')}</span>{/if}{#if (img.repo_tags ?? []).length > 1} <span class="dim">+{img.repo_tags.length - 1}</span>{/if}</td>
              <td class="mono dim">{shortId(img.id)}</td><td class="mono r">{fmtBytes(img.size)}</td><td class="dim">{img.created ? new Date(img.created * 1000).toLocaleString() : '—'}</td>
              <td class="end">{#if !img.used}<button class="btn flat icon sm danger" type="button" title={t('docker.act.remove')} aria-label={t('docker.act.remove')} disabled={readOnly || pruning} onclick={() => removeImage(img)}><Icon name="trash-2" size={14} /></button>{/if}</td></tr>
          {/each}</tbody>
        </table></div>
      {/if}
    {/if}
  </div>
{/if}

{#if opened}
  {@const c = opened}
  <Modal title={c.name} onclose={() => (openId = '')}>
    <dl class="d-kv">
      <dt>{t('docker.col.state')}</dt><dd>{@render stateOf(c)} <span class="dim">· {c.status}</span></dd>
      <dt>{t('docker.col.image')}</dt><dd class="mono">{c.image}</dd>
      <dt>{t('docker.col.ports')}</dt><dd class="mono">{portList(c.ports).join(', ') || '—'}</dd>
      <dt>CPU</dt><dd>{cpuText(c)}</dd>
      <dt>{t('docker.col.ram')}</dt><dd>{ramText(c)}</dd>
      {#if c.compose && c.project}<dt>{t('docker.project')}</dt><dd>{c.project}{#if c.config_file || c.workdir} <span class="dim mono">· {c.config_file || c.workdir}</span>{/if}</dd>{/if}
      <dt>{t('docker.col.registry')}</dt><dd>{@render registry(c)}{#if c.upd === 'new' && c.upd_local && c.upd_remote}{' '}<span class="dim mono">{c.upd_local} → {c.upd_remote}</span>{/if}</dd>
    </dl>
    {#if note}<div class="fm-note" class:bad={note.bad}><span>{note.text}</span></div>{/if}
    {#snippet foot()}
      <div class="d-foot-btns">
        {#each containerItems(c) as a (a.key)}
          {#if a.danger}<span class="grow"></span>{/if}
          <button class="btn sm" class:danger={a.danger} type="button" disabled={a.disabled} onclick={() => pick(a)}>{#if a.icon}<Icon name={a.icon} size={14} />{/if}{a.label}</button>
        {/each}
      </div>
    {/snippet}
  </Modal>
{/if}

{#if pulling}
  <Modal title={t('docker.pull.submit')} onclose={() => (pulling = false)}>
    <form onsubmit={(e) => { e.preventDefault(); startPull(); }}>
      <label class="fl"><span>{t('docker.pull.label')}</span><span class="field"><input class="mono" placeholder="nginx:1.27" spellcheck="false" autocomplete="off" bind:value={pullInput} oninput={() => (pullError = '')} /></span></label>
    </form>
    {#if pullError}<div class="err">{pullError}</div>{/if}
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (pulling = false)}>{t('common.cancel')}</button><button class="btn primary" type="button" disabled={readOnly} onclick={startPull}>{t('docker.pull.submit')}</button>{/snippet}
  </Modal>
{/if}

{#if menu}<ContextMenu x={menu.x} y={menu.y} items={menu.items} onclose={() => (menu = null)} />{/if}
{#if stream}<StreamModal title={stream.title} serverId={sid} kind={stream.sk} params={stream.params} onend={() => stream?.kind !== 'logs' && void refresh()} onclose={closeStream} />{/if}
{#if updateFor}
  <Modal title={t('docker.update.title', { name: updateFor.c.name })} onclose={() => (updateFor = null)}>
    <p>{t('docker.update.text')}</p>
    {#if updateFor.c.compose}<p class="dim">{t('docker.update.compose')}</p>
    {:else}<label class="fl"><span>{t('docker.update.image')}</span><span class="field"><input class="mono" spellcheck="false" bind:value={updateFor.image} /></span></label>{/if}
    {#snippet foot()}<span class="spacer"></span><button class="btn" type="button" onclick={() => (updateFor = null)}>{t('common.cancel')}</button><button class="btn primary" type="button" onclick={startUpdate}>{t('docker.update.submit')}</button>{/snippet}
  </Modal>
{/if}
{#if editFor}<DockerEditModal serverId={sid} container={editFor.c} config={editFor.config} others={containers.filter((x) => x.id !== editFor?.c.id)} onclose={() => (editFor = null)} onapply={startEdit} />{/if}
