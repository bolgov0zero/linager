<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { api, ApiError, qsApi, type Group, type QSTagRow, type Role, type ServerCard, type TagRow, type UserRow, type WebResource } from '../api';
  import { isUnauthorized } from '../errors';
  import Icon from '../Icon.svelte';
  import { t } from '../i18n.svelte';
  import Modal from '../Modal.svelte';
  import SearchField from '../SearchField.svelte';
  import Switch from '../Switch.svelte';
  import TagToggle from '../TagToggle.svelte';
  import { showToast } from '../toast';
  import AccessDevicesStep from './AccessDevicesStep.svelte';
  import AccessModulesStep from './AccessModulesStep.svelte';
  import { accessOfDraft, draftOf, effectiveModules, FLOW, needsConnection, visibleDevices, type Draft, type StepId } from './access-model';

  // A new user, or the role and the access of one: the steps of the role on the left, with what each one holds. A new user goes
  // through them in order; an existing one opens at the check of everything and goes to any step.
  let { user, logins, start, onclose, onsaved, onauthlost }: { user: UserRow | null; logins: string[]; /** The step to open an existing user at; the check of everything when it is not one of the role. */ start?: StepId; onclose: () => void; onsaved: () => void; onauthlost: () => void } = $props();

  const ROLES: Role[] = ['admin', 'operator', 'auditor'];
  const isNew = untrack(() => user === null);
  const first = untrack(() => ({
    name: user?.name ?? '',
    login: user?.login ?? '',
    notify: user?.notify ?? false,
    draft: draftOf((user?.role as Role) ?? 'operator', user?.access),
  }));

  let name = $state(first.name);
  let login = $state(first.login);
  let password = $state('');
  let notify = $state(first.notify);
  let draft = $state<Draft>(untrack(() => ({ ...first.draft })));
  let step = $state<StepId>(untrack(() => (isNew || first.draft.role === 'admin' ? 'user' : start && FLOW[first.draft.role].includes(start) ? start : 'review')));
  let seen = $state(new Set<StepId>(['user']));
  let busy = $state(false);
  let error = $state('');

  let servers = $state<ServerCard[]>([]);
  let groups = $state<Group[]>([]);
  let tags = $state<TagRow[]>([]);
  let web = $state<WebResource[]>([]);
  let qsTags = $state<QSTagRow[]>([]);
  let loaded = $state(false);
  let loadError = $state(false);
  let webSearch = $state('');

  async function load(): Promise<void> {
    loadError = false;
    try {
      const [d, g, tg, w, q] = await Promise.all([api.dashboard(), api.groups(), api.tags(), api.webList(), qsApi.tags()]);
      servers = d.items;
      groups = g;
      tags = tg.tags;
      web = w; // the administrator who edits sees every resource
      qsTags = q.tags;
      loaded = true;
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else loadError = true;
    }
  }
  onMount(() => void load());

  const flow = $derived(FLOW[draft.role]);
  const single = $derived(flow.length === 1);
  const index = $derived(Math.max(0, flow.indexOf(step)));
  const devices = $derived(visibleDevices(draft, groups, servers));
  const modules = $derived(effectiveModules(draft));
  const noConnect = $derived(needsConnection(draft));

  const loginOk = $derived(/^[a-z0-9][a-z0-9._-]{2,31}$/.test(login.trim().toLowerCase()));
  const loginTaken = $derived(isNew && logins.includes(login.trim().toLowerCase()));
  const passwordOk = $derived([...password].length >= 12);
  const userOk = $derived(!!name.trim() && (!isNew || (loginOk && !loginTaken && passwordOk)));

  const same = (a: readonly (string | number)[], b: readonly (string | number)[]): boolean => JSON.stringify([...a].sort()) === JSON.stringify([...b].sort());
  function changed(s: StepId): boolean {
    if (isNew) return false;
    const a = draft;
    const b = first.draft;
    switch (s) {
      case 'user': return name.trim() !== first.name || a.role !== b.role || notify !== first.notify;
      case 'sections': return a.devices !== b.devices;
      case 'devices': return !same(a.groups, b.groups) || !same(a.servers, b.servers) || !same(a.tags, b.tags);
      case 'modules': return !same(a.modules, b.modules);
      case 'web': return !same(a.web, b.web);
      case 'qs': return a.qs !== b.qs || !same(a.qsTags, b.qsTags);
      default: return false;
    }
  }
  const dirty = $derived(!isNew && (name.trim() !== first.name || notify !== first.notify || draft.role !== first.draft.role || flow.some(changed)));

  const modName = (m: string): string => (m === 'virt' ? t('sp.virt') : m === 'assistant_view' ? t('st.acc.modname.assistant_view') : t(`st.users.mod.${m}`));
  const resourceName = (id: number): string => web.find((x) => x.id === id)?.name ?? `#${id}`;

  /** What a step holds, in one line, and whether it needs a look. */
  function summary(s: StepId): [string, boolean] {
    switch (s) {
      case 'user': return [[t(`st.users.role.${draft.role}`), login.trim()].filter(Boolean).join(' · '), false];
      case 'sections': return [t(draft.devices ? 'st.ax.sum.both' : 'st.ax.sum.console'), false];
      case 'devices': {
        const how = [
          draft.groups.length ? t('st.users.nFolders', { n: draft.groups.length }) : '',
          draft.servers.length ? t('st.ax.sum.single', { n: draft.servers.length }) : '',
          draft.tags.length ? t('st.users.nTags', { n: draft.tags.length }) : '',
        ].filter(Boolean).join(' · ');
        if (!how && devices.length === 0) return [t('st.ax.sum.none'), true];
        return [[t('st.users.nServers', { n: devices.length }), how].filter(Boolean).join(' · '), false];
      }
      case 'modules': {
        if (noConnect) return [t('st.ax.sum.needConnect'), true];
        const list = modules.slice(0, 3).map(modName).join(', ');
        return [modules.length > 3 ? t('st.ax.sum.more', { list, n: modules.length - 3 }) : list, false];
      }
      case 'web': return [draft.web.length ? t('st.ax.sum.web', { n: draft.web.length }) : t('st.ax.sum.noWeb'), false];
      case 'qs':
        if (!draft.qs) return [t('qs.access.off'), false];
        return draft.qsTags.length ? [t('st.ax.sum.qsOn', { n: draft.qsTags.length }), false] : [t('st.ax.sum.qsNoTags'), true];
      default: return [t('st.ax.sum.review'), false];
    }
  }

  /** What is worth a second look before saving; the one that stops it comes first. */
  const warnings = $derived.by((): { step: StepId; text: string; stop: boolean }[] => {
    const out: { step: StepId; text: string; stop: boolean }[] = [];
    if (draft.role === 'admin') return out;
    if (noConnect) out.push({ step: 'modules', text: t('st.ax.mod.needConnect'), stop: true });
    const other = draft.role === 'operator' && (draft.web.length > 0 || (draft.qs && draft.qsTags.length > 0));
    if (loaded && devices.length === 0 && !other) out.push({ step: 'devices', text: t('st.ax.warn.noDevices'), stop: false });
    if (draft.role === 'operator' && draft.qs && draft.qsTags.length === 0) out.push({ step: 'qs', text: t('st.ax.warn.qs'), stop: false });
    return out;
  });

  const valid = $derived(userOk && !noConnect);
  /** The way forward is closed on this step. */
  const stuck = $derived((step === 'user' && !userOk) || (step === 'modules' && noConnect));

  function go(s: StepId): void {
    step = s;
    seen = new Set(seen).add(s);
    error = '';
  }
  function setRole(r: Role): void {
    draft = { ...draft, role: r };
    if (isNew) seen = new Set<StepId>(['user']);
  }
  const flipWeb = (id: number): void => void (draft = { ...draft, web: draft.web.includes(id) ? draft.web.filter((x) => x !== id) : [...draft.web, id] });
  const flipQsTag = (id: number): void => void (draft = { ...draft, qsTags: draft.qsTags.includes(id) ? draft.qsTags.filter((x) => x !== id) : [...draft.qsTags, id] });
  const shownWeb = $derived(web.filter((r) => !webSearch.trim() || `${r.name} ${r.server_name} ${r.address}`.toLowerCase().includes(webSearch.trim().toLowerCase())));

  function errText(e: unknown): string {
    if (e instanceof ApiError) {
      if (e.status === 0) return t('st.common.networkError');
      if (e.status === 409) return e.code === 'this login is taken' ? t('st.users.loginTaken') : (e.code ?? t('common.genericError'));
      if (e.status === 422) return e.code ?? t('common.genericError');
    }
    return t('common.genericError');
  }

  async function save(): Promise<void> {
    if (busy || !valid) return;
    busy = true;
    error = '';
    const note = notify && draft.role !== 'auditor'; // an auditor has no notice on the computer
    try {
      if (!user) {
        await api.userCreate(login.trim().toLowerCase(), name.trim(), password, draft.role, accessOfDraft(draft), note);
        showToast(t('st.users.createdToast'));
      } else {
        if (name.trim() !== first.name) await api.userRename(user.id, name.trim());
        if (note !== first.notify) await api.userNotify(user.id, note);
        await api.userAccess(user.id, draft.role, accessOfDraft(draft));
        showToast(t('st.users.accessSaved'));
      }
      onsaved();
    } catch (e) {
      if (isUnauthorized(e)) onauthlost();
      else error = errText(e);
    } finally {
      busy = false;
    }
  }
  const initials = $derived((name || login || '?').trim().split(/\s+/).map((p) => [...p][0] ?? '').slice(0, 2).join('').toUpperCase());
  const needsData = $derived(step !== 'user' && step !== 'sections');
