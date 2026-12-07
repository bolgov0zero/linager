// The logic both mockups share: the data, the actions of a machine, the words of the questions and the snapshot tree.
// Only what the platforms really give is used: the list of Proxmox (/cluster/resources) has no addresses, and its list of
// snapshots has no sizes, so the addresses stand only in the properties of a machine.
const M = (() => {
  const snap = (name, when, desc, parent, mem = false) => ({ name, when, desc, parent, mem });
  const gitlabSnaps = () => [
    snap('before-upgrade', '12.11 14:02', 'Перед обновлением GitLab 17', null, true),
    snap('after-upgrade', '02.12 09:15', 'Обновление прошло', 'before-upgrade'),
    snap('before-migration', '05.12 18:40', 'Перед переносом репозиториев', 'after-upgrade'),
    snap('test-config', '20.11 11:30', 'Проверка настроек LDAP', 'before-upgrade'),
  ];
  const vm = (id, name, kind, node, state, cpu, cores, mem, max, disk, up, extra = {}) =>
    ({ key: name, id, name, kind, node, state, cpu, cores, mem, max, disk, up, ip: '', snaps: [], current: null, snapOk: true, busy: null, desc: '', tags: [], ...extra });

  function data() {
    return {
      pve: [
        vm('101', 'gitlab', 'vm', 'pve1', 'run', 34, 4, 6.1, 8, 120, '12 дн.', { ip: '10.0.0.11', os: 'Linux, гостевой агент работает', desc: 'GitLab для разработки', tags: ['prod', 'ci'], snaps: gitlabSnaps(), current: 'before-migration' }),
        vm('102', 'win-ad', 'vm', 'pve1', 'run', 6, 2, 3.2, 4, 80, '41 дн.', { os: 'Windows, гостевой агент не отвечает' }),
        vm('103', 'db-prod', 'vm', 'pve1', 'run', 71, 8, 14.8, 16, 500, '41 дн.', { ip: '10.0.0.13', os: 'Linux, гостевой агент работает', snaps: [snap('nightly', '06.12 02:00', 'Перед ночным обслуживанием', null)], current: 'nightly' }),
        vm('105', 'ci-runner', 'vm', 'pve1', 'run', 22, 4, 2.9, 8, 64, '5 дн.', { ip: '10.0.0.14', os: 'Linux' }),
        vm('110', 'proxy', 'lxc', 'pve1', 'run', 2, 2, 0.4, 1, 8, '41 дн.', { ip: '10.0.0.20', os: 'Debian 12' }),
        vm('111', 'dns', 'lxc', 'pve1', 'run', 1, 1, 0.2, 0.5, 4, '41 дн.', { ip: '10.0.0.21', os: 'Debian 12' }),
        vm('112', 'cache', 'lxc', 'pve1', 'run', 3, 2, 0.7, 2, 16, '41 дн.', { ip: '10.0.0.22', os: 'Debian 12', snapOk: false }),
        vm('104', 'test-vm', 'vm', 'pve1', 'off', 0, 2, 0, 4, 32, ''),
        vm('9000', 'debian-12-template', 'vm', 'pve1', 'tpl', 0, 2, 0, 2, 8, ''),
        vm('201', 'monitoring', 'lxc', 'pve2', 'run', 12, 2, 1.3, 2, 20, '9 дн.', { ip: '10.0.0.31', os: 'Ubuntu 24.04' }),
        vm('202', 'dev', 'vm', 'pve2', 'pause', 0, 4, 3.9, 8, 64, '3 дн.', { ip: '10.0.0.32', os: 'Linux' }),
        vm('203', 'backup', 'lxc', 'pve2', 'off', 0, 2, 0, 2, 200, ''),
      ],
      hv: [
        vm('', 'DC01', 'vm', 'WIN-HV01', 'run', 4, 2, 3.8, 4, 80, '23 дн.', { ip: '10.0.1.10', os: 'Windows Server 2022' }),
        vm('', 'SQL01', 'vm', 'WIN-HV01', 'run', 46, 8, 22, 24, 400, '23 дн.', { ip: '10.0.1.11', os: 'Windows Server 2022', desc: 'База данных', snaps: gitlabSnaps(), current: 'before-migration' }),
        vm('', 'RDS01', 'vm', 'WIN-HV01', 'run', 18, 4, 9.6, 16, 160, '6 дн.', { ip: '10.0.1.12', os: 'Windows Server 2022' }),
        vm('', 'Ubuntu-CI', 'vm', 'WIN-HV01', 'saved', 0, 4, 0, 8, 64, ''),
        vm('', 'Win11-test', 'vm', 'WIN-HV01', 'off', 0, 2, 0, 4, 90, ''),
      ],
    };
  }
  const NODES = { pve: [{ name: 'pve1', up: true, cpu: 23, mem: 41, max: 64 }, { name: 'pve2', up: true, cpu: 11, mem: 18, max: 32 }, { name: 'pve3', up: false }], hv: [{ name: 'WIN-HV01', up: true, cpu: 29, mem: 38, max: 64 }] };

  const num = (v) => v.toLocaleString('ru', { maximumFractionDigits: v < 10 ? 1 : 0 });
  const gb = (v) => num(v) + ' ГБ';
  const level = (p) => (p >= 90 ? 'crit' : p >= 75 ? 'warn' : 'ok'); // as meter() of the application
  const kindWord = (v) => (v.kind === 'lxc' ? 'Контейнер' : 'Машина');
  const stateText = (v) => ({ run: 'работает', off: v.kind === 'lxc' ? 'выключен' : 'выключена', pause: 'на паузе', saved: 'сохранена', tpl: 'шаблон' })[v.state];
  const stateTone = (v) => ({ run: 'ok', off: 'off', pause: 'warn', saved: 'warn', tpl: 'off' })[v.state];
  const words = (os) => (os === 'hv'
    ? { many: 'Контрольные точки', short: 'Точки', one: 'контрольную точку', add: 'Создать точку', form: 'Новая контрольная точка', del: 'Удалить контрольную точку', none: 'Контрольных точек нет.' }
    : { many: 'Снимки', short: 'Снимки', one: 'снимок', add: 'Создать снимок', form: 'Новый снимок', del: 'Удалить снимок', none: 'Снимков нет.' });

  const A = {
    start: { label: 'Запустить', icon: 'play', progress: 'запускается' },
    resume: { label: 'Продолжить', icon: 'play', progress: 'продолжает работу' },
    shutdown: { label: 'Завершить работу', icon: 'power', progress: 'завершается', sub: 'Штатное выключение системы', ask: (v) => `Системе внутри будет передана команда выключиться. ${kindWord(v)} выключится, когда она закончит.` },
    reboot: { label: 'Перезагрузить', icon: 'refresh-cw', progress: 'перезагружается', sub: 'Штатная перезагрузка системы', ask: () => 'Система внутри перезагрузится.' },
    stop: { label: 'Остановить', icon: 'square', danger: true, progress: 'останавливается', sub: 'Выключить без завершения работы', ask: (v) => `${kindWord(v)} выключится без завершения работы системы. Несохранённые данные пропадут.` },
    reset: { label: 'Сбросить', icon: 'zap', danger: true, progress: 'сбрасывается', sub: 'Как кнопка Reset на корпусе', ask: () => 'Перезапуск без завершения работы системы. Несохранённые данные пропадут.' },
    pause: { label: 'Пауза', icon: 'minimize-2', progress: 'ставится на паузу' },
    save: { label: 'Сохранить состояние', icon: 'download', progress: 'сохраняется' },
  };
  /** The actions a machine offers in its state. Reset is not for LXC; pause and save are for Hyper-V. */
  function actions(os, v) {
    let keys = [];
    if (v.state === 'off') keys = ['start'];
    else if (v.state === 'saved') keys = ['start'];
    else if (v.state === 'pause') keys = ['resume', 'stop'];
    else if (v.state === 'run') keys = ['shutdown', 'reboot', ...(os === 'hv' ? ['pause', 'save'] : []), 'stop', ...(v.kind === 'vm' ? ['reset'] : [])];
    return keys.map((key) => ({ key, ...A[key] }));
  }
  const needsAsk = (key) => !!A[key].ask;
  const question = (v, key) => ({ title: `${A[key].label} «${v.name}»?`, text: A[key].ask(v), ok: A[key].label, danger: !!A[key].danger });
  const after = { start: 'run', resume: 'run', shutdown: 'off', reboot: 'run', stop: 'off', reset: 'run', pause: 'pause', save: 'saved' };

  /** Runs an action: the machine is busy until the task ends, then it has its new state. */
  function perform(v, key, changed, done) {
    const slow = ['start', 'shutdown', 'reboot', 'save'].includes(key);
    clearTimeout(v.timer);
    const finish = () => {
      v.busy = null;
      v.state = after[key];
      if (v.state === 'run') { v.cpu = v.cpu || 3; v.mem = v.mem || Math.round(v.max * 3) / 10; v.up = 'только что'; }
      if (v.state === 'off') { v.cpu = 0; v.mem = 0; v.up = ''; }
      done(`${A[key].label}: ${v.name}`);
    };
    if (!slow) return finish();
    v.busy = { key, text: A[key].progress };
    v.timer = setTimeout(finish, 3000);
    changed();
  }

  /** The tree in the order it is drawn: [depth, snapshot or null for "now"]. */
  function tree(v) {
    const out = [];
    const walk = (parent, depth) => {
      if (v.current === parent && parent !== null) out.push([depth, null]);
      v.snaps.filter((s) => s.parent === parent).forEach((s) => { out.push([depth, s]); walk(s.name, depth + 1); });
    };
    walk(null, 0);
    return out;
  }
  const canKeepMemory = (os, v) => os === 'pve' && v.kind === 'vm' && v.state === 'run';
  /** Why a name cannot be taken, or '' (Proxmox: a letter first, then letters, digits, "-" and "_", up to 40). */
  function nameError(os, v, name) {
    if (!name.trim()) return 'Введите имя.';
    if (os === 'pve' && !/^[A-Za-z][A-Za-z0-9_-]{1,39}$/.test(name)) return 'Латинские буквы, цифры, «-» и «_», от 2 до 40, первой буква.';
    if (name === 'current' || v.snaps.some((s) => s.name === name)) return 'Такое имя уже есть.';
    return '';
  }
  function addSnap(v, name, desc, mem) {
    v.snaps.push(snap(name, '07.12 12:04', desc || 'без описания', v.current, mem));
    v.current = name;
  }
  function removeSnap(v, name) {
    const s = v.snaps.find((x) => x.name === name);
    if (!s) return;
    v.snaps.filter((x) => x.parent === name).forEach((x) => (x.parent = s.parent));
    if (v.current === name) v.current = s.parent;
    v.snaps = v.snaps.filter((x) => x !== s);
  }
  /** A rollback stops the machine; it runs again when the snapshot holds the memory or "start after" is chosen. */
  function rollback(v, name, { first, start }) {
    const s = v.snaps.find((x) => x.name === name);
    if (!s) return;
    if (first) addSnap(v, `before-rollback-${v.snaps.length}`, 'Состояние до отката', false);
    v.current = name;
    v.state = s.mem || start ? 'run' : 'off';
    if (v.state === 'off') { v.cpu = 0; v.mem = 0; v.up = ''; } else v.up = 'только что';
  }
  const rollbackText = (v, s) => `Всё, что изменилось после ${s.when}, будет потеряно. ${kindWord(v)} остановится на время отката${s.mem ? ' и продолжит работу с сохранённой памятью.' : '.'}`;
  const deleteText = (os) => `Вернуться к этому состоянию будет нельзя.${os === 'hv' ? ' Диски объединятся, это может занять время.' : ''}`;
  const noSnapText = 'Хранилище не поддерживает снимки.';

  return { data, NODES, gb, num, level, kindWord, stateText, stateTone, words, actions, needsAsk, question, perform, tree, canKeepMemory, nameError, addSnap, removeSnap, rollback, rollbackText, deleteText, noSnapText };
})();
