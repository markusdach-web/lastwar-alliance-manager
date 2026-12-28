// Hive planner: bases and buildings on a tile grid around a centre. The board and the
// exported picture come from the same draw function.
(() => {
    const CAN_MANAGE = document.getElementById('hive-config').dataset.canManage === 'true';
    const $ = (id) => document.getElementById(id);
    const board = $('hive-board');
    const BASE = 3;   // a base covers 3x3 tiles
    const REACH = 60; // the server's limit, in tiles from the centre

    // The picture's own colours: the same in light and dark mode, as it is shared as a PNG.
    const INK = {
        ground: '#3f6b4f', line: 'rgba(255,255,255,0.07)', row: 'rgba(255,255,255,0.17)', axis: 'rgba(255,255,255,0.35)',
        title: '#ffffff', pick: '#ffd84d', building: '#4b4f63', reserved: 'rgba(255,255,255,0.12)', text: '#ffffff',
        R5: '#b3402f', R4: '#b06a14', R3: '#2f5fa8', R2: '#3b7a74', R1: '#5d6473', EX: '#33363f',
    };

    let members = new Map();
    let plans = [];
    let plan = null;     // {id, name, center_x, center_y, y_up, version, items}
    let picked = null;   // an item on the plan, or one waiting to be placed
    let history = [];
    let dirty = false;
    let zoom = Math.max(14, Math.min(30, Math.round(window.innerWidth / 55)));
    let view = null;     // visible tiles: {x0, y0, x1, y1}

    async function api(url, method = 'GET', body) {
        const res = await fetch(url, {
            method,
            headers: body ? { 'Content-Type': 'application/json' } : undefined,
            body: body ? JSON.stringify(body) : undefined,
        });
        if (!res.ok) throw new Error((await res.text()).trim() || 'Request failed');
        return res.status === 204 ? null : res.json();
    }

    const half = (it) => (it.size - 1) / 2;
    const overlaps = (a, b) => Math.abs(a.x - b.x) <= half(a) + half(b) && Math.abs(a.y - b.y) <= half(a) + half(b);
    const nameOf = (it) => it.kind === 'member'
        ? (members.get(it.member_id)?.name || 'Unknown')
        : (it.label || (it.kind === 'reserved' ? 'Reserved' : 'Building'));

    function coords(it) {
        if (plan.center_x == null) return { x: it.x, y: it.y };
        return { x: plan.center_x + it.x, y: plan.center_y + (plan.y_up ? -it.y : it.y) };
    }

    // ── Changing the plan ───────────────────────────────────────────────────

    function snapshot() {
        history.push(JSON.stringify(plan));
        if (history.length > 50) history.shift();
        dirty = true;
    }

    function refresh() {
        view = bounds();
        draw();
        renderList();
        renderTable();
        renderPicked();
        if (!CAN_MANAGE) return;
        $('hive-save').disabled = !plan || !dirty;
        $('hive-undo').disabled = !history.length;
        ['hive-copy', 'hive-edit', 'hive-delete', 'hive-add-building', 'hive-add-reserved', 'hive-arrange']
            .forEach((id) => { $(id).disabled = !plan; });
    }

    // Puts an item (already on the plan or not) on a tile. A base dropped on another base
    // swaps with it, or sends it back to the list when the dropped one came from there.
    function place(item, tile) {
        const step = $('hive-snap').checked ? BASE : 1;
        const spot = { ...item, x: Math.round(tile.x / step) * step, y: Math.round(tile.y / step) * step };
        const onPlan = plan.items.includes(item);
        const others = plan.items.filter((o) => o !== item);
        // On a base's own tile the target is that base, whatever the snap says.
        const under = item.kind === 'member'
            && others.find((o) => o.kind === 'member' && overlaps(o, { x: Math.round(tile.x), y: Math.round(tile.y), size: 1 }));
        if (under) { spot.x = under.x; spot.y = under.y; }
        if (Math.abs(spot.x) > REACH || Math.abs(spot.y) > REACH) {
            showToast('That is too far from the centre.', 'error');
            return false;
        }
        if (others.some((o) => o !== under && overlaps(o, spot))) {
            showToast('Not enough room there.', 'error');
            return false;
        }
        if (onPlan && spot.x === item.x && spot.y === item.y) return false;
        snapshot();
        if (under) {
            if (onPlan) { under.x = item.x; under.y = item.y; }
            else plan.items.splice(plan.items.indexOf(under), 1);
        }
        item.x = spot.x;
        item.y = spot.y;
        if (!onPlan) plan.items.push(item);
        return true;
    }

    function removePicked() {
        if (!picked || !plan.items.includes(picked)) return;
        snapshot();
        plan.items.splice(plan.items.indexOf(picked), 1);
        picked = null;
        refresh();
    }

    // The strongest members take the occupied spots nearest the centre; the spots stay.
    function arrange() {
        const bases = plan.items.filter((it) => it.kind === 'member');
        if (bases.length < 2) return;
        snapshot();
        const spots = bases.map((it) => ({ x: it.x, y: it.y })).sort((a, b) => Math.hypot(a.x, a.y) - Math.hypot(b.x, b.y));
        const power = (it) => members.get(it.member_id)?.total || 0;
        [...bases].sort((a, b) => power(b) - power(a)).forEach((it, i) => Object.assign(it, spots[i]));
        refresh();
    }

    // ── Drawing ─────────────────────────────────────────────────────────────

    function bounds(pad = 4, least = 12) {
        const b = { x0: -least, y0: -least, x1: least, y1: least };
        (plan?.items || []).forEach((it) => {
            b.x0 = Math.min(b.x0, it.x - half(it) - pad);
            b.x1 = Math.max(b.x1, it.x + half(it) + pad);
            b.y0 = Math.min(b.y0, it.y - half(it) - pad);
            b.y1 = Math.max(b.y1, it.y + half(it) + pad);
        });
        return b;
    }

    function fitText(ctx, text, width, size, weight) {
        for (; size > 7; size -= 0.5) {
            ctx.font = `${weight} ${size}px system-ui, sans-serif`;
            if (ctx.measureText(text).width <= width) break;
        }
    }

    function paint(ctx, b, px, opts) {
        const X = (x) => (x - b.x0) * px;
        const Y = (y) => (y - b.y0) * px + opts.top;
        const w = (b.x1 - b.x0 + 1) * px, h = (b.y1 - b.y0 + 1) * px;
        ctx.fillStyle = INK.ground;
        ctx.fillRect(0, 0, w, h + opts.top);
        if (opts.top) {
            ctx.fillStyle = INK.title;
            ctx.textAlign = 'left';
            ctx.textBaseline = 'middle';
            fitText(ctx, opts.title, w - px * 2, opts.top * 0.42, 700);
            ctx.fillText(opts.title, px, opts.top / 2);
        }
        // Tile lines; every third one, where the rows of bases meet, is stronger.
        for (let x = b.x0; x <= b.x1; x++) {
            ctx.fillStyle = (((x - 2) % 3) + 3) % 3 === 0 ? INK.row : INK.line;
            ctx.fillRect(X(x), opts.top, 1, h);
        }
        for (let y = b.y0; y <= b.y1; y++) {
            ctx.fillStyle = (((y - 2) % 3) + 3) % 3 === 0 ? INK.row : INK.line;
            ctx.fillRect(0, Y(y), w, 1);
        }
        ctx.strokeStyle = INK.axis;
        ctx.lineWidth = 1.5;
        ctx.strokeRect(X(-1), Y(-1), px * 3, px * 3);

        const mode = $('hive-line').value;
        (plan?.items || []).forEach((it) => {
            const left = X(it.x - half(it)) + 1.5, top = Y(it.y - half(it)) + 1.5, side = it.size * px - 3;
            const m = members.get(it.member_id);
            ctx.fillStyle = it.kind === 'member' ? (INK[m?.rank] || INK.R1) : INK[it.kind];
            ctx.beginPath();
            ctx.roundRect(left, top, side, side, px * 0.25);
            ctx.fill();
            if (opts.picked === it) {
                ctx.strokeStyle = INK.pick;
                ctx.lineWidth = 3;
                ctx.stroke();
            }
            let second = '';
            if (mode === 'pos') { const c = coords(it); second = `${c.x} / ${c.y}`; }
            else if (m && mode !== 'none' && m[mode]) second = formatCompact(m[mode]);
            const mid = top + side / 2;
            ctx.fillStyle = INK.text;
            ctx.textAlign = 'center';
            ctx.textBaseline = 'middle';
            fitText(ctx, nameOf(it), side - 4, px * 0.62, 700);
            ctx.fillText(nameOf(it), left + side / 2, second ? mid - px * 0.4 : mid, side - 4);
            if (second) {
                fitText(ctx, second, side - 4, px * 0.55, 400);
                ctx.fillText(second, left + side / 2, mid + px * 0.5, side - 4);
            }
        });
    }

    function draw() {
        const dpr = window.devicePixelRatio || 1;
        const w = (view.x1 - view.x0 + 1) * zoom, h = (view.y1 - view.y0 + 1) * zoom;
        board.width = w * dpr;
        board.height = h * dpr;
        board.style.width = w + 'px';
        board.style.height = h + 'px';
        const ctx = board.getContext('2d');
        ctx.scale(dpr, dpr);
        paint(ctx, view, zoom, { top: 0, picked });
    }

    function exportPNG() {
        const b = bounds(1, 1), px = 44, top = 90;
        const c = document.createElement('canvas');
        c.width = (b.x1 - b.x0 + 1) * px;
        c.height = (b.y1 - b.y0 + 1) * px + top;
        paint(c.getContext('2d'), b, px, { top, title: plan.name });
        c.toBlob((blob) => {
            if (!blob) { showToast('The image could not be created.', 'error'); return; }
            const a = document.createElement('a');
            a.href = URL.createObjectURL(blob);
            a.download = plan.name.replace(/[^\p{L}\p{N}._-]+/gu, '_') + '.png';
            a.click();
            setTimeout(() => URL.revokeObjectURL(a.href), 10000);
        }, 'image/png');
    }

    // ── Side panel and table ────────────────────────────────────────────────

    function renderList() {
        if (!CAN_MANAGE) return;
        const placed = new Set((plan?.items || []).map((it) => it.member_id));
        const free = [...members.values()].filter((m) => m.rank !== 'EX' && !placed.has(m.id)).sort((a, b) => b.total - a.total);
        $('hive-unplaced-count').textContent = `(${free.length})`;
        $('hive-list').replaceChildren(...free.map((m) => {
            const btn = document.createElement('button');
            btn.type = 'button';
            btn.dataset.search = m.name;
            btn.dataset.id = m.id;
            btn.classList.toggle('is-picked', picked?.member_id === m.id);
            const rank = document.createElement('span');
            rank.className = `member-rank rank-${m.rank}`;
            rank.textContent = m.rank;
            const power = document.createElement('small');
            power.textContent = m.total ? formatCompact(m.total) : '—';
            btn.append(rank, m.name, power);
            btn.addEventListener('click', () => {
                picked = picked?.member_id === m.id ? null : { kind: 'member', member_id: m.id, label: '', size: BASE };
                refresh();
            });
            return btn;
        }));
        QuickSearch.apply('hive-search');
    }

    function renderPicked() {
        if (!CAN_MANAGE) return;
        const box = $('hive-selected');
        box.replaceChildren();
        if (!plan) { box.textContent = 'Create a plan to start.'; return; }
        if (!picked) { box.textContent = 'Pick a name, or a base on the plan.'; return; }
        const title = document.createElement('strong');
        noTranslate(title).textContent = nameOf(picked);
        box.append(title);
        if (!plan.items.includes(picked)) { box.append(' – click its spot on the plan.'); return; }
        const c = coords(picked);
        box.append(` – ${c.x} / ${c.y}`);
        const fields = document.createElement('div');
        fields.className = 'hive-fields';
        if (picked.kind !== 'member') {
            const label = document.createElement('input');
            label.className = 'form-input';
            label.maxLength = 40;
            label.value = picked.label;
            label.placeholder = 'Label';
            label.setAttribute('aria-label', 'Label');
            label.addEventListener('change', () => { snapshot(); picked.label = label.value.trim(); refresh(); });
            const size = document.createElement('select');
            size.className = 'form-input';
            size.setAttribute('aria-label', 'Size');
            [1, 3, 5, 7, 9].forEach((n) => size.add(new Option(`${n}×${n}`, n, false, n === picked.size)));
            size.addEventListener('change', () => {
                const bigger = { ...picked, size: Number(size.value) };
                if (plan.items.some((o) => o !== picked && overlaps(o, bigger))) {
                    showToast('Not enough room there.', 'error');
                } else {
                    snapshot();
                    picked.size = bigger.size;
                }
                refresh();
            });
            fields.append(label, size);
        }
        const off = document.createElement('button');
        off.type = 'button';
        off.className = 'btn btn-secondary btn-sm';
        off.textContent = 'Take off the plan';
        off.addEventListener('click', removePicked);
        fields.append(off);
        box.append(fields);
    }

    function renderTable() {
        const rows = (plan?.items || []).filter((it) => it.kind === 'member')
            .sort((a, b) => nameOf(a).localeCompare(nameOf(b)))
            .map((it) => {
                const tr = document.createElement('tr');
                const c = coords(it);
                [nameOf(it), members.get(it.member_id)?.rank || '', c.x, c.y].forEach((v) => {
                    tr.insertCell().textContent = v;
                });
                return tr;
            });
        $('hive-tbody').replaceChildren(...rows);
    }

    // ── Pointer: mouse drags, touch taps ────────────────────────────────────

    function tileAt(e) {
        const r = board.getBoundingClientRect();
        return { x: (e.clientX - r.left) / zoom + view.x0 - 0.5, y: (e.clientY - r.top) / zoom + view.y0 - 0.5 };
    }
    const itemAt = (t) => plan?.items.find((it) => overlaps(it, { x: Math.round(t.x), y: Math.round(t.y), size: 1 }));

    // Follows a mouse drag with a label; `drop` runs only if the mouse really moved.
    function drag(e, text, drop) {
        const from = { x: e.clientX, y: e.clientY };
        let ghost = null;
        const move = (ev) => {
            if (!ghost && Math.hypot(ev.clientX - from.x, ev.clientY - from.y) < 5) return;
            if (!ghost) {
                ghost = noTranslate(document.createElement('div'));
                ghost.className = 'hive-ghost';
                ghost.textContent = text;
                document.body.append(ghost);
            }
            ghost.style.left = ev.clientX + 'px';
            ghost.style.top = ev.clientY + 'px';
        };
        const stop = (ev) => {
            document.removeEventListener('pointermove', move);
            document.removeEventListener('pointerup', stop);
            document.removeEventListener('pointercancel', stop);
            if (!ghost) return;
            ghost.remove();
            // The click that follows a drag must not act a second time.
            const swallow = (c) => { c.stopPropagation(); c.preventDefault(); };
            document.addEventListener('click', swallow, { capture: true, once: true });
            setTimeout(() => document.removeEventListener('click', swallow, { capture: true }), 0);
            const r = $('hive-scroll').getBoundingClientRect();
            const inside = ev.clientX >= r.left && ev.clientX <= r.right && ev.clientY >= r.top && ev.clientY <= r.bottom;
            if (ev.type === 'pointerup' && inside) drop(ev);
        };
        document.addEventListener('pointermove', move);
        document.addEventListener('pointerup', stop);
        document.addEventListener('pointercancel', stop);
    }

    function wireEditing() {
        board.addEventListener('pointerdown', (e) => {
            if (!plan || e.pointerType !== 'mouse' || e.button !== 0) return;
            const start = tileAt(e);
            const it = itemAt(start);
            if (!it) return;
            e.preventDefault();
            // Keep the grip: a base held by its corner lands by its middle.
            const dx = it.x - start.x, dy = it.y - start.y;
            drag(e, nameOf(it), (ev) => {
                const t = tileAt(ev);
                const over = itemAt(t);
                picked = it;
                place(it, over && over !== it ? t : { x: t.x + dx, y: t.y + dy });
                refresh();
            });
        });
        board.addEventListener('click', (e) => {
            if (!plan) return;
            const t = tileAt(e);
            const it = itemAt(t);
            if (picked && !plan.items.includes(picked)) {
                if (place(picked, t)) picked = null;
            } else if (it) {
                picked = it === picked ? null : it;
            } else if (picked) {
                if (place(picked, t)) picked = null;
            }
            refresh();
        });
        $('hive-list').addEventListener('pointerdown', (e) => {
            const btn = e.target.closest('button');
            if (!plan || !btn || e.pointerType !== 'mouse' || e.button !== 0) return;
            const m = members.get(Number(btn.dataset.id));
            drag(e, m.name, (ev) => {
                picked = null;
                place({ kind: 'member', member_id: m.id, label: '', size: BASE }, tileAt(ev));
                refresh();
            });
        });
        document.addEventListener('keydown', (e) => {
            if (e.target.closest('input, select, textarea, .modal')) return;
            if (e.key === 'Delete' || e.key === 'Backspace') removePicked();
            if (e.key === 'Escape' && picked) { picked = null; refresh(); }
        });
        $('hive-add-building').addEventListener('click', () => {
            picked = { kind: 'building', member_id: null, label: '', size: BASE };
            refresh();
        });
        $('hive-add-reserved').addEventListener('click', () => {
            picked = { kind: 'reserved', member_id: null, label: '', size: BASE };
            refresh();
        });
        $('hive-arrange').addEventListener('click', arrange);
        $('hive-undo').addEventListener('click', () => {
            if (!history.length) return;
            plan = JSON.parse(history.pop());
            dirty = history.length > 0 || dirty;
            picked = null;
            refresh();
        });
        $('hive-save').addEventListener('click', save);
        $('hive-new').addEventListener('click', async () => {
            if (!await mayLeave()) return;
            openModal('New plan', { name: '', center_x: null, center_y: null, y_up: true }, (v) => create({ ...v, items: [] }));
        });
        $('hive-copy').addEventListener('click', () => {
            openModal('Save as copy', { ...plan, name: `${plan.name} (copy)`.slice(0, 60) }, (v) => create({ ...v, items: plan.items }));
        });
        $('hive-edit').addEventListener('click', () => {
            openModal('Name and coordinates', plan, (v) => { snapshot(); Object.assign(plan, v); refresh(); });
        });
        $('hive-delete').addEventListener('click', async () => {
            if (!await showConfirm(`Delete the plan “${plan.name}”? This cannot be undone.`, 'Delete')) return;
            try {
                await api(`/api/hive/layouts/${plan.id}`, 'DELETE');
                dirty = false;
                await loadPlans();
                showToast('Plan deleted.');
            } catch (err) { showToast(err.message, 'error'); }
        });
        window.addEventListener('beforeunload', (e) => { if (dirty) e.preventDefault(); });
        QuickSearch.attach({ input: 'hive-search', container: 'hive-list', rows: 'button', emptyText: 'No members match your search.' });
    }

    // ── Loading and saving ──────────────────────────────────────────────────

    const mayLeave = async () => !dirty || showConfirm('Your unsaved changes will be lost.', 'Discard changes');

    let onModalOK = null;
    function openModal(title, v, done) {
        $('hive-modal-title').textContent = title;
        $('hive-name').value = v.name;
        $('hive-cx').value = v.center_x ?? '';
        $('hive-cy').value = v.center_y ?? '';
        $('hive-yup').checked = v.y_up;
        onModalOK = done;
        $('hive-modal').style.display = 'flex';
        $('hive-name').focus();
    }
    const closeModal = () => { $('hive-modal').style.display = ''; };

    function setupModal() {
        $('hive-modal-cancel').addEventListener('click', closeModal);
        $('hive-form').addEventListener('submit', async (e) => {
            e.preventDefault();
            const num = (id) => ($(id).value === '' ? null : Number($(id).value));
            const v = { name: $('hive-name').value.trim(), center_x: num('hive-cx'), center_y: num('hive-cy'), y_up: $('hive-yup').checked };
            clearFieldError($('hive-name'));
            clearFieldError($('hive-cy'));
            if (!v.name) { setFieldError($('hive-name'), 'Name is required.'); return; }
            if ((v.center_x === null) !== (v.center_y === null)) {
                setFieldError($('hive-cy'), 'Enter both coordinates, or neither.');
                return;
            }
            try {
                await onModalOK(v);
                closeModal();
            } catch (err) { showToast(err.message, 'error'); }
        });
    }

    async function create(body) {
        const res = await api('/api/hive/layouts', 'POST', body);
        dirty = false;
        await loadPlans(res.id);
        showToast('Plan saved.');
    }

    async function save() {
        $('hive-save').disabled = true;
        try {
            const res = await api(`/api/hive/layouts/${plan.id}`, 'PUT', plan);
            plan.version = res.version;
            dirty = false;
            history = [];
            const p = plans.find((q) => q.id === plan.id);
            if (p) p.name = plan.name;
            renderSelect();
            showToast('Plan saved.');
        } catch (err) { showToast(err.message, 'error', 7000); }
        refresh();
    }

    function renderSelect() {
        const sel = $('hive-select');
        sel.replaceChildren(...plans.map((p) => new Option(p.name, p.id)));
        if (!plans.length) sel.add(new Option('No plan yet', ''));
        sel.value = plan ? plan.id : '';
        sel.disabled = !plans.length;
        $('hive-png').disabled = !plan;
    }

    async function openPlan(id) {
        plan = id ? await api(`/api/hive/layouts/${id}`) : null;
        if (plan) plan.items = plan.items || [];
        history = [];
        dirty = false;
        picked = null;
        renderSelect();
        refresh();
        const s = $('hive-scroll');
        s.scrollLeft = (0.5 - view.x0) * zoom - s.clientWidth / 2;
        s.scrollTop = (0.5 - view.y0) * zoom - s.clientHeight / 2;
    }

    async function loadPlans(openID) {
        plans = await api('/api/hive/layouts');
        await openPlan(openID || plans[0]?.id);
    }

    document.addEventListener('DOMContentLoaded', async () => {
        $('hive-line').addEventListener('change', () => draw());
        document.addEventListener('numberstylechange', () => refresh());
        $('hive-in').addEventListener('click', () => { zoom = Math.min(48, zoom + 4); draw(); });
        $('hive-out').addEventListener('click', () => { zoom = Math.max(8, zoom - 4); draw(); });
        $('hive-png').addEventListener('click', exportPNG);
        $('hive-select').addEventListener('change', async (e) => {
            const id = e.target.value;
            if (!await mayLeave()) { renderSelect(); return; }
            openPlan(id).catch((err) => showToast(err.message, 'error'));
        });
        if (CAN_MANAGE) { wireEditing(); setupModal(); }
        try {
            members = new Map((await api('/api/hive/members')).map((m) => [m.id, m]));
            await loadPlans();
        } catch (err) { showToast(err.message, 'error'); }
    });
})();