</script>

<Modal title={t(isNew ? 'st.users.add' : 'st.users.access')} {onclose} cls="ax {single ? 'ax-one' : ''}">
  {#snippet head()}
    <span class="who"><span class="who-av">{initials}</span><span class="two-l"><span><b>{t(isNew ? 'st.users.add' : 'st.users.access')}</b></span><small>{[name.trim(), login.trim()].filter(Boolean).join(' · ')}</small></span></span>
  {/snippet}

  <div class="ax-main">
    {#if !single}
      <nav class="ax-rail">
        {#each flow as s, i (s)}
          {@const can = !isNew || seen.has(s)}
          {@const sum = summary(s)}
          {@const mark = can && s !== step && s !== 'review' ? (sum[1] ? 'bad' : 'done') : ''}
          <button type="button" class="ax-st {mark}" class:on={step === s} aria-current={step === s ? 'step' : undefined} disabled={!can || (isNew && !userOk && s !== 'user')} onclick={() => go(s)}>
            <i>{#if mark === 'done'}<Icon name="check" size={12} />{:else if mark === 'bad'}!{:else}{i + 1}{/if}</i>
            <span><b>{t(`st.ax.step.${s}`)}</b><small>{can ? sum[0] : ''}</small></span>
            {#if changed(s)}<span class="ax-dot" title={t('st.ax.legend')}></span>{/if}
          </button>
        {/each}
        {#if !isNew}<div class="ax-legend"><span class="ax-dot"></span>{t('st.ax.legend')}</div>{/if}
      </nav>
    {/if}

    <section class="ax-pane">
      {#if !single}<div class="ax-ph"><h4>{t(`st.ax.head.${step}`)}</h4><p>{t(`st.ax.hint.${step}`)}</p></div>{/if}
      <div class="ax-pb">
        {#if needsData && loadError}
          <div class="err" role="alert">{t('common.genericError')}</div>
          <button class="btn" type="button" onclick={() => void load()}><Icon name="refresh-cw" size={14} />{t('sp.refresh')}</button>
        {:else if needsData && !loaded}<p class="dim">{t('dash.loading')}</p>

        {:else if step === 'user'}
          <div class="two">
            <label class="fl"><span>{t('st.users.name')}</span><span class="field"><input autocomplete="off" maxlength="64" bind:value={name} /></span></label>
            <label class="fl"><span>{t('st.users.login')}</span><span class="field"><input autocomplete="off" autocapitalize="none" spellcheck="false" disabled={!isNew} bind:value={login} /></span></label>
          </div>
          {#if isNew && login && (loginTaken || !loginOk)}<div class="err" role="alert">{t(loginTaken ? 'st.users.loginTaken' : 'st.ax.badLogin')}</div>{/if}
          {#if isNew}<label class="fl"><span>{t('st.users.password')}</span><span class="field"><input type="password" autocomplete="new-password" bind:value={password} /></span></label>{/if}
          <div class="ax-h"><span>{t('st.users.role')}</span></div>
          <div class="ax-roles">
            {#each ROLES as r (r)}
              <button class="optc" type="button" aria-pressed={draft.role === r} onclick={() => setRole(r)}><b>{t(`st.users.role.${r}`)}</b><small>{t(`st.users.roleShort.${r}`)}</small></button>
            {/each}
          </div>
          <p class="dim">{t(`st.users.roleHint.${draft.role}`)}</p>
          {#if !isNew && first.draft.role === 'operator' && draft.role !== 'operator'}<p class="warnbox warn">{t('st.ax.roleDrop')}</p>{/if}
          {#if draft.role !== 'auditor'}<label class="ck"><input type="checkbox" bind:checked={notify} /><span>{t('st.users.notify')}<br /><span class="dim">{t('st.users.notifyHint')}</span></span></label>{/if}

        {:else if step === 'sections'}
          <div class="ax-sects">
            <div class="ax-sect on">
              <div class="ax-sh"><Icon name="terminal" size={17} /><b>{t('nav.console')}</b><span class="grow"></span><span class="badge b-mute">{t('st.ax.sec.always')}</span></div>
              <p>{t('st.ax.sec.consoleText')}</p>
              <ul>
                <li><Icon name="terminal" size={14} />{t('st.ax.sec.connect')}</li>
                <li><Icon name="waypoints" size={14} />{t('st.ax.sec.web')}</li>
                <li><Icon name="life-buoy" size={14} />{t('st.ax.sec.qs')}</li>
                <li><Icon name="star" size={14} />{t('st.ax.sec.fav')}</li>
              </ul>
            </div>
            <div class="ax-sect" class:on={draft.devices}>
              <div class="ax-sh"><Icon name="computer" size={17} /><b>{t('nav.dashboard')}</b><span class="grow"></span><Switch checked={draft.devices} label={t('nav.dashboard')} onflip={() => (draft = { ...draft, devices: !draft.devices })} /></div>
              <p>{t('st.ax.sec.devicesText')}</p>
              <ul>
                <li><Icon name="chart-line" size={14} />{t('st.ax.sec.overview')}</li>
                <li><Icon name="layout-grid" size={14} />{t('st.ax.sec.tabs')}</li>
                <li><Icon name="arrow-up" size={14} />{t('st.ax.sec.page')}</li>
              </ul>
            </div>
          </div>
          <div class="ax-h"><span>{t('st.ax.sec.topbar')}</span></div>
          <div class="ax-top"><b>Linager</b><span class="on"><Icon name="terminal" size={14} />{t('nav.console')}</span>{#if draft.devices}<span><Icon name="computer" size={14} />{t('nav.dashboard')}</span>{/if}</div>
          <div class="ax-info"><Icon name="info" size={15} /><span>{t('st.ax.sec.webNote')}</span></div>

        {:else if step === 'devices'}
          <AccessDevicesStep bind:draft {groups} {servers} {tags} />

        {:else if step === 'modules'}
          <AccessModulesStep bind:draft tosections={() => go('sections')} />

        {:else if step === 'web'}
          {#if web.length > 8}<SearchField placeholder={t('st.acc.web.search')} bind:value={webSearch} spellcheck={false} />{/if}
          <div class="ax-box">
            {#each shownWeb as r (r.id)}
              <label class="ax-tr"><input type="checkbox" checked={draft.web.includes(r.id)} onchange={() => flipWeb(r.id)} /><Icon name={r.icon} size={14} /><span class="ax-nm">{r.name}</span>{#if r.kind === 'tcp'}<span class="badge b-info">TCP</span>{/if}<span class="grow"></span><span class="ax-meta">{r.server_name}</span></label>
            {:else}<p class="dim ax-none">{t('st.acc.web.none')}</p>{/each}
          </div>
          <div class="ax-info"><Icon name="info" size={15} /><span>{t('st.acc.web.hint')}</span></div>

        {:else if step === 'qs'}
          <div class="ax-box"><div class="d-line ax-qs"><span class="two-l"><span>{t('qs.access.allow')}</span><small>{t('qs.access.allowHint')}</small></span><Switch checked={draft.qs} label={t('qs.access.allow')} onflip={() => (draft = { ...draft, qs: !draft.qs })} /></div></div>
          {#if draft.qs}
            <p class="warnbox warn" role="status">{t('qs.access.warn')}</p>
            <div class="tag-pick" role="group" aria-label={t('qs.files.tags')}>
              {#each qsTags as tag (tag.id)}
                <TagToggle name={tag.name} color={tag.color} on={draft.qsTags.includes(tag.id)} onflip={() => flipQsTag(tag.id)} />
              {:else}<p class="dim">{t('qs.access.noTags')}</p>{/each}
            </div>
            {#if draft.qsTags.length === 0 && qsTags.length > 0}<p class="dim">{t('qs.access.none')}</p>{/if}
          {/if}

        {:else if step === 'review'}
          {#each warnings as w (w.step)}
            <div class="ax-info {w.stop ? 'crit' : 'warn'}"><Icon name={w.stop ? 'circle-alert' : 'triangle-alert'} size={15} /><span>{w.text}</span><button class="btn sm" type="button" onclick={() => go(w.step)}>{t('st.ax.fix')}</button></div>
          {/each}
          <dl class="ax-box ax-review">
            {#each flow.filter((s) => s !== 'review') as s (s)}
              <div class="ax-rv">
                <dt>{t(`st.ax.step.${s}`)}</dt>
                <dd class="chips-s">
                  {#if s === 'user'}
                    <span class="tag-s"><Icon name="user" size={12} />{name.trim()}</span><span class="badge b-mute">{t(`st.users.role.${draft.role}`)}</span>{#if notify && draft.role !== 'auditor'}<span class="tag-s">{t('st.users.notify')}</span>{/if}
                  {:else if s === 'sections'}
                    <span class="tag-s"><Icon name="terminal" size={12} />{t('nav.console')}</span>{#if draft.devices}<span class="tag-s"><Icon name="computer" size={12} />{t('nav.dashboard')}</span>{/if}
                  {:else if s === 'devices'}
                    {#each draft.groups as id (id)}<span class="tag-s"><Icon name="folder" size={12} />{groups.find((g) => g.id === id)?.name ?? `#${id}`}</span>{/each}
                    {#each draft.tags as id (id)}<span class="tag-s"><Icon name="tag" size={12} />{tags.find((x) => x.id === id)?.name ?? `#${id}`}</span>{/each}
                    {#each draft.servers as id (id)}<span class="tag-s"><Icon name="monitor" size={12} />{servers.find((x) => x.id === id)?.name ?? id}</span>{/each}
                    <span class="ax-was">{t('st.ax.review.visible', { n: devices.length })}</span>
                  {:else if s === 'modules'}
                    {#each modules as m (m)}<span class="tag-s">{modName(m)}</span>{:else}<span class="dim">{t('st.ax.sum.none')}</span>{/each}
                  {:else if s === 'web'}
                    {#each draft.web as id (id)}<span class="tag-s">{resourceName(id)}</span>{:else}<span class="dim">{t('st.ax.sum.noWeb')}</span>{/each}
                  {:else if s === 'qs'}
                    {#if draft.qs}{#each draft.qsTags as id (id)}<span class="tag-s"><Icon name="tag" size={12} />{qsTags.find((x) => x.id === id)?.name ?? `#${id}`}</span>{:else}<span class="dim">{t('st.ax.sum.qsNoTags')}</span>{/each}{:else}<span class="dim">{t('qs.access.off')}</span>{/if}
                  {/if}
                </dd>
                <button class="btn xs" type="button" title={t('st.users.change')} aria-label={t('st.users.change')} onclick={() => go(s)}><Icon name="pencil" size={13} /></button>
              </div>
            {/each}
          </dl>
        {/if}
        {#if error}<div class="err" role="alert">{error}</div>{/if}
      </div>
    </section>
  </div>

  {#snippet foot()}
    <span class="dim ax-sum" class:bad={noConnect && (!isNew || step === 'modules' || step === 'review')}>
      {noConnect && (!isNew || step === 'modules' || step === 'review') ? t('st.ax.needFoot') : draft.role === 'admin' ? t('st.ax.footAll') : !loaded ? '' : [t('st.users.nServers', { n: devices.length }), draft.role === 'operator' ? t('st.users.nModules', { n: modules.length }) : ''].filter(Boolean).join(' · ')}
    </span>
    <span class="spacer"></span>
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    {#if isNew && !single}
      {#if index > 0}<button class="btn" type="button" onclick={() => go(flow[index - 1])}>{t('st.ax.back')}</button>{/if}
      {#if step === 'review'}<button class="btn primary" type="button" disabled={busy || !valid} onclick={() => void save()}><Icon name="user-plus" size={14} />{t('st.users.create')}</button>
      {:else}<button class="btn primary" type="button" disabled={stuck} onclick={() => go(flow[index + 1])}>{t('st.ax.next')}<Icon name="chevron-right" size={14} /></button>{/if}
    {:else}
      <button class="btn primary" type="button" disabled={busy || !valid || (!isNew && !dirty)} onclick={() => void save()}>{t(isNew ? 'st.users.create' : 'common.save')}</button>
    {/if}
  {/snippet}
</Modal>
