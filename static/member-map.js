// Member map: member pins over a world map drawn on a canvas. Nothing is loaded from a map
// provider, so nobody outside learns who looks at it. world-map.json is Natural Earth 1:50m
// as TopoJSON (from the world-atlas package), countries keyed by ISO code.
document.addEventListener('DOMContentLoaded', () => {
    'use strict';
    const cfg = document.getElementById('mmap-config').dataset;
    const CAN_MANAGE = cfg.canManage === 'true';
    const $ = id => document.getElementById(id);
    const box = $('mmap'), canvas = $('mmap-canvas'), layer = $('mmap-markers');
    const MIN_WIDTH = 0.9, MAX_SCALE = 260000;   // world widths on screen; px per world width
    const JOIN = 42;                              // pins closer than this many px become one

    let members = [], placeCountries = [], world = null;
    let sort = { key: 'name', dir: 1 };
    const view = { x: 0.53, y: 0.33, scale: 3000 };   // the map point in the middle, 0..1

    // ---- Projection (Web Mercator, the world as a unit square) ----
    const mercX = lon => (lon + 180) / 360;
    const mercY = lat => {
        const s = Math.sin(Math.max(-85, Math.min(85, lat)) * Math.PI / 180);
        return 0.5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI);
    };

    // TopoJSON: delta-coded shared arcs, so each border is stored and drawn once.
    function buildWorld(topo) {
        const [kx, ky] = topo.transform.scale, [tx, ty] = topo.transform.translate;
        const arcs = topo.arcs.map(arc => {
            let x = 0, y = 0;
            return arc.map(([dx, dy]) => { x += dx; y += dy; return [mercX(x * kx + tx), mercY(y * ky + ty)]; });
        });
        const borders = new Path2D(), land = new Path2D(), countries = new Map();
        arcs.forEach(a => a.forEach(([x, y], i) => (i ? borders.lineTo(x, y) : borders.moveTo(x, y))));
        topo.objects.countries.geometries.forEach(g => {
            const polys = g.type === 'Polygon' ? [g.arcs] : g.type === 'MultiPolygon' ? g.arcs : [];
            const path = new Path2D();
            let best = null;
            polys.forEach(rings => rings.forEach((ring, ri) => {
                const pts = [];
                ring.forEach(i => {
                    const a = i < 0 ? arcs[~i].slice().reverse() : arcs[i];
                    pts.push(...(pts.length ? a.slice(1) : a));
                });
                pts.forEach(([x, y], i) => (i ? path.lineTo(x, y) : path.moveTo(x, y)));
                path.closePath();
                if (ri) return;
                // The middle of the largest part stands for "somewhere in this country".
                let area = 0, cx = 0, cy = 0;
                for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
                    const f = pts[j][0] * pts[i][1] - pts[i][0] * pts[j][1];
                    area += f; cx += (pts[j][0] + pts[i][0]) * f; cy += (pts[j][1] + pts[i][1]) * f;
                }
                if (area && (!best || Math.abs(area) > best.size)) best = { size: Math.abs(area), x: cx / (3 * area), y: cy / (3 * area) };
            }));
            land.addPath(path);
            if (g.id) countries.set(g.id, { path, middle: best });
        });
        return { borders, land, countries };
    }

    // ---- Words ----
    const names = new Intl.DisplayNames([window.I18n ? I18n.lang : 'en'], { type: 'region' });
    const countryName = code => { try { return names.of(code) || code; } catch (_) { return code; } };
    const flag = code => String.fromCodePoint(...[...code].map(c => 0x1F1E6 + c.charCodeAt(0) - 65));
    const precision = m => (!m.place ? 'Country only' : m.postcode ? 'Postcode area' : 'Town');
    const placed = () => members.filter(m => m.country);

    // ---- Pins ----
    function face(m) {
        const f = document.createElement('span');
        f.className = 'mmap-face mmap-rank-' + m.rank + (m.place ? '' : ' is-country');
        const initial = ([...m.name.trim()][0] || '?').toUpperCase();
        if (m.photo_url) f.appendChild(buildPlayerAvatar(m.photo_url, m.photo_failover, { className: '', onFail: () => { f.textContent = initial; } }));
        else f.textContent = initial;
        return noTranslate(f);
    }

    function point(m) {
        if (m.lat != null) return { x: mercX(m.lon), y: mercY(m.lat) };
        const c = world && world.countries.get(m.country);
        return c && c.middle;
    }

    function clusters() {
        const out = [];
        placed().map(m => ({ m, p: point(m) })).filter(e => e.p)
            .sort((a, b) => b.m.rank.localeCompare(a.m.rank))
            .forEach(({ m, p }) => {
                let c = out.find(o => Math.hypot(o.x - p.x, o.y - p.y) * view.scale < JOIN);
                if (!c) { c = { x: p.x, y: p.y, items: [] }; out.push(c); }
                c.items.push({ m, p });
            });
        return out;
    }

    let pins = [], pop = null;

    function buildPins() {
        closePop();
        pins = clusters().map(c => {
            const b = document.createElement('button');
            b.type = 'button';
            b.className = 'mmap-pin' + (c.items.length === 1 ? ' is-single' : '');
            b.setAttribute('aria-label', c.items.map(e => e.m.name).join(', '));
            b.title = c.items.length < 4 ? c.items.map(e => e.m.name).join(', ') : '';
            c.items.slice(0, 3).forEach(e => b.appendChild(face(e.m)));
            if (c.items.length > 1) {
                const n = document.createElement('span');
                n.className = 'mmap-badge';
                n.textContent = c.items.length;
                b.appendChild(n);
            }
            b.addEventListener('click', () => openPin(c));
            return { c, node: b };
        });
        layer.replaceChildren(...pins.map(p => p.node));
    }

    const toScreen = p => ({
        x: (p.x - view.x) * view.scale + box.clientWidth / 2,
        y: (p.y - view.y) * view.scale + box.clientHeight / 2,
    });

    function openPin(c) {
        const apart = c.items.some(e => Math.hypot(e.p.x - c.items[0].p.x, e.p.y - c.items[0].p.y) * MAX_SCALE > JOIN);
        if (apart) { fit(c.items.map(e => e.p), MAX_SCALE); return; }
        closePop();
        const list = document.createElement('div');
        list.className = 'mmap-pop';
        c.items.forEach(({ m }) => {
            const row = document.createElement('div'), name = document.createElement('strong'), where = document.createElement('small');
            name.textContent = m.name + ' · ' + m.rank;
            where.textContent = (m.place ? m.place + ', ' : '') + countryName(m.country);
            row.append(name, where);
            list.appendChild(row);
        });
        pop = { c, node: list };
        layer.appendChild(list);
        draw();
    }
    function closePop() { if (pop) { pop.node.remove(); pop = null; } }

    // ---- Drawing ----
    let queued = false;
    function draw() {
        if (queued) return;
        queued = true;
        requestAnimationFrame(() => { queued = false; paint(); });
    }

    function paint() {
        const w = box.clientWidth, h = box.clientHeight, dpr = window.devicePixelRatio || 1;
        if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
            canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
        }
        const ctx = canvas.getContext('2d'), css = getComputedStyle(box), color = n => css.getPropertyValue(n).trim();
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        if (world) {
            const s = view.scale * dpr;
            ctx.setTransform(s, 0, 0, s, canvas.width / 2 - view.x * s, canvas.height / 2 - view.y * s);
            ctx.fillStyle = color('--color-card');
            ctx.fill(world.land, 'evenodd');
            const home = [...new Set(placed().map(m => m.country))].map(c => world.countries.get(c)).filter(Boolean);
            ctx.fillStyle = color('--color-accent-bg');
            home.forEach(c => ctx.fill(c.path, 'evenodd'));
            ctx.lineJoin = 'round';
            ctx.lineWidth = 1 / view.scale;
            ctx.strokeStyle = color('--color-text-muted');
            ctx.stroke(world.borders);
            ctx.strokeStyle = color('--color-accent');
            home.forEach(c => ctx.stroke(c.path));
        }
        pins.forEach(({ c, node }) => {
            const p = toScreen(c);
            node.style.left = p.x + 'px'; node.style.top = p.y + 'px';
        });
        if (pop) {
            const p = toScreen(pop.c), n = pop.node;
            n.style.left = Math.max(8, Math.min(w - n.offsetWidth - 8, p.x - n.offsetWidth / 2)) + 'px';
            n.style.top = (p.y + 28 + n.offsetHeight > h ? Math.max(8, p.y - 28 - n.offsetHeight) : p.y + 28) + 'px';
        }
    }

    function clamp() {
        view.scale = Math.max(box.clientWidth * MIN_WIDTH, Math.min(MAX_SCALE, view.scale));
        view.x = Math.max(0, Math.min(1, view.x));
        view.y = Math.max(0, Math.min(1, view.y));
    }

    // Zoom keeping the map point under (px, py) in place; the middle by default.
    function zoom(factor, px, py) {
        const dx = (px == null ? 0 : px - box.clientWidth / 2), dy = (py == null ? 0 : py - box.clientHeight / 2);
        const x = view.x + dx / view.scale, y = view.y + dy / view.scale;
        view.scale *= factor;
        clamp();
        view.x = x - dx / view.scale; view.y = y - dy / view.scale;
        clamp();
        buildPins();
        draw();
    }

    function fit(points, maxScale) {
        if (!points.length) return;
        const xs = points.map(p => p.x), ys = points.map(p => p.y);
        const x0 = Math.min(...xs), x1 = Math.max(...xs), y0 = Math.min(...ys), y1 = Math.max(...ys);
        view.x = (x0 + x1) / 2; view.y = (y0 + y1) / 2;
        view.scale = Math.min(maxScale, (box.clientWidth - 160) / (x1 - x0 || 1e-9), (box.clientHeight - 140) / (y1 - y0 || 1e-9));
        clamp();
        buildPins();
        draw();
    }
    const fitMembers = () => fit(placed().map(point).filter(Boolean), 12000);

    // ---- Moving: one pointer drags, two pinch, the wheel zooms ----
    const down = new Map();
    let pinch = 0;
    const gap = () => { const [a, b] = [...down.values()]; return Math.hypot(a.x - b.x, a.y - b.y); };
    box.addEventListener('pointerdown', e => {
        if (e.target.closest('button, a, .mmap-pop')) return;
        closePop();
        down.set(e.pointerId, { x: e.clientX, y: e.clientY });
        box.setPointerCapture(e.pointerId);
        box.classList.add('is-dragging');
        if (down.size === 2) pinch = gap();
    });
    box.addEventListener('pointermove', e => {
        const p = down.get(e.pointerId);
        if (!p) return;
        view.x -= (e.clientX - p.x) / down.size / view.scale;
        view.y -= (e.clientY - p.y) / down.size / view.scale;
        p.x = e.clientX; p.y = e.clientY;
        clamp();
        if (down.size === 2) {
            const g = gap(), r = box.getBoundingClientRect(), [a, b] = [...down.values()];
            if (pinch && g) zoom(g / pinch, (a.x + b.x) / 2 - r.left, (a.y + b.y) / 2 - r.top);
            pinch = g;
        }
        draw();
    });
    const up = e => { down.delete(e.pointerId); pinch = 0; if (!down.size) box.classList.remove('is-dragging'); };
    box.addEventListener('pointerup', up);
    box.addEventListener('pointercancel', up);
    box.addEventListener('wheel', e => {
        if (e.target.closest('.mmap-pop')) return;
        e.preventDefault();
        const r = box.getBoundingClientRect();
        zoom(Math.exp(-Math.max(-120, Math.min(120, e.deltaY)) * 0.003), e.clientX - r.left, e.clientY - r.top);
    }, { passive: false });

    $('mmap-in').addEventListener('click', () => zoom(1.6));
    $('mmap-out').addEventListener('click', () => zoom(1 / 1.6));
    $('mmap-fit').addEventListener('click', fitMembers);
    $('mmap-world').addEventListener('click', () => { view.x = 0.5; view.y = 0.42; view.scale = 1; clamp(); buildPins(); draw(); });
    if (!box.requestFullscreen) $('mmap-full').remove();
    else $('mmap-full').addEventListener('click', () => (document.fullscreenElement ? document.exitFullscreen() : box.requestFullscreen()));
    new ResizeObserver(() => { clamp(); draw(); }).observe(box);
    new MutationObserver(draw).observe(document.documentElement, { attributes: true, attributeFilter: ['class', 'data-theme'] });
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', draw);

    // ---- List ----
    const sortValue = (m, key) => (key === 'land' ? countryName(m.country) : key === 'precision' ? precision(m) : m[key]);

    function renderList() {
        const list = placed().sort((a, b) => sort.dir *
            (sortValue(a, sort.key).localeCompare(sortValue(b, sort.key), undefined, { sensitivity: 'base' }) || 0) || a.name.localeCompare(b.name));
        const rows = list.map(m => {
            const tr = document.createElement('tr');
            tr.dataset.search = m.name + ' ' + m.place + ' ' + countryName(m.country);
            const cell = (...kids) => { const td = document.createElement('td'); td.append(...kids); tr.appendChild(td); return td; };
            const label = document.createElement('span');
            label.textContent = m.name;
            cell(face(m), label).dataset.exportText = m.name;
            const rank = document.createElement('span');
            rank.className = 'member-rank rank-' + m.rank;
            rank.textContent = m.rank;
            cell(rank);
            cell(m.place || '—').title = m.postcode;
            cell(flag(m.country) + ' ' + countryName(m.country)).dataset.exportText = countryName(m.country);
            cell(precision(m));
            if (CAN_MANAGE) cell(rowActionBtn('btn btn-secondary btn-sm', 'pencil', 'Edit', () => openModal(m)));
            return tr;
        });
        if (!rows.length) {
            const tr = document.createElement('tr'), td = document.createElement('td');
            td.colSpan = CAN_MANAGE ? 6 : 5;
            td.textContent = 'Nobody is on the map yet.';
            tr.appendChild(td);
            rows.push(tr);
        }
        $('mmap-tbody').replaceChildren(...rows);
        $('mmap-count').textContent = list.length + ' of ' + members.length + ' members on the map';
        document.querySelectorAll('#mmap-table th[data-sort]').forEach(th =>
            th.setAttribute('aria-sort', th.dataset.sort !== sort.key ? 'none' : sort.dir > 0 ? 'ascending' : 'descending'));
        QuickSearch.apply('mmap-search');
    }
    document.querySelectorAll('#mmap-table th[data-sort]').forEach(th => th.addEventListener('click', () => {
        sort = { key: th.dataset.sort, dir: sort.key === th.dataset.sort ? -sort.dir : 1 };
        renderList();
    }));
    QuickSearch.attach({ input: 'mmap-search', container: 'mmap-tbody', rows: 'tr', emptyText: 'No members match your search.' });

    // ---- Data ----
    async function request(url, opts) {
        const r = await fetch(url, opts);
        if (!r.ok) throw new Error((await r.text()).trim() || 'Something went wrong');
        return r.status === 204 ? null : r.json();
    }
    async function load() {
        const d = await request('/api/member-map');
        members = d.members; placeCountries = d.place_countries;
        renderList();
        buildPins();
        draw();
    }

    // ---- Editing ----
    let picked = null, asked = 0, timer = 0;

    function hint(text) {
        const p = document.createElement('p');
        p.textContent = text;
        $('mmap-hits').replaceChildren(...(text ? [p] : []));
    }
    function countryChanged() {
        picked = null;
        $('mmap-place').value = '';
        const known = placeCountries.includes($('mmap-country').value);
        $('mmap-place').disabled = !known;
        hint(known || !$('mmap-country').value ? '' : 'For this country the map can only show the country itself.');
    }
    // The directory is this app's own, so searching while typing costs nobody anything.
    async function searchPlaces() {
        const q = $('mmap-place').value.trim(), turn = ++asked;
        if (q.length < 2) { hint(''); return; }
        let hits;
        try {
            hits = await request('/api/member-map/places?country=' + encodeURIComponent($('mmap-country').value) + '&q=' + encodeURIComponent(q));
        } catch (e) { if (turn === asked) hint(e.message); return; }
        if (turn !== asked) return;
        if (!hits.length) { hint('No place found.'); return; }
        $('mmap-hits').replaceChildren(...hits.map(h => {
            const b = document.createElement('button');
            b.type = 'button';
            b.textContent = (h.postcode ? h.postcode + ' ' : '') + h.name;
            b.addEventListener('click', () => {
                picked = h;
                $('mmap-place').value = b.textContent;
                [...$('mmap-hits').children].forEach(x => x.classList.toggle('is-picked', x === b));
            });
            return b;
        }));
    }
    const option = (value, text) => new Option(text, value);

    function openModal(m) {
        clearFieldError($('mmap-place'));
        $('mmap-member').replaceChildren(option('', '—'), ...members.map(x => option(x.id, x.name)));
        $('mmap-member').value = m ? m.id : '';
        $('mmap-member').disabled = !!m;
        const codes = [...new Set([...(world ? world.countries.keys() : []), ...placeCountries])]
            .sort((a, b) => placeCountries.includes(b) - placeCountries.includes(a) || countryName(a).localeCompare(countryName(b)));
        $('mmap-country').replaceChildren(option('', '—'), ...codes.map(c => option(c, countryName(c))));
        $('mmap-country').value = m ? m.country : '';
        countryChanged();
        if (m && m.place) {
            picked = { postcode: m.postcode, name: m.place };
            $('mmap-place').value = (m.postcode ? m.postcode + ' ' : '') + m.place;
        }
        $('mmap-remove').style.display = m ? '' : 'none';
        $('mmap-modal').style.display = 'flex';
    }
    const closeModal = () => { $('mmap-modal').style.display = ''; };

    if (CAN_MANAGE) {
        $('mmap-add').addEventListener('click', () => openModal(null));
        $('mmap-cancel').addEventListener('click', closeModal);
        $('mmap-country').addEventListener('change', countryChanged);
        $('mmap-member').addEventListener('change', () => {
            const m = members.find(x => x.id === Number($('mmap-member').value));
            if (m && m.country) openModal(m);
        });
        $('mmap-place').addEventListener('input', () => { picked = null; clearTimeout(timer); timer = setTimeout(searchPlaces, 200); });
        $('mmap-form').addEventListener('submit', async e => {
            e.preventDefault();
            clearFieldError($('mmap-place'));
            if ($('mmap-place').value.trim() && !picked) { setFieldError($('mmap-place'), 'Pick a place from the list'); return; }
            try {
                await request('/api/member-map/' + $('mmap-member').value, {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ country: $('mmap-country').value, postcode: picked ? picked.postcode : '', place: picked ? picked.name : '' }),
                });
                closeModal();
                showToast('Saved.');
                await load();
            } catch (err) { showToast(err.message, 'error'); }
        });
        $('mmap-remove').addEventListener('click', async () => {
            if (!await showConfirm('Take this member off the map?', 'Remove')) return;
            try {
                await request('/api/member-map/' + $('mmap-member').value, { method: 'DELETE' });
                closeModal();
                await load();
            } catch (err) { showToast(err.message, 'error'); }
        });
    }

    Promise.all([load(), request(cfg.world).then(t => { world = buildWorld(t); })])
        .then(() => { buildPins(); fitMembers(); draw(); })
        .catch(err => showToast(err.message, 'error'));
});
