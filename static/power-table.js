// Combat power table: every member's T1–T3 in millions, strongest T1 first, in two halves
// side by side. The top three of each column carry a medal, each team its weapon type's icon.
document.addEventListener('DOMContentLoaded', () => {
    'use strict';
    const ICONS = { Tank: 'tank', Aircraft: 'plane-tilt', Missile: 'rocket' };
    const box = document.getElementById('kk-tables');
    const t4Button = document.getElementById('kk-t4');
    let rows = [];
    let showT4 = false;

    const el = (tag, className, text) => {
        const node = document.createElement(tag);
        if (className) node.className = className;
        if (text != null) node.textContent = text;
        return node;
    };
    const millions = n => (n ? (n / 1e6).toFixed(2) : '–');

    // The three highest values of a column: row → place.
    function medals(valueOf) {
        return new Map(rows.filter(valueOf).sort((a, b) => valueOf(b) - valueOf(a)).slice(0, 3).map((r, i) => [r, i + 1]));
    }

    function typeIcon(type) {
        const slot = el('span', 'kk-type');
        const base = type.replace(' Hybrid', '');
        if (!ICONS[base]) return slot;
        slot.title = I18n.t(type);
        slot.setAttribute('role', 'img');
        slot.setAttribute('aria-label', I18n.t(type));
        slot.appendChild(svgIcon(ICONS[base], 15));
        if (base !== type) slot.appendChild(el('b', 'kk-hybrid', 'H'));
        return slot;
    }

    function powerCell(row, col) {
        const td = el('td', 'kk-num kk-' + col.key);
        const wrap = el('span', 'kk-cell');
        if (col.team != null) wrap.appendChild(typeIcon(col.value(row) ? row.types[col.team] : ''));
        wrap.appendChild(el('span', 'kk-value', millions(col.value(row))));
        const place = col.medals.get(row);
        wrap.appendChild(el('span', place ? 'kk-medal kk-medal-' + place : 'kk-medal-gap', place || ''));
        td.appendChild(wrap);
        return td;
    }

    function buildTable(part, offset, cols) {
        const table = el('table', 'kk-table');
        const head = el('tr');
        head.append(el('th', 'kk-place', '#'), el('th', 'kk-name', 'Name'), el('th', 'kk-rank', 'Rank'));
        cols.forEach(c => {
            const th = el('th', 'kk-num kk-' + c.key, c.label);
            if (c.title) th.title = c.title;
            head.appendChild(th);
        });
        const thead = el('thead'), tbody = el('tbody');
        thead.appendChild(head);
        part.forEach((row, i) => {
            const tr = el('tr');
            tr.append(el('td', 'kk-place', offset + i + 1), el('td', 'kk-name', row.member_name),
                el('td', 'kk-rank', row.member_rank), ...cols.map(c => powerCell(row, c)));
            tbody.appendChild(tr);
        });
        table.append(thead, tbody);
        return table;
    }

    function render() {
        t4Button.classList.toggle('active', showT4);
        t4Button.setAttribute('aria-pressed', showT4);
        if (!rows.length) {
            box.replaceChildren(el('p', 'empty-state', 'No team power recorded yet.'));
            return;
        }
        const cols = [0, 1, 2, ...(showT4 ? [3] : [])].map(i => ({ key: 't' + (i + 1), label: 'T' + (i + 1), team: i, value: r => r.powers[i] }));
        cols.push({ key: 'sum', label: showT4 ? 'T1–T3' : 'Sum', title: 'T1 + T2 + T3', value: r => r.sum });
        cols.forEach(c => { c.medals = medals(c.value); });
        const half = Math.ceil(rows.length / 2);
        box.classList.toggle('has-t4', showT4);
        box.replaceChildren(...[rows.slice(0, half), rows.slice(half)].filter(p => p.length)
            .map((part, i) => buildTable(part, i * half, cols)));
    }

    t4Button.addEventListener('click', () => { showT4 = !showT4; render(); });

    (async () => {
        try {
            const response = await fetch('/api/team-power-history');
            if (!response.ok) throw new Error('HTTP ' + response.status);
            const data = await response.json();
            data.forEach(r => { r.sum = r.powers[0] + r.powers[1] + r.powers[2]; });
            rows = data.filter(r => r.sum).sort((a, b) => b.powers[0] - a.powers[0] || b.sum - a.sum);
            render();
            if (!rows.length) return;
            document.getElementById('kk-count').textContent = `Sorted by T1 · ${rows.length} members · in millions`;
            const newest = new Date(Math.max(...rows.map(r => Date.parse(r.last_recorded_at))));
            document.getElementById('kk-date').textContent = `As of ${newest.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' })}`;
        } catch (err) {
            console.error('power table:', err);
            box.replaceChildren(el('p', 'error', 'Failed to load data.'));
        }
    })();
});
