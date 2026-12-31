// The storm maps: each starter's position and the substitutes' bench, on maps drawn for this app (storm-map.svg for Desert
// Storm, canyon-map.svg for Canyon Storm).
// Pick a name, then a building; with a mouse, names can also be dragged. storm-weeks.js owns
// the data: it calls render() with the lineup and gets every change through onPlace (a new
// position) and onMove (between the starters and the bench).
(function () {
    'use strict';

    const NS = 'http://www.w3.org/2000/svg';
    const LABEL = 54;
    const BENCH = 'bench';                       // the drop target below the map
    const BENCH_COLS = 4, BENCH_LEFT = 300;      // the space its title takes
    const TONES = { good: '#2f9e44', mid: '#e0a100', low: '#d6336c' };

    // x, y: the building's middle on the drawing. top / foot: how far it reaches up and down.
    // room: height for names before they run into what lies below. The keys and names match
    // stormPosts on the server and the group planner (storm.js).
    // sub: when it opens. A post with places is a field beside the battle, not a building:
    // x, y is the middle of its top edge.
    const DESERT = [
        { id: 'info_center', name: 'Info Center', x: 430, y: 175, top: 140, foot: 66, points: 10, room: 120 },
        { id: 'field_hospital_3', name: 'Field Hospital III', x: 1200, y: 160, top: 85, foot: 72, points: 30, room: 150 },
        { id: 'arsenal', name: 'Arsenal', x: 800, y: 230, top: 135, foot: 90, points: 10, sub: 'from minute 10', room: 118 },
        { id: 'oil_refinery_1', name: 'Oil Refinery I', x: 215, y: 420, top: 110, foot: 76, points: 50, room: 210 },
        { id: 'field_hospital_4', name: 'Field Hospital IV', x: 1385, y: 455, top: 80, foot: 72, points: 30, room: 180 },
        { id: 'nuclear_silo', name: 'Nuclear Silo', x: 800, y: 640, top: 140, foot: 96, points: 80, sub: 'from minute 10', room: 160 },
        { id: 'field_hospital_1', name: 'Field Hospital I', x: 215, y: 845, top: 80, foot: 72, points: 30, room: 210 },
        { id: 'oil_refinery_2', name: 'Oil Refinery II', x: 1385, y: 880, top: 110, foot: 76, points: 50, room: 210 },
        { id: 'mercenary_factory', name: 'Mercenary Factory', x: 800, y: 1075, top: 135, foot: 92, points: 10, sub: 'from minute 10', room: 240 },
        { id: 'field_hospital_2', name: 'Field Hospital II', x: 400, y: 1240, top: 80, foot: 72, points: 30, room: 120 },
        { id: 'science_hub', name: 'Science Hub', x: 1200, y: 1240, top: 120, foot: 68, points: 10, room: 120 },
    ];

    // Points and opening times come from public guides; which side carries I and which II is ours.
    const CANYON = [
        { id: 'data_center_1', name: 'Data Center I', x: 500, y: 190, top: 100, foot: 80, points: 20, room: 140 },
        { id: 'data_center_2', name: 'Data Center II', x: 1400, y: 190, top: 100, foot: 80, points: 20, room: 140 },
        { id: 'power_tower', name: 'Power Tower', x: 950, y: 390, top: 175, foot: 90, points: 50, room: 188 },
        { id: 'serum_factory_1', name: 'Serum Factory I', x: 500, y: 640, top: 105, foot: 80, points: 20, sub: 'opens later', room: 160 },
        { id: 'defense_system_2', name: 'Defense System II', x: 1400, y: 640, top: 115, foot: 80, points: 20, sub: 'opens later', room: 160 },
        { id: 'virus_lab', name: 'Virus Lab', x: 950, y: 880, top: 135, foot: 104, points: 120, sub: 'opens last', room: 300 },
        { id: 'defense_system_1', name: 'Defense System I', x: 500, y: 1060, top: 115, foot: 80, points: 20, sub: 'opens later', room: 150 },
        { id: 'serum_factory_2', name: 'Serum Factory II', x: 1400, y: 1060, top: 105, foot: 80, points: 20, sub: 'opens later', room: 150 },
        { id: 'sample_warehouse_1', name: 'Sample Warehouse I', x: 290, y: 1470, top: 100, foot: 76, points: 15, room: 110 },
        { id: 'sample_warehouse_2', name: 'Sample Warehouse II', x: 730, y: 1470, top: 100, foot: 76, points: 15, room: 110 },
        { id: 'sample_warehouse_3', name: 'Sample Warehouse III', x: 1170, y: 1470, top: 100, foot: 76, points: 15, room: 110 },
        { id: 'sample_warehouse_4', name: 'Sample Warehouse IV', x: 1610, y: 1470, top: 100, foot: 76, points: 15, room: 110 },
        { id: 'floater_left', name: 'Floaters', side: 'left', x: 139, y: 780, places: 3 },
        { id: 'floater_right', name: 'Floaters', side: 'right', x: 1761, y: 780, places: 3 },
    ];

    // teams: how many team powers a name carries. width: two names side by side.
    const MAPS = {
        DS: { w: 1600, h: 1500, posts: DESERT, width: 320, row: 30, teams: 0, minWidth: 820, maxWidth: 1200 },
        CS: { w: 1900, h: 1780, posts: CANYON, width: 424, row: 50, teams: 3, minWidth: 1040, maxWidth: 1600, zones: [
            { name: 'Start: Rulebringers', x: 950, y: 44 },
            { name: 'Safe zone', x: 950, y: 160 },
            { name: 'Start: Dawnbreakers', x: 210, y: 1752 },
            { name: 'Start: Dawnbreakers', x: 1690, y: 1752 },
        ] },
    };

    function svg(tag, attrs, text) {
        const node = document.createElementNS(NS, tag);
        Object.entries(attrs || {}).forEach(([k, v]) => node.setAttribute(k, v));
        if (text !== undefined) node.textContent = text;
        return node;
    }

    const FONT = 'system-ui, -apple-system, "Segoe UI", Roboto, sans-serif';
    const pen = document.createElement('canvas').getContext('2d');
    function fit(text, size, width) {
        pen.font = `600 ${size}px ${FONT}`;
        if (pen.measureText(text).width <= width) return text;
        const chars = Array.from(text);
        while (chars.length && pen.measureText(chars.join('') + '…').width > width) chars.pop();
        return chars.join('') + '…';
    }

    function create({ kind, box, tray, manage, max, onPlace, onMove }) {
        const { w: W, h: H, posts, width: WIDTH, row: ROW, teams: TEAMS, minWidth, maxWidth, zones = [] } = MAPS[kind];
        const root = svg('svg', { viewBox: `0 0 ${W} ${H}`, 'font-family': FONT });
        root.style.minWidth = minWidth + 'px';
        root.style.maxWidth = maxWidth + 'px';
        const ground = svg('g', { 'aria-hidden': 'true' });
        const layer = svg('g');
        root.append(ground, layer);
        box.replaceChildren(root);
        box.classList.toggle('editing', manage);

        let people = [];
        let picked = null;    // the slot key of the name in hand
        let benchHeight = 0;
        let dragged = false;  // the click that ends a drag is not a click

        // The drawing goes into this SVG, so that the exported picture carries it too.
        const ready = fetch(box.dataset.map).then(res => {
            if (!res.ok) throw new Error();
            return res.text();
        }).then(text => {
            const doc = new DOMParser().parseFromString(text, 'image/svg+xml').documentElement;
            ground.replaceChildren(...Array.from(doc.childNodes, n => document.importNode(n, true)));
        });
        ready.catch(() => showToast('Failed to load data.', 'error'));

        function nameTag(p, x, y, w, h) {
            const size = Math.min(19, h * (TEAMS ? 0.4 : 0.68));
            const g = svg('g', { 'data-slot': p.key, translate: 'no' });
            const on = picked === p.key;
            const mark = p.trust ? 82 : 0;   // room for the reliability at the right
            g.append(
                svg('rect', { x, y, width: w, height: h - 3, rx: 6, fill: on ? '#ffd35a' : '#ffffff', 'fill-opacity': on ? 1 : 0.93, stroke: on ? '#7a4d00' : '#3a2a18', 'stroke-opacity': on ? 1 : 0.35 }),
                svg('text', { x: x + 8, y: y + (h - 3) * (TEAMS ? 0.28 : 0.5) + size * 0.35, 'font-size': size, 'font-weight': 600, fill: '#1f2733' }, fit(p.name, size, w - 14 - mark)),
                svg('title', {}, p.name));
            if (mark) {
                const cy = y + (h - 3) * (TEAMS ? 0.28 : 0.5);
                g.append(svg('circle', { cx: x + w - 72, cy, r: 7, fill: TONES[p.trust.tone] }),
                    svg('text', { x: x + w - 8, y: cy + size * 0.33, 'text-anchor': 'end', 'font-size': size * 0.95, fill: '#1f2733' }, p.trust.pct + '%'));
            }
            for (let i = 0; i < TEAMS; i++) {
                const small = size * 0.74, value = svg('text', { x: x + 8 + i * (w - 10) / TEAMS, y: y + (h - 3) * 0.74 + small * 0.35, 'font-size': small, fill: '#1f2733' });
                value.append(svg('tspan', { fill: '#8a5a00', 'font-weight': 700 }, `T${i + 1} `), power(p, i));
                g.appendChild(value);
            }
            return g;
        }

        const power = (p, i) => formatCompact(p.teams[i] || null, { decimals: 1 });
        const places = id => (posts.find(b => b.id === id) || {}).places || Infinity;

        function hit(b, x, y, width, height) {
            const g = svg('g', { 'data-post': b.id });
            if (manage) {
                g.setAttribute('tabindex', '0');
                g.setAttribute('role', 'button');
                g.setAttribute('aria-label', I18n.t(b.name) + (b.side ? ' ' + I18n.t(b.side) : ''));
            }
            g.append(svg('rect', { class: 'sm-hit', fill: 'none', x, y, width, height, rx: 14 }));
            return g;
        }

        // A field with a fixed number of numbered places.
        function field(b) {
            const here = people.filter(p => p.post === b.id);
            const w = WIDTH / 2 - 3, left = b.x - w / 2, step = ROW + 8, height = LABEL + b.places * step + 8;
            const g = hit(b, left - 28, b.y, w + 38, height);
            g.prepend(svg('rect', { x: left - 28, y: b.y, width: w + 38, height, rx: 14, fill: '#241a10', 'fill-opacity': 0.78, stroke: '#ffd98a', 'stroke-width': 2 }));
            g.append(svg('text', { x: b.x - 9, y: b.y + 35, 'text-anchor': 'middle', 'font-size': 24, 'font-weight': 700, fill: '#ffffff' }, I18n.t(b.name)));
            for (let i = 0; i < b.places; i++) {
                const y = b.y + LABEL + i * step;
                g.append(svg('text', { x: left - 13, y: y + ROW / 2 + 5, 'text-anchor': 'middle', 'font-size': 18, 'font-weight': 700, fill: '#ffd98a' }, String(i + 1)));
                g.append(here[i] ? nameTag(here[i], left, y, w, ROW)
                    : svg('rect', { x: left, y, width: w, height: ROW - 3, rx: 6, fill: '#ffffff', 'fill-opacity': 0.12, stroke: '#ffffff', 'stroke-opacity': 0.5, 'stroke-dasharray': '7 5' }));
            }
            return g;
        }

        // Translated here, not by the page: the exported picture is taken in the same tick.
        function building(b) {
            const here = people.filter(p => p.post === b.id);
            const rows = Math.ceil(here.length / 2);
            const h = Math.min(ROW, b.room / Math.max(rows, 1));
            const left = b.x - WIDTH / 2, y = b.y + b.foot;
            const g = hit(b, left, b.y - b.top, WIDTH, b.top + b.foot + LABEL + rows * h + 6);
            g.append(
                svg('rect', { x: b.x - 140, y, width: 280, height: LABEL - 5, rx: 9, fill: '#241a10', 'fill-opacity': 0.8 }),
                svg('text', { x: b.x, y: y + 22, 'text-anchor': 'middle', 'font-size': 21, 'font-weight': 700, fill: '#ffffff' }, I18n.t(b.name)),
                svg('text', { x: b.x, y: y + 42, 'text-anchor': 'middle', 'font-size': 16, fill: '#ffd98a' }, `+${b.points}/s` + (b.sub ? ' · ' + I18n.t(b.sub) : '')));
            if (here.length) {
                g.append(svg('circle', { cx: b.x + 138, cy: y + 6, r: 15, fill: '#e9b23c', stroke: '#241a10', 'stroke-width': 2 }),
                    svg('text', { x: b.x + 138, y: y + 12, 'text-anchor': 'middle', 'font-size': 17, 'font-weight': 700, fill: '#241a10' }, String(here.length)));
            }
            const w = WIDTH / 2 - 3;
            here.forEach((p, i) => {
                const alone = i === here.length - 1 && i % 2 === 0;   // an odd last name sits in the middle
                g.append(nameTag(p, alone ? b.x - w / 2 : left + (i % 2) * (w + 6), y + LABEL + Math.floor(i / 2) * h, w, h));
            });
            return g;
        }

        // The substitutes below the map. While editing, every free place shows as well.
        function bench(editing) {
            const here = people.filter(p => p.sub);
            const count = editing ? max.sub : here.length;
            benchHeight = 0;
            if (!count) return [];
            const h = ROW + 6, step = h + 8, rows = Math.ceil(count / BENCH_COLS);
            const height = Math.max(rows * step + 20, 84), top = H + 12;
            benchHeight = height + 24;
            const g = hit({ id: BENCH, name: 'Substitutes' }, 10, top, W - 20, height);
            const mid = top + height / 2;
            g.prepend(svg('rect', { x: 0, y: H, width: W, height: benchHeight, fill: '#241a10' }),
                svg('rect', { x: 10, y: top, width: W - 20, height, rx: 14, fill: '#33261a', stroke: '#ffd98a', 'stroke-width': 2 }));
            g.append(svg('text', { x: 36, y: mid + (editing ? 0 : 10), 'font-size': 30, 'font-weight': 700, fill: '#ffd98a' }, I18n.t('Substitutes')),
                svg('line', { x1: BENCH_LEFT - 24, x2: BENCH_LEFT - 24, y1: top + 14, y2: top + height - 14, stroke: '#ffd98a', 'stroke-opacity': 0.6, 'stroke-width': 2 }));
            if (editing) g.append(svg('text', { x: 36, y: mid + 28, 'font-size': 20, fill: '#ffffff' }, `${here.length} / ${max.sub}`));
            const cell = (W - 24 - BENCH_LEFT) / BENCH_COLS, first = top + (height - rows * step + 8) / 2;
            for (let i = 0; i < count; i++) {
                const x = BENCH_LEFT + (i % BENCH_COLS) * cell, y = first + Math.floor(i / BENCH_COLS) * step;
                g.append(svg('text', { x: x + 28, y: y + h / 2 + 5, 'text-anchor': 'end', 'font-size': 19, 'font-weight': 700, fill: '#ffd98a' }, `${i + 1}.`));
                g.append(here[i] ? nameTag(here[i], x + 36, y, cell - 46, h)
                    : svg('rect', { x: x + 36, y, width: cell - 46, height: h - 3, rx: 6, fill: '#ffffff', 'fill-opacity': 0.08, stroke: '#ffffff', 'stroke-opacity': 0.4, 'stroke-dasharray': '7 5' }));
            }
            return [g];
        }

        function draw(editing = manage) {
            if (!people.some(p => p.key === picked)) picked = null;
            box.classList.toggle('placing', picked !== null);
            layer.replaceChildren(...zones.map(z => svg('text', { x: z.x, y: z.y, 'text-anchor': 'middle', 'font-size': 24, 'font-weight': 700, fill: '#ffffff', stroke: '#3c1a17', 'stroke-width': 5, 'paint-order': 'stroke' }, I18n.t(z.name))),
                ...posts.map(b => (b.places ? field(b) : building(b))), ...bench(editing));
            root.setAttribute('viewBox', `0 0 ${W} ${H + benchHeight}`);
            const free = people.filter(p => !p.post && !p.sub);
            tray.replaceChildren(...free.map(p => {
                const node = noTranslate(document.createElement(manage ? 'button' : 'span'));
                node.className = 'sm-name' + (picked === p.key ? ' picked' : '');
                node.textContent = p.name;
                if (manage) {
                    node.type = 'button';
                    node.dataset.slot = p.key;
                    node.setAttribute('aria-pressed', picked === p.key);
                }
                if (TEAMS || (manage && p.teams[0])) {
                    const small = document.createElement('small');
                    small.textContent = ' ' + (TEAMS ? p.teams.slice(0, TEAMS).map((_, i) => `T${i + 1} ${power(p, i)}`).join(' · ') : power(p, 0));
                    node.appendChild(small);
                }
                return node;
            }));
            if (!free.length) {
                const none = document.createElement('span');
                none.className = 'none';
                none.textContent = people.some(p => !p.sub) ? 'Everyone has a position.' : 'No starters in this lineup yet.';
                tray.appendChild(none);
            }
        }

        function place(key, post) {
            const p = people.find(x => x.key === key);
            const role = post === BENCH ? 'sub' : 'starter';
            const moves = p && role !== (p.sub ? 'sub' : 'starter');
            if (moves && people.filter(x => !!x.sub === (role === 'sub')).length >= max[role]) {
                showToast(role === 'sub' ? 'All substitute places are taken.' : 'All 20 starter places are taken. Move a starter to the substitutes first.', 'info');
                draw();
                return;
            }
            if (p && post === BENCH && !moves) {
                picked = null;
                draw();
                return;
            }
            if (p && post !== BENCH && p.post !== post && people.filter(x => x.post === post).length >= places(post)) {
                showToast('All places there are taken.', 'info');
                draw();
                return;
            }
            picked = null;
            if (moves) {
                onMove(key, role, post === BENCH ? '' : post);   // renders again
                return;
            }
            if (p && p.post !== post) {
                p.post = post;
                onPlace(key, post);
            }
            draw();
        }

        const slotOf = node => node && node.closest('[data-slot]');
        const postOf = node => node && node.closest('[data-post]');

        function click(e) {
            if (dragged) { dragged = false; return; }
            const name = slotOf(e.target), post = postOf(e.target);
            // With a name in hand, a click on somebody already placed means that building.
            if (picked !== null && post && (!name || name.dataset.slot !== picked)) place(picked, post.dataset.post);
            else if (name) { picked = picked === name.dataset.slot ? null : name.dataset.slot; draw(); }
            else if (picked !== null && tray.contains(e.target)) place(picked, '');
        }

        function drag(e) {
            dragged = false;
            const name = slotOf(e.target);
            if (!name || e.pointerType !== 'mouse' || e.button !== 0) return;
            const key = name.dataset.slot, x0 = e.clientX, y0 = e.clientY;
            let ghost = null, over = null;
            const target = ev => {
                const under = document.elementFromPoint(ev.clientX, ev.clientY);
                return postOf(under) || (tray.contains(under) ? tray : null);
            };
            const move = ev => {
                if (!ghost) {
                    if (Math.hypot(ev.clientX - x0, ev.clientY - y0) < 6) return;
                    ghost = noTranslate(document.createElement('div'));
                    ghost.className = 'sm-name sm-ghost';
                    ghost.textContent = people.find(p => p.key === key).name;
                    document.body.appendChild(ghost);
                    box.classList.add('placing');
                }
                ev.preventDefault();
                ghost.style.left = ev.clientX + 'px';
                ghost.style.top = ev.clientY + 'px';
                const now = target(ev);
                if (now === over) return;
                if (over) over.classList.remove('drop');
                if (now) now.classList.add('drop');
                over = now;
            };
            const end = ev => {
                document.removeEventListener('pointermove', move);
                document.removeEventListener('pointerup', end);
                document.removeEventListener('pointercancel', end);
                if (!ghost) return;
                ghost.remove();
                if (over) over.classList.remove('drop');
                dragged = true;
                setTimeout(() => { dragged = false; });   // no click follows when the button came up elsewhere
                if (ev.type === 'pointerup' && over) place(key, over === tray ? '' : over.dataset.post);
                else draw();
            };
            document.addEventListener('pointermove', move);
            document.addEventListener('pointerup', end);
            document.addEventListener('pointercancel', end);
        }

        if (manage) {
            [root, tray].forEach(node => {
                node.addEventListener('click', click);
                node.addEventListener('pointerdown', drag);
            });
            root.addEventListener('keydown', e => {
                const post = postOf(e.target);
                if (!post || picked === null || (e.key !== 'Enter' && e.key !== ' ')) return;
                e.preventDefault();
                place(picked, post.dataset.post);
            });
        }

        // The map as a PNG with a title line, without the marks that only help while editing.
        async function download(title, file) {
            try {
                await ready;
                picked = null;
                draw(false);
                const copy = root.cloneNode(true), height = H + 80 + benchHeight;
                draw();
                copy.querySelectorAll('.sm-hit').forEach(n => n.remove());
                copy.setAttribute('xmlns', NS);
                copy.setAttribute('viewBox', `0 -80 ${W} ${height}`);
                copy.removeAttribute('style');
                copy.setAttribute('width', W);
                copy.setAttribute('height', height);
                copy.append(svg('rect', { x: 0, y: -80, width: W, height: 80, fill: '#241a10' }),
                    svg('text', { x: W / 2, y: -26, 'text-anchor': 'middle', 'font-size': 40, 'font-weight': 700, fill: '#ffd98a' }, title));
                const img = new Image();
                img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(copy));
                await img.decode();
                const canvas = document.createElement('canvas');
                canvas.width = W;
                canvas.height = height;
                canvas.getContext('2d').drawImage(img, 0, 0);
                const blob = await new Promise(done => canvas.toBlob(done, 'image/png'));
                if (!blob) throw new Error();
                const a = document.createElement('a');
                a.href = URL.createObjectURL(blob);
                a.download = file;
                a.click();
                setTimeout(() => URL.revokeObjectURL(a.href), 10000);
            } catch (_) {
                showToast('The image could not be created.', 'error');
            }
        }

        return { render(list) { people = list; draw(); }, download, places };
    }

    window.StormMap = { create };
})();
