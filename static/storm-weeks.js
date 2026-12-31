// Desert Storm and Canyon Storm: the weekly lineup of both teams, saved as it is edited, with
// reliability, bans and a comparison with a hive plan.
(function () {
    'use strict';

    const cfg = document.getElementById('sw-config').dataset;
    const KIND = cfg.kind;
    const MANAGE = cfg.canManage === 'true';
    const CAN_HIVE = cfg.canHive === 'true';
    const DAY = KIND === 'CS' ? 4 : 5;   // Thursday / Friday
    const PLACES = { starter: 20, sub: 10 };
    const SAVE_DELAY = 900;
    const $ = id => document.getElementById(id);

    let weeks = [];          // oldest first
    let week = null;
    let members = new Map();
    let windowWeeks = 0;
    let slots = new Map();   // "A|starter|1" → { member_id, absent, post }
    let map = null;          // storm-map.js
    let mapTeam = '';        // the team whose map is on screen, '' = the lineup
    let editing = false;     // the week dialog edits the notes of the week on screen

    function el(tag, className, text) {
        const node = document.createElement(tag);
        if (className) node.className = className;
        if (text !== undefined) node.textContent = text;
        return node;
    }

    const keyOf = (tf, role, pos) => `${tf}|${role}|${pos}`;

    // ---- Dates ----

    const parse = iso => new Date(iso + 'T12:00:00Z');
    const iso = d => d.toISOString().slice(0, 10);
    const addDays = (s, n) => { const d = parse(s); d.setUTCDate(d.getUTCDate() + n); return iso(d); };
    const dateText = s => parse(s).toLocaleDateString(I18n.locale,
        { weekday: 'short', day: '2-digit', month: '2-digit', year: 'numeric', timeZone: 'UTC' });

    // ISO 8601: a week belongs to the year its Thursday is in.
    function weekNo(s) {
        const d = parse(s);
        d.setUTCDate(d.getUTCDate() + 4 - (d.getUTCDay() || 7));
        return Math.ceil(((d - Date.UTC(d.getUTCFullYear(), 0, 1)) / 86400000 + 1) / 7);
    }

    // The storm day of the week that holds s.
    function stormDay(s) {
        return addDays(s, DAY - (parse(s).getUTCDay() || 7));
    }

    // ---- Members ----

    const trust = m => (m.counted ? Math.round((m.counted - m.absent) / m.counted * 100) : null);
    const tone = pct => (pct === null ? 'none' : pct >= 80 ? 'good' : pct >= 50 ? 'mid' : 'low');
    const LIGHT = { good: '🟢', mid: '🟡', low: '🔴', none: '⚪' };

    // The week on screen counts as it stands now, saved or not.
    function deployments(m) {
        const recent = weeks.length - weeks.findIndex(w => w.id === week.id) <= windowWeeks;
        const here = recent && Array.from(slots.values()).some(s => s.member_id === m.id);
        return m.starts + m.subs + (here ? 1 : 0);
    }

    function describe(m) {
        const pct = trust(m);
        const parts = [
            `${m.banned ? '⛔ ' : ''}${m.name}${m.rank === 'EX' ? ' (EX)' : ''} ${LIGHT[tone(pct)]}${pct === null ? '' : ' ' + pct + '%'}`,
            `📅 ${deployments(m)}/${windowWeeks}`,
            `▶ ${m.starts} ⇄ ${m.subs}`,
        ];
        if (m.t1) parts.push('T1 ' + formatCompact(m.t1, { decimals: 1 }));
        if (stale(m)) parts.push('⏳ ' + (m.power_age === null ? '—' : m.power_age + 'd'));
        return parts.join(' · ');
    }

    const stale = m => m.power_age === null || m.power_age >= 14;

    // ---- Saving ----

    let timer = null;
    let saving = null;       // the request under way
    let dirty = false;

    function setSaved(text, bad) {
        $('sw-saved').textContent = text;
        $('sw-saved').classList.toggle('bad', !!bad);
    }

    function changed() {
        dirty = true;
        setSaved('Not saved yet');
        clearTimeout(timer);
        timer = setTimeout(save, SAVE_DELAY);
    }

    // Saves one after the other; edits made meanwhile go into the next one. Resolves to
    // whether everything on screen is stored.
    async function save() {
        clearTimeout(timer);
        if (saving) { await saving; return dirty ? save() : true; }
        if (!dirty) return true;
        dirty = false;
        setSaved('Saving...');
        saving = send();
        const ok = await saving;
        saving = null;
        if (!ok) { dirty = true; return false; }
        if (dirty) return save();
        setSaved('All changes saved');
        return true;
    }

    async function send() {
        const body = {
            version: week.version, notes: week.notes, result_a: week.result_a, result_b: week.result_b,
            slots: Array.from(slots, ([key, s]) => {
                const [task_force, role, position] = key.split('|');
                return { task_force, role, position: Number(position), member_id: s.member_id, absent: s.absent, post: s.post };
            }),
        };
        const id = week.id;
        try {
            const res = await fetch(`/api/storm-weeks/${id}`, {
                method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
            });
            if (!res.ok) throw new Error((await res.text()).trim());
            week.version = (await res.json()).version;
            return true;
        } catch (err) {
            setSaved('Not saved', true);
            showToast(err.message || 'Saving failed.', 'error');
            return false;
        }
    }

    // Before leaving the week on screen: false keeps the person on it.
    async function settle() {
        if (await save()) return true;
        if (!await showConfirm('Your last changes could not be saved. Discard them?', 'Discard')) return false;
        dirty = false;
        return true;
    }

    // ---- Lineup ----

    function fillSelect(select, key) {
        const cur = slots.get(key);
        const taken = new Set(Array.from(slots.values(), s => s.member_id));
        const empty = el('option', '', '— empty —');
        empty.value = '';
        const options = [empty];
        members.forEach(m => {
            const mine = cur && cur.member_id === m.id;
            if (!mine && (taken.has(m.id) || m.rank === 'EX')) return;
            const o = el('option', '', describe(m));
            o.value = m.id;
            o.selected = !!mine;
            options.push(o);
        });
        select.replaceChildren(...options);
    }

    function slotRow(tf, role, pos) {
        const key = keyOf(tf, role, pos);
        const cur = slots.get(key);
        const m = cur && members.get(cur.member_id);
        const row = el('div', 'sw-slot');
        row.appendChild(el('span', 'sw-no', pos + '.'));
        if (!MANAGE) {
            const name = el('span', 'sw-name', m ? m.name : '');
            row.appendChild(noTranslate(name));
            return row;
        }
        if (m) row.classList.add(tone(trust(m)));
        row.classList.toggle('absent', !!(cur && cur.absent));
        row.classList.toggle('banned', !!(m && m.banned));
        const select = noTranslate(el('select', 'form-input'));
        select.setAttribute('aria-label', `Team ${tf} ${role === 'starter' ? 'starter' : 'substitute'} ${pos}`);
        fillSelect(select, key);
        select.addEventListener('change', () => {
            // Whoever takes over a place takes over its position on the map.
            if (select.value) slots.set(key, { member_id: Number(select.value), absent: false, post: cur ? cur.post : '' });
            else slots.delete(key);
            render();
            const again = document.querySelector(`[data-slot="${key}"] select`);
            if (again) again.focus();
            changed();
        });
        row.dataset.slot = key;
        row.appendChild(select);
        const btn = el('button', 'btn btn-secondary btn-sm sw-absent');
        btn.type = 'button';
        btn.disabled = !m;
        const isAbsent = !!(cur && cur.absent);
        btn.setAttribute('aria-pressed', isAbsent);
        btn.title = isAbsent ? 'Marked absent. Click to undo' : 'Mark as absent';
        btn.setAttribute('aria-label', btn.title);
        btn.appendChild(svgIcon('user-off', 14));
        btn.addEventListener('click', () => { cur.absent = !cur.absent; render(); changed(); });
        row.appendChild(btn);
        return row;
    }

    const placed = (tf, role) => Array.from({ length: PLACES[role] }, (_, i) => slots.get(keyOf(tf, role, i + 1)))
        .filter(Boolean).map(s => members.get(s.member_id)).filter(Boolean);

    function rankCounts(list) {
        const box = el('div', 'sw-ranks');
        ['R1', 'R2', 'R3', 'R4', 'R5'].forEach(r => {
            const n = list.filter(m => m.rank === r).length;
            box.appendChild(el('span', n ? '' : 'none', `${r} ${n}`));
        });
        return box;
    }

    function sumTable(tf) {
        const table = noTranslate(el('table', 'data-table sw-sums'));
        const head = el('tr');
        ['', 'T1 Σ', 'T1 Ø', 'THP Σ', 'THP Ø'].forEach(t => head.appendChild(el('th', '', t)));
        const thead = el('thead');
        thead.appendChild(head);
        const body = el('tbody');
        [['starter', 'Starters'], ['sub', 'Substitutes']].forEach(([role, label]) => {
            const list = placed(tf, role);
            const tr = el('tr');
            const th = el('td');
            th.append(el('span', '', label), ` (${list.length})`);
            tr.appendChild(th);
            ['t1', 'hero'].forEach(k => {
                // The average is over those with a figure; a blank is not a zero.
                const vals = list.map(m => m[k]).filter(Boolean);
                const sum = vals.reduce((a, b) => a + b, 0);
                tr.append(el('td', '', formatCompact(vals.length ? sum : null, { decimals: 1 })),
                    el('td', '', formatCompact(vals.length ? sum / vals.length : null, { decimals: 1 })));
            });
            body.appendChild(tr);
        });
        table.append(thead, body);
        const wrap = el('div', 'table-scroll');
        wrap.appendChild(table);
        return wrap;
    }

    function resultControls(tf) {
        const field = tf === 'A' ? 'result_a' : 'result_b';
        return [['win', 'Win'], ['loss', 'Loss']].map(([value, label]) => {
            const on = week[field] === value;
            if (!MANAGE) return on ? el('span', `sw-pill sw-result ${value}`, label) : null;
            const b = el('button', 'btn btn-secondary btn-sm sw-result' + (on ? ' ' + value : ''), label);
            b.type = 'button';
            b.setAttribute('aria-pressed', on);
            b.addEventListener('click', () => { week[field] = on ? '' : value; render(); changed(); });
            return b;
        }).filter(Boolean);
    }

    function teamCard(tf) {
        const card = el('section', 'card sw-team');
        const head = el('div', 'sw-team-head');
        const count = placed(tf, 'starter').length + placed(tf, 'sub').length;
        head.append(el('h3', '', `Team ${tf}`), ...resultControls(tf), el('span', 'sw-count', `${count} / ${PLACES.starter + PLACES.sub}`));
        card.appendChild(head);
        if (MANAGE && CAN_HIVE) {
            const b = el('button', 'btn btn-secondary btn-sm sw-hive', 'Compare with hive plan');
            b.type = 'button';
            b.addEventListener('click', () => openHive(tf));
            card.appendChild(b);
        }
        [['starter', 'Starters'], ['sub', 'Substitutes']].forEach(([role, label]) => {
            const rh = el('div', 'sw-role-head');
            rh.append(el('h4', '', label), rankCounts(placed(tf, role)));
            card.appendChild(rh);
            for (let i = 1; i <= PLACES[role]; i++) card.appendChild(slotRow(tf, role, i));
        });
        if (MANAGE) card.appendChild(sumTable(tf));
        return card;
    }

    function render() {
        const i = weeks.findIndex(w => w.id === week.id);
        $('sw-week-no').textContent = `CW ${weekNo(week.battle_date)}`;
        $('sw-week-date').textContent = dateText(week.battle_date);
        $('sw-prev').disabled = i <= 0;
        $('sw-next').disabled = i >= weeks.length - 1;
        $('sw-teams').replaceChildren(teamCard('A'), teamCard('B'));
        renderMap();
        if (!MANAGE) return;
        const absent = Array.from(slots.values()).filter(s => s.absent).length;
        $('sw-booked').textContent = week.applied ? '✓ Reliability booked' : '⏳ Reliability not booked yet';
        $('sw-booked').classList.toggle('good', week.applied);
        $('sw-apply-label').textContent = week.applied ? 'Take booking back' : `Book absences (${absent})`;
        $('sw-notes-text').textContent = week.notes;
    }

    // ---- Map ----

    const onMap = (tf, role) => Array.from({ length: PLACES[role] }, (_, i) => keyOf(tf, role, i + 1))
        .filter(key => slots.has(key) && members.has(slots.get(key).member_id))
        .map(key => {
            const s = slots.get(key), m = members.get(s.member_id);
            const pct = role === 'sub' ? trust(m) : null;
            return {
                key, id: m.id, name: m.name, teams: [m.t1, m.t2, m.t3], post: s.post, sub: role === 'sub',
                trust: pct === null ? null : { pct, tone: tone(pct) },
            };
        });

    // Moves somebody to the first free place among the team's starters or substitutes.
    function moveRole(key, role, post) {
        const tf = key.split('|')[0], s = slots.get(key);
        const to = Array.from({ length: PLACES[role] }, (_, i) => keyOf(tf, role, i + 1)).find(k => !slots.has(k));
        if (s && to) {
            slots.delete(key);
            slots.set(to, { ...s, post });
            changed();
        }
        render();
    }

    function renderMap() {
        document.querySelectorAll('#sm-views button').forEach(b => {
            b.classList.toggle('active', b.dataset.view === mapTeam);
            b.setAttribute('aria-pressed', b.dataset.view === mapTeam);
        });
        $('sm-card').style.display = mapTeam ? '' : 'none';
        $('sw-teams').style.display = mapTeam ? 'none' : '';
        if (MANAGE) $('sw-legend').style.display = mapTeam ? 'none' : '';
        if (!mapTeam) return;
        $('sm-title').textContent = `Team ${mapTeam}`;
        map.render([...onMap(mapTeam, 'starter'), ...onMap(mapTeam, 'sub')]);
    }

    // Gives each starter without a position the one they had the week before.
    async function copyPosts() {
        const before = weeks[weeks.findIndex(w => w.id === week.id) - 1];
        if (!before) { showToast('There is no earlier week.', 'info'); return; }
        const shown = week.id;
        const res = await fetch(`/api/storm-weeks/${before.id}`);
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const posts = new Map(((await res.json()).week.slots || []).map(s => [s.member_id, s.post]));
        if (week.id !== shown) return;
        const here = onMap(mapTeam, 'starter'), used = {};
        here.forEach(p => { used[p.post] = (used[p.post] || 0) + 1; });
        const found = here.filter(p => {
            const post = !p.post && posts.get(p.id);
            if (!post || used[post] >= map.places(post)) return false;
            used[post] = (used[post] || 0) + 1;
            return true;
        });
        if (!found.length) { showToast('The week before has no positions to take over.', 'info'); return; }
        found.forEach(p => { slots.get(p.key).post = posts.get(p.id); });
        renderMap();
        changed();
    }

    function wireMap() {
        map = StormMap.create({
            kind: KIND,
            box: $('sm-map'), tray: $('sm-tray'), manage: MANAGE, max: PLACES,
            onPlace: (key, post) => { slots.get(key).post = post; changed(); },
            onMove: moveRole,
        });
        document.querySelectorAll('#sm-views button').forEach(b => b.addEventListener('click', () => { mapTeam = b.dataset.view; renderMap(); }));
        $('sm-png').addEventListener('click', () => map.download(
            `${I18n.t(KIND === 'CS' ? 'Canyon Storm' : 'Desert Storm')} · Team ${mapTeam} · ${dateText(week.battle_date)}`, `${KIND === 'CS' ? 'canyon' : 'desert'}-storm_${week.battle_date}_team-${mapTeam}.png`));
        if (MANAGE) $('sm-copy').addEventListener('click', copyPosts);
    }

    function showParts(any) {
        $('sw-nav').style.display = any ? '' : 'none';
        $('sw-empty').style.display = any ? 'none' : '';
        $('sm-views').style.display = any ? '' : 'none';
        if (!any) $('sm-card').style.display = 'none';
        if (MANAGE) {
            $('sw-state').style.display = any ? '' : 'none';
            $('sw-legend').style.display = any ? '' : 'none';
        }
    }

    // Loads the weeks and shows the one with id, or the latest.
    async function load(id) {
        try {
            let res = await fetch(`/api/storm-weeks?kind=${KIND}`);
            if (!res.ok) throw new Error();
            weeks = await res.json();
            const pick = weeks.find(w => w.id === id) || weeks[weeks.length - 1];
            if (!pick) {
                week = null;
                $('sw-teams').replaceChildren();
                $('sw-empty').textContent = 'No weeks yet.';
                showParts(false);
                return;
            }
            res = await fetch(`/api/storm-weeks/${pick.id}`);
            if (!res.ok) throw new Error();
            const data = await res.json();
            week = data.week;
            windowWeeks = data.window;
            members = new Map(data.members.map(m => [m.id, m]));
            slots = new Map((week.slots || []).map(s => [keyOf(s.task_force, s.role, s.position), { member_id: s.member_id, absent: s.absent, post: s.post }]));
            dirty = false;
            showParts(true);
            render();
            if (MANAGE) setSaved('All changes saved');
        } catch (_) {
            showToast('Failed to load data.', 'error');
        }
    }

    async function step(by) {
        const next = weeks[weeks.findIndex(w => w.id === week.id) + by];
        if (next && await settle()) load(next.id);
    }

    // ---- Dialogs ----

    const open = id => { $(id).style.display = 'flex'; };
    const close = node => { node.style.display = ''; };

    function openNew() {
        editing = false;
        const today = stormDay(cfg.today);
        const have = new Set(weeks.map(w => w.battle_date));
        const options = [];
        let preset = null;
        for (let i = -12; i <= 8; i++) {
            const d = addDays(today, i * 7);
            if (have.has(d)) continue;
            const o = el('option', '', `CW ${weekNo(d)} · ${dateText(d)}`);
            o.value = d;
            if (!preset && d >= cfg.today) { preset = d; o.selected = true; }
            options.push(o);
        }
        $('sw-week-date-input').replaceChildren(...options);
        $('sw-week-pick').style.display = '';
        $('sw-week-title').textContent = 'New week';
        $('sw-week-notes').value = '';
        open('sw-week-modal');
    }

    function openNotes() {
        editing = true;
        $('sw-week-pick').style.display = 'none';
        $('sw-week-title').textContent = 'Edit week';
        $('sw-week-notes').value = week.notes;
        open('sw-week-modal');
    }

    async function submitWeek(e) {
        e.preventDefault();
        const notes = $('sw-week-notes').value.trim();
        if (editing) {
            if (notes !== week.notes) { week.notes = notes; render(); changed(); }
            close($('sw-week-modal'));
            return;
        }
        if (week && !await settle()) return;
        const res = await fetch('/api/storm-weeks', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ kind: KIND, battle_date: $('sw-week-date-input').value, notes }),
        });
        if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
        close($('sw-week-modal'));
        showLineup();
        load((await res.json()).id);
    }

    async function toggleApplied() {
        if (!await save()) return;
        const applied = !week.applied;
        const absent = Array.from(slots.values()).filter(s => s.absent).length;
        const ask = applied
            ? `Everyone in the lineup counts as present for this week, except the ${absent} marked absent. You can take this back.`
            : 'This week will no longer count towards reliability.';
        if (!await showConfirm(ask, applied ? 'Book' : 'Take back', applied ? 'Book absences?' : 'Take booking back?')) return;
        const res = await fetch(`/api/storm-weeks/${week.id}/apply`, {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ applied }),
        });
        if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
        load(week.id);
    }

    async function deleteWeek() {
        if (!await showConfirm('The lineup, results and absences of this week will be deleted.', 'Delete', 'Delete week?')) return;
        dirty = false;
        clearTimeout(timer);
        if (saving) await saving;
        const res = await fetch(`/api/storm-weeks/${week.id}`, { method: 'DELETE' });
        if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
        showToast('Week deleted.');
        load();
    }

    // ---- Hive plan ----

    let hiveTeam = 'A';

    async function openHive(tf) {
        hiveTeam = tf;
        const res = await fetch('/api/hive/layouts');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const plans = await res.json();
        if (!plans.length) { showToast('There is no hive plan yet.', 'info'); return; }
        const storm = KIND === 'CS' ? /canyon|schlucht/i : /desert|wüste/i;
        const guess = plans.find(p => storm.test(p.name)) || plans[0];
        $('sw-hive-plan').replaceChildren(...plans.map(p => {
            const o = el('option', '', p.name);
            o.value = p.id;
            o.selected = p === guess;
            return o;
        }));
        open('sw-hive-modal');
        compareHive();
    }

    async function compareHive() {
        const res = await fetch(`/api/hive/layouts/${$('sw-hive-plan').value}`);
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const onPlan = new Set(((await res.json()).items || []).filter(i => i.member_id).map(i => i.member_id));
        const starters = placed(hiveTeam, 'starter');
        const ids = new Set(starters.map(m => m.id));
        const box = $('sw-hive-result');
        const list = (title, names) => {
            box.appendChild(el('h4', '', `${title} (${names.length})`));
            const ul = noTranslate(el('ul', 'sw-names'));
            names.forEach(n => ul.appendChild(el('li', '', n)));
            box.appendChild(names.length ? ul : el('p', 'help-text', 'Nobody'));
        };
        box.replaceChildren();
        list('Starters missing on the plan', starters.filter(m => !onPlan.has(m.id)).map(m => m.name));
        list('On the plan, but not a starter', Array.from(members.values()).filter(m => onPlan.has(m.id) && !ids.has(m.id)).map(m => m.name));
    }

    // ---- Reliability ----

    const relSort = { col: 'trust', asc: true };

    function cell(text, value) {
        const td = el('td', '', text);
        if (value !== undefined) td.dataset.sortValue = td.dataset.exportValue = value === null ? '' : value;
        return td;
    }

    async function showReliability() {
        if (week && !await settle()) return;
        const res = await fetch(`/api/storm-weeks/reliability?kind=${KIND}`);
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const list = await res.json();
        $('sw-rel-tbody').replaceChildren(...list.map(m => {
            const tr = el('tr');
            tr.dataset.search = m.name + ' ' + m.rank;
            const rank = el('td');
            rank.appendChild(el('span', `member-rank rank-${m.rank}`, m.rank));
            const pct = trust(m);
            const t = cell('', pct);
            t.appendChild(el('span', 'sw-trust ' + tone(pct), pct === null ? '—' : pct + ' %'));
            tr.append(rank, cell(m.name), cell(m.starts, m.starts), cell(m.subs, m.subs), cell(m.counted, m.counted),
                cell(m.counted - m.absent, m.counted - m.absent), cell(m.absent, m.absent), t);
            return tr;
        }));
        if (!list.length) {
            const td = cell('No weeks yet.');
            td.colSpan = 8;
            const tr = el('tr');
            tr.appendChild(td);
            $('sw-rel-tbody').appendChild(tr);
        } else {
            TableSort.attach($('sw-rel-table'), { state: relSort }).apply();
            QuickSearch.apply('sw-rel-search');
        }
        $('sw-lineup').style.display = 'none';
        $('sw-reliability').style.display = '';
        $('sw-rel-label').textContent = 'Lineup';
    }

    function showLineup() {
        $('sw-lineup').style.display = '';
        $('sw-reliability').style.display = 'none';
        $('sw-rel-label').textContent = 'Reliability';
    }

    // ---- Bans ----

    let bans = [];
    const banSort = { col: 'from', asc: false };

    function banStatus(b) {
        return b.to < cfg.today ? 'Expired' : b.from > cfg.today ? 'Upcoming' : 'Active';
    }

    function renderBans() {
        const old = $('sw-ban-old').checked;
        const list = bans.filter(b => old || banStatus(b) !== 'Expired');
        $('sw-ban-tbody').replaceChildren(...list.map(b => {
            const tr = el('tr');
            tr.dataset.search = b.member_name + ' ' + b.reason;
            const kinds = el('td');
            const names = [b.desert && 'Desert Storm', b.canyon && 'Canyon Storm'].filter(Boolean);
            names.forEach((n, i) => { if (i) kinds.append(', '); kinds.appendChild(el('span', '', n)); });
            const del = el('td');
            const btn = el('button', 'btn btn-danger btn-sm', 'Delete');
            btn.type = 'button';
            btn.addEventListener('click', async () => {
                if (!await showConfirm('Delete this ban?', 'Delete')) return;
                const res = await fetch(`/api/storm-bans/${b.id}`, { method: 'DELETE' });
                if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
                bansChanged();
            });
            del.appendChild(btn);
            const reason = cell(b.reason);
            reason.setAttribute('translate', 'yes');
            tr.append(cell(b.member_name), kinds, cell(dateText(b.from), b.from), cell(dateText(b.to), b.to), cell(banStatus(b)), reason, del);
            return tr;
        }));
        if (!list.length) {
            const td = cell('No bans.');
            td.colSpan = 7;
            const tr = el('tr');
            tr.appendChild(td);
            $('sw-ban-tbody').appendChild(tr);
            return;
        }
        TableSort.attach($('sw-ban-table'), { state: banSort }).apply();
        QuickSearch.apply('sw-ban-search');
    }

    async function loadBans() {
        const res = await fetch('/api/storm-bans');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        bans = await res.json();
        renderBans();
    }

    async function bansChanged() {
        await loadBans();
        if (week && await save()) load(week.id);
    }

    function banEnd() {
        const days = Number($('sw-ban-length').value);
        if (days && $('sw-ban-from').value) $('sw-ban-to').value = addDays($('sw-ban-from').value, days - 1);
    }

    async function openBans() {
        const res = await fetch('/api/members');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const pick = $('sw-ban-member');
        const none = el('option', '', '');
        none.value = '';
        pick.replaceChildren(none, ...(await res.json()).filter(m => m.rank !== 'EX')
            .sort((a, b) => a.name.localeCompare(b.name)).map(m => {
                const o = el('option', '', m.name);
                o.value = m.id;
                return o;
            }));
        $('sw-ban-from').value = cfg.today;
        banEnd();
        open('sw-ban-modal');
        loadBans();
    }

    async function addBan(e) {
        e.preventDefault();
        const res = await fetch('/api/storm-bans', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                member_id: Number($('sw-ban-member').value), from: $('sw-ban-from').value, to: $('sw-ban-to').value,
                desert: $('sw-ban-desert').checked, canyon: $('sw-ban-canyon').checked, reason: $('sw-ban-reason').value,
            }),
        });
        if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
        $('sw-ban-member').value = '';
        $('sw-ban-reason').value = '';
        showToast('Ban added.');
        bansChanged();
    }

    // ---- Wiring ----

    document.addEventListener('DOMContentLoaded', () => {
        $('sw-prev').addEventListener('click', () => step(-1));
        $('sw-next').addEventListener('click', () => step(1));
        if (MANAGE) {
            $('sw-new').addEventListener('click', openNew);
            $('sw-notes').addEventListener('click', openNotes);
            $('sw-week-form').addEventListener('submit', submitWeek);
            $('sw-apply').addEventListener('click', toggleApplied);
            $('sw-delete').addEventListener('click', deleteWeek);
            $('sw-hive-plan').addEventListener('change', compareHive);
            $('sw-rel').addEventListener('click', () => {
                if ($('sw-reliability').style.display === 'none') showReliability();
                else showLineup();
            });
            $('sw-bans').addEventListener('click', openBans);
            $('sw-ban-form').addEventListener('submit', addBan);
            $('sw-ban-old').addEventListener('change', renderBans);
            $('sw-ban-from').addEventListener('change', banEnd);
            $('sw-ban-length').addEventListener('change', banEnd);
            $('sw-ban-to').addEventListener('change', () => { $('sw-ban-length').value = ''; });
            document.querySelectorAll('.sw-close').forEach(b => b.addEventListener('click', () => close(b.closest('.modal'))));
            QuickSearch.attach({ input: 'sw-rel-search', container: 'sw-rel-tbody', rows: 'tr', emptyText: 'No members match your search.' });
            QuickSearch.attach({ input: 'sw-ban-search', container: 'sw-ban-tbody', rows: 'tr', emptyText: 'No members match your search.' });
            window.addEventListener('beforeunload', e => { if (dirty || saving) e.preventDefault(); });
        }
        wireMap();
        load();
    });
})();
