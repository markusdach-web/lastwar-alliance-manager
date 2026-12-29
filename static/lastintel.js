// lastintel page (administrators): fetch our roster from lastintel.io and show what is stored.
(function () {
    'use strict';

    const $ = id => document.getElementById(id);
    const sort = { col: 'power', asc: false };

    function cell(text, value) {
        const td = document.createElement('td');
        td.textContent = text;
        if (value !== undefined) td.dataset.sortValue = td.dataset.exportValue = value === null ? '' : value;
        return td;
    }

    // Percent for power, as everywhere in the app.
    function growth(cur, old) {
        const pct = cur && old ? (cur / old - 1) * 100 : null;
        const td = cell('', pct === null ? null : pct.toFixed(2));
        const span = document.createElement('span');
        span.className = !pct ? 'neutral-growth' : pct > 0 ? 'positive-growth' : 'negative-growth';
        span.textContent = pct === null ? '—'
            : pct.toLocaleString(undefined, { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: 'exceptZero' }) + ' %';
        td.appendChild(span);
        return td;
    }

    function row(m) {
        const tr = document.createElement('tr');
        tr.dataset.search = m.name + ' ' + m.rank;
        const name = cell(m.name);
        name.style.fontWeight = '600';
        const rank = cell('');
        const badge = document.createElement('span');
        badge.className = `member-rank rank-${m.rank}`;
        badge.textContent = m.rank;
        rank.appendChild(badge);
        if (m.source_rank && m.source_rank !== m.rank) rank.append(` (lastintel: ${m.source_rank})`);
        rank.dataset.sortValue = m.rank;
        const kills7 = m.kills !== null && m.kills_7d !== null ? m.kills - m.kills_7d : null;
        tr.append(name, rank, cell(formatCompact(m.power), m.power), growth(m.power, m.power_7d), growth(m.power, m.power_30d),
            cell((m.hero_power && m.hero_estimated ? '~' : '') + formatCompact(m.hero_power), m.hero_power),
            cell(formatCompact(m.kills), m.kills),
            cell(kills7 === null ? '—' : (kills7 > 0 ? '+' : '') + formatCompact(kills7), kills7),
            cell(m.hq_level || '—', m.hq_level), cell(m.day),
            cell(formatFetchedAt(m.fetched_at), m.fetched_at));
        return tr;
    }

    async function load() {
        const res = await fetch('/api/lastintel/members');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        const data = await res.json();
        $('li-note').textContent = data.shared
            ? 'Fetched automatically once a day. These figures also go into every member\'s history.'
            : 'Only administrators see these figures. They stay out of the other pages.';
        if (!data.members.length) {
            const td = cell('Nothing fetched yet.');
            td.colSpan = 11;
            const tr = document.createElement('tr');
            tr.appendChild(td);
            $('li-tbody').replaceChildren(tr);
            return;
        }
        $('li-tbody').replaceChildren(...data.members.map(row));
        TableSort.attach($('li-table'), { state: sort }).apply();
        QuickSearch.apply('li-search');
    }

    document.addEventListener('DOMContentLoaded', () => {
        QuickSearch.attach({ input: 'li-search', container: 'li-tbody', rows: 'tr', emptyText: 'No members match your search.' });
        $('li-import').addEventListener('click', async () => {
            const btn = $('li-import');
            btn.disabled = true;
            $('li-status').textContent = 'Fetching...';
            try {
                const res = await fetch('/api/lastintel/import', { method: 'POST' });
                if (!res.ok) { showToast((await res.text()).trim() || 'Import failed.', 'error'); $('li-status').textContent = ''; return; }
                const d = await res.json();
                showToast(`${d.saved} members read.`);
                $('li-status').textContent = d.unmatched.length ? `Not matched: ${d.unmatched.join(', ')}` : '';
                await load();
            } catch (_) {
                showToast('Import failed.', 'error');
                $('li-status').textContent = '';
            } finally {
                btn.disabled = false;
            }
        });
        JobProgress.attach({
            kind: 'lastintel_history',
            startBtn: $('li-history'),
            cancelBtn: $('li-history-stop'),
            container: $('li-history-progress'),
            statusEl: $('li-status'),
            busyEls: [$('li-import')],
            summarize: c => `${c.days || 0} days added.`,
            onDone: load,
        });
        load();
    });
})();
