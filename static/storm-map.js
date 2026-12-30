// The Desert Storm map: each starter's building, on a map drawn for this app (storm-map.svg).
// Pick a name, then a building; with a mouse, names can also be dragged. storm-weeks.js owns
// the data: it calls render() with the starters and gets every change through onPlace.
(function () {
    'use strict';

    const NS = 'http://www.w3.org/2000/svg';
    const WIDTH = 320, LABEL = 54, ROW = 30;

    // x, y: the building's middle on storm-map.svg. top / foot: how far it reaches up and down.
    // room: height for names before they run into what lies below. The keys and names match
    // stormPosts on the server and the group planner (storm.js).
    const POSTS = [
        { id: 'info_center', name: 'Info Center', x: 430, y: 175, top: 140, foot: 66, points: 10, room: 120 },
        { id: 'field_hospital_3', name: 'Field Hospital III', x: 1200, y: 160, top: 85, foot: 72, points: 30, room: 150 },
        { id: 'arsenal', name: 'Arsenal', x: 800, y: 230, top: 135, foot: 90, points: 10, late: true, room: 118 },
        { id: 'oil_refinery_1', name: 'Oil Refinery I', x: 215, y: 420, top: 110, foot: 76, points: 50, room: 210 },
        { id: 'field_hospital_4', name: 'Field Hospital IV', x: 1385, y: 455, top: 80, foot: 72, points: 30, room: 180 },
        { id: 'nuclear_silo', name: 'Nuclear Silo', x: 800, y: 640, top: 140, foot: 96, points: 80, late: true, room: 160 },
        { id: 'field_hospital_1', name: 'Field Hospital I', x: 215, y: 845, top: 80, foot: 72, points: 30, room: 210 },
        { id: 'oil_refinery_2', name: 'Oil Refinery II', x: 1385, y: 880, top: 110, foot: 76, points: 50, room: 210 },
        { id: 'mercenary_factory', name: 'Mercenary Factory', x: 800, y: 1075, top: 135, foot: 92, points: 10, late: true, room: 240 },
        { id: 'field_hospital_2', name: 'Field Hospital II', x: 400, y: 1240, top: 80, foot: 72, points: 30, room: 120 },
        { id: 'science_hub', name: 'Science Hub', x: 1200, y: 1240, top: 120, foot: 68, points: 10, room: 120 },
    ];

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

    function create({ box, tray, manage, onPlace }) {
        const root = svg('svg', { viewBox: '0 0 1600 1500', 'font-family': FONT });
        const ground = svg('g', { 'aria-hidden': 'true' });
        const layer = svg('g');
        root.append(ground, layer);
        box.replaceChildren(root);
        box.classList.toggle('editing', manage);

        let people = [];
        let picked = null;    // the slot key of the name in hand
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
            const size = Math.min(19, h * 0.68);
            const g = svg('g', { 'data-slot': p.key, translate: 'no' });
            const on = picked === p.key;
            g.append(
                svg('rect', { x, y, width: w, height: h - 3, rx: 6, fill: on ? '#ffd35a' : '#ffffff', 'fill-opacity': on ? 1 : 0.93, stroke: on ? '#7a4d00' : '#3a2a18', 'stroke-opacity': on ? 1 : 0.35 }),
                svg('text', { x: x + 8, y: y + (h - 3) / 2 + size * 0.35, 'font-size': size, 'font-weight': 600, fill: '#1f2733' }, fit(p.name, size, w - 14)),
                svg('title', {}, p.name));
            return g;
        }

        // Translated here, not by the page: the exported picture is taken in the same tick.
        function building(b) {
            const here = people.filter(p => p.post === b.id);
            const rows = Math.ceil(here.length / 2);
            const h = Math.min(ROW, b.room / Math.max(rows, 1));
            const left = b.x - WIDTH / 2, y = b.y + b.foot;
            const g = svg('g', { 'data-post': b.id });
            if (manage) {
                g.setAttribute('tabindex', '0');
                g.setAttribute('role', 'button');
                g.setAttribute('aria-label', I18n.t(b.name));
            }
            g.append(
                svg('rect', { class: 'sm-hit', fill: 'none', x: left, y: b.y - b.top, width: WIDTH, height: b.top + b.foot + LABEL + rows * h + 6, rx: 14 }),
                svg('rect', { x: left + 20, y, width: WIDTH - 40, height: LABEL - 5, rx: 9, fill: '#241a10', 'fill-opacity': 0.8 }),
                svg('text', { x: b.x, y: y + 22, 'text-anchor': 'middle', 'font-size': 21, 'font-weight': 700, fill: '#ffffff' }, I18n.t(b.name)),
                svg('text', { x: b.x, y: y + 42, 'text-anchor': 'middle', 'font-size': 16, fill: '#ffd98a' }, `+${b.points}/s` + (b.late ? ' · ' + I18n.t('from minute 10') : '')));
            if (here.length) {
                g.append(svg('circle', { cx: left + WIDTH - 22, cy: y + 6, r: 15, fill: '#e9b23c', stroke: '#241a10', 'stroke-width': 2 }),
                    svg('text', { x: left + WIDTH - 22, y: y + 12, 'text-anchor': 'middle', 'font-size': 17, 'font-weight': 700, fill: '#241a10' }, String(here.length)));
            }
            const w = WIDTH / 2 - 3;
            here.forEach((p, i) => {
                const alone = i === here.length - 1 && i % 2 === 0;   // an odd last name sits in the middle
                g.append(nameTag(p, alone ? b.x - w / 2 : left + (i % 2) * (w + 6), y + LABEL + Math.floor(i / 2) * h, w, h));
            });
            return g;
        }

        function draw() {
            if (!people.some(p => p.key === picked)) picked = null;
            box.classList.toggle('placing', picked !== null);
            layer.replaceChildren(...POSTS.map(building));
            const free = people.filter(p => !p.post);
            tray.replaceChildren(...free.map(p => {
                const node = noTranslate(document.createElement(manage ? 'button' : 'span'));
                node.className = 'sm-name' + (picked === p.key ? ' picked' : '');
                node.textContent = p.name;
                if (manage) {
                    node.type = 'button';
                    node.dataset.slot = p.key;
                    node.setAttribute('aria-pressed', picked === p.key);
                    if (p.t1) {
                        const t1 = document.createElement('small');
                        t1.textContent = ' ' + formatCompact(p.t1, { decimals: 1 });
                        node.appendChild(t1);
                    }
                }
                return node;
            }));
            if (!free.length) {
                const none = document.createElement('span');
                none.className = 'none';
                none.textContent = people.length ? 'Everyone has a position.' : 'No starters in this lineup yet.';
                tray.appendChild(none);
            }
        }

        function place(key, post) {
            const p = people.find(x => x.key === key);
            picked = null;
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
                draw();
                const copy = root.cloneNode(true);
                copy.querySelectorAll('.sm-hit').forEach(n => n.remove());
                copy.setAttribute('xmlns', NS);
                copy.setAttribute('viewBox', '0 -80 1600 1580');
                copy.setAttribute('width', 1600);
                copy.setAttribute('height', 1580);
                copy.append(svg('rect', { x: 0, y: -80, width: 1600, height: 80, fill: '#241a10' }),
                    svg('text', { x: 800, y: -26, 'text-anchor': 'middle', 'font-size': 40, 'font-weight': 700, fill: '#ffd98a' }, title));
                const img = new Image();
                img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(copy));
                await img.decode();
                const canvas = document.createElement('canvas');
                canvas.width = 1600;
                canvas.height = 1580;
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

        return { render(list) { people = list; draw(); }, download };
    }

    window.StormMap = { create };
})();
