// site-search.js — the search box in every page's header: menu areas with their tabs, members,
// wiki pages, and the page's own list filter. Loaded from layout.html, after global.js.
//
// It offers what this user can open: areas and tabs are the links layout.html rendered for
// them, and members and wiki pages come from their own gated endpoints, asked once when the
// box is first used.
(function () {
    'use strict';

    const box = document.getElementById('site-search');
    if (!box) return;
    const input = document.getElementById('site-search-input');
    const list = document.getElementById('site-search-results');
    const MAX = 8;
    let members = [];
    let wiki = [];
    let loaded = null;

    const areas = [];
    const pageNames = new Map();
    document.querySelectorAll('.sidebar .sidebar-nav a').forEach(a => {
        const name = a.textContent.trim();
        pageNames.set(a.getAttribute('href'), name);
        areas.push({ name, meta: '', href: a.getAttribute('href'), words: name + ' ' + I18n.source(a) });
    });
    document.querySelectorAll('#site-search-tabs a').forEach(a => {
        const href = a.getAttribute('href');
        const page = pageNames.get(href.split('#')[0]);
        if (!page) return;
        const source = a.textContent.trim();
        const name = I18n.t(source);
        areas.push({ name, meta: page, href, words: `${name} ${source} ${page}` });
    });

    async function getList(url) {
        try {
            const res = await fetch(url);
            return res.ok ? await res.json() || [] : [];
        } catch (err) {
            console.error('site search: loading failed', url, err);
            return [];
        }
    }

    function load() {
        loaded = loaded || Promise.all([
            pageNames.has('/members') ? getList('/api/members') : [],
            pageNames.has('/wiki') ? getList('/api/wiki') : [],
        ]).then(([m, w]) => {
            members = m;
            wiki = w;
            render();
        });
    }

    // The list filter of the page (or tab) on screen, if it has one.
    const pageFilter = () => [...document.querySelectorAll('.content-scroll .filter-search-wrap input')]
        .find(i => i.offsetParent !== null);

    // Every typed word must occur; names starting with the query come first.
    function find(items, q, words) {
        const parts = foldSearch(q).split(/\s+/);
        const starts = i => foldSearch(i.name || i.title).startsWith(foldSearch(q)) ? 0 : 1;
        return items.filter(i => {
            const text = foldSearch(words(i));
            return parts.every(p => text.includes(p));
        }).sort((a, b) => starts(a) - starts(b)).slice(0, MAX);
    }

    function item(name, meta, href, isName) {
        const a = document.createElement('a');
        a.className = 'site-search-item';
        a.href = href;
        const label = document.createElement('span');
        label.className = 'site-search-name';
        label.textContent = name;
        if (isName) noTranslate(label);
        a.append(label);
        if (meta) {
            const m = document.createElement('span');
            m.className = 'site-search-meta';
            m.textContent = meta;
            a.append(m);
        }
        return a;
    }

    function group(title, nodes) {
        if (!nodes.length) return [];
        const head = document.createElement('div');
        head.className = 'site-search-head';
        head.textContent = title;
        return [head, ...nodes];
    }

    function render() {
        const q = input.value.trim();
        if (!q || document.activeElement !== input) {
            list.hidden = true;
            return;
        }
        const out = [
            ...group('Members', find(members, q, m => `${m.name} ${m.global_aliases || ''} ${m.personal_aliases || ''}`)
                .map(m => item(m.name, m.rank, '/members?member=' + m.id, true))),
            ...group('Areas', find(areas, q, a => a.words).map(a => item(a.name, a.meta, a.href))),
            ...group('Wiki', find(wiki, q, p => `${p.title} ${p.category} ${p.body}`)
                .map(p => item(p.title, p.category, '/wiki?page=' + p.id))),
        ];
        const filter = pageFilter();
        if (filter) {
            const b = document.createElement('button');
            b.type = 'button';
            b.className = 'site-search-item';
            b.append(svgIcon('search'), ' ', Object.assign(document.createElement('span'), { textContent: 'Filter the list on this page' }));
            b.addEventListener('click', () => {
                filter.value = q;
                filter.dispatchEvent(new Event('input', { bubbles: true }));
                close();
                filter.focus();
            });
            out.push(...group('On this page', [b]));
        }
        if (!out.length) {
            const p = document.createElement('div');
            p.className = 'site-search-head';
            p.textContent = 'No matches.';
            out.push(p);
        }
        list.replaceChildren(...out);
        list.hidden = false;
    }

    function close() {
        list.hidden = true;
        input.value = '';
    }

    input.addEventListener('focus', () => { load(); render(); });
    input.addEventListener('input', render);
    // A tab of the page we are on changes the hash alone, so nothing reloads to close the list.
    list.addEventListener('click', e => { if (e.target.closest('a')) setTimeout(close); });
    document.addEventListener('click', e => { if (!box.contains(e.target)) list.hidden = true; });
    box.addEventListener('keydown', e => {
        const items = [...list.querySelectorAll('.site-search-item')];
        if (e.key === 'Escape') {
            close();
            input.blur();
        } else if (list.hidden || !items.length) {
            return;
        } else if (e.key === 'Enter' && document.activeElement === input) {
            e.preventDefault();
            items[0].click();
        } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault();
            const next = items.indexOf(document.activeElement) + (e.key === 'ArrowDown' ? 1 : -1);
            (items[next] || input).focus();
        }
    });
})();
