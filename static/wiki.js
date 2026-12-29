// Wiki: the alliance's own pages. All of them are loaded at once; ?page=<id> names the open one.
(function () {
    'use strict';

    const $ = id => document.getElementById(id);
    const CAN_MANAGE = $('wiki-config').dataset.canManage === 'true';
    const MAX_IMAGE_PX = 1600;
    let pages = [];
    let editing = null;     // the page in the form ({} for a new one), null while reading
    let saved = '';         // the form as it was opened or last saved
    let versions = [];

    function el(tag, className, ...children) {
        const node = document.createElement(tag);
        if (className) node.className = className;
        node.append(...children.filter(c => c != null));
        return node;
    }

    const when = s => {
        const d = new Date(/[TZ]/.test(s) ? s : s.replace(' ', 'T') + 'Z');
        return isNaN(d) ? '' : d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' })
            + ', ' + d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
    };
    const byTitle = t => pages.find(p => p.title.toLowerCase() === t.trim().toLowerCase());
    const pageUrl = id => id ? '/wiki?page=' + id : '/wiki';
    const currentId = () => Number(new URLSearchParams(location.search).get('page')) || 0;

    // ---- Markup ----

    function safeUrl(u) {
        return /^https?:\/\//i.test(u) || /^\/(?!\/)/.test(u) ? u : null;
    }

    function pageLink(title) {
        const p = byTitle(title);
        const a = el('a', p ? '' : 'missing', title);
        if (p) {
            a.href = pageUrl(p.id);
            a.dataset.page = p.id;
        } else {
            a.title = I18n.t('This page does not exist yet');
        }
        return a;
    }

    const INLINE = /!\[([^\]\n]*)\]\(img:(\d+)\)|\[\[([^\]\n]+)\]\]|\[([^\]\n]+)\]\(([^)\s]+)\)|\*\*(.+?)\*\*|\*([^*\n]+)\*|(https?:\/\/[^\s<>")\]]*[^\s<>")\].,;:!?])/;

    function inline(parent, text) {
        let m;
        while ((m = INLINE.exec(text))) {
            parent.append(text.slice(0, m.index));
            text = text.slice(m.index + m[0].length);
            if (m[2]) {
                const img = el('img');
                img.src = '/api/wiki/images/' + m[2];
                img.alt = m[1];
                img.loading = 'lazy';
                parent.append(img);
            } else if (m[3]) {
                parent.append(pageLink(m[3]));
            } else if (m[5] || m[8]) {
                const url = safeUrl(m[5] || m[8]);
                if (!url) { parent.append(m[0]); continue; }
                const a = el('a');
                a.href = url;
                if (url[0] !== '/') { a.target = '_blank'; a.rel = 'noopener noreferrer'; }
                if (m[4]) inline(a, m[4]); else a.textContent = url;
                parent.append(a);
            } else {
                const node = el(m[6] ? 'strong' : 'em');
                inline(node, m[6] || m[7]);
                parent.append(node);
            }
        }
        parent.append(text);
        return parent;
    }

    const cells = line => line.trim().replace(/^\||\|$/g, '').split('|').map(c => c.trim());

    function table(lines) {
        const headed = lines.length > 1 && /^[\s|:-]+$/.test(lines[1]);
        const t = el('table', 'data-table');
        const row = (line, tag) => el('tr', '', ...cells(line).map(c => inline(el(tag), c)));
        if (headed) t.append(el('thead', '', row(lines[0], 'th')));
        t.append(el('tbody', '', ...lines.slice(headed ? 2 : 0).map(l => row(l, 'td'))));
        return el('div', 'table-scroll', t);
    }

    const KINDS = [
        [/^#{1,6}\s+/, 'h'], [/^\s*[-*]\s+/, 'ul'], [/^\s*\d+[.)]\s+/, 'ol'], [/^>\s?/, 'quote'], [/^\s*\|/, 'table'], [/^-{3,}\s*$/, 'hr'],
    ];
    const kindOf = line => !line.trim() ? '' : (KINDS.find(k => k[0].test(line)) || [null, 'p'])[1];

    function render(text) {
        const out = [];
        const lines = text.split('\n');
        for (let i = 0; i < lines.length;) {
            const kind = kindOf(lines[i]);
            const block = [lines[i++]];
            if (!kind) continue;
            if (kind === 'hr') { out.push(el('hr')); continue; }
            if (kind === 'h') {
                const level = block[0].indexOf(' ');
                out.push(inline(el('h' + Math.min(5, Math.max(3, level + 1))), block[0].slice(level).trim()));
                continue;
            }
            while (i < lines.length && kindOf(lines[i]) === kind) block.push(lines[i++]);
            const strip = re => block.map(l => l.replace(re, ''));
            if (kind === 'table') out.push(table(block));
            else if (kind === 'quote') out.push(inline(el('blockquote'), strip(/^>\s?/).join('\n')));
            else if (kind === 'p') out.push(inline(el('p'), block.join('\n')));
            else {
                const list = el(kind, '', ...strip(kind === 'ul' ? /^\s*[-*]\s+/ : /^\s*\d+[.)]\s+/).map(t => inline(el('li'), t)));
                if (kind === 'ol') list.start = parseInt(block[0], 10);
                out.push(list);
            }
        }
        return out;
    }

    // ---- Reading ----

    function link(p, className, ...children) {
        const a = el('a', className, ...children);
        a.href = pageUrl(p.id);
        a.dataset.page = p.id;
        return a;
    }

    function drawList() {
        const q = $('wiki-search').value.trim();
        const hits = QuickSearch.filter(pages, q, p => p.title + ' ' + p.category + ' ' + p.body);
        const cats = [...new Set(hits.map(p => p.category))].sort((a, b) => !a - !b || a.localeCompare(b));
        const nodes = [];
        cats.forEach(c => {
            const head = el('h3', 'wiki-cat', c || 'Other');
            if (c) noTranslate(head);
            nodes.push(head);
            hits.filter(p => p.category === c).sort((a, b) => a.title.localeCompare(b.title)).forEach(p => {
                const a = link(p, 'wiki-link', p.pinned ? svgIcon('pin', 13) : null, noTranslate(el('span', '', p.title)));
                if (p.id === currentId()) a.setAttribute('aria-current', 'page');
                nodes.push(a);
            });
        });
        if (!hits.length && q) nodes.push(el('p', 'wiki-none', 'Nothing found.'));
        $('wiki-list').replaceChildren(...nodes);
    }

    function tiles(heading, list) {
        if (!list.length) return [];
        return [el('h3', '', heading), el('div', 'wiki-tiles', ...list.map(p => link(p, 'wiki-tile',
            noTranslate(el('strong', '', p.title)), noTranslate(el('span', '', [p.category, when(p.updated_at)].filter(Boolean).join(' · '))))))];
    }

    function drawView() {
        const id = currentId();
        const p = pages.find(x => x.id === id);
        $('wiki').classList.toggle('open', !!id || !!editing);
        $('wiki-view').style.display = editing ? 'none' : 'block';
        if (CAN_MANAGE) $('wiki-form').style.display = editing ? 'block' : 'none';
        if (editing) return;
        if (!p) {
            $('wiki-view').replaceChildren(...(id ? [el('p', 'wiki-none', 'This page no longer exists')]
                : !pages.length ? [el('p', 'wiki-none', 'No pages yet.')]
                    : [...tiles('Pinned', pages.filter(x => x.pinned)),
                        ...tiles('Recently changed', [...pages].sort((a, b) => b.updated_at.localeCompare(a.updated_at)).slice(0, 6))]));
            return;
        }
        const head = el('div', 'wiki-head', noTranslate(el('h2', '', p.title)));
        if (CAN_MANAGE) {
            head.append(rowActionBtn('btn btn-secondary btn-sm', 'pencil', 'Edit', () => edit(p)),
                rowActionBtn('btn btn-secondary btn-sm', 'history', 'History', () => showHistory(p)),
                rowActionBtn('btn btn-danger btn-sm', 'trash', 'Delete', () => remove(p)));
        }
        const meta = el('p', 'wiki-meta', noTranslate(el('span', '', [p.category, when(p.updated_at), p.updated_by].filter(Boolean).join(' · '))));
        $('wiki-view').replaceChildren(head, meta, el('div', 'wiki-text tl-text', ...render(p.body)));
    }

    function draw() { drawList(); drawView(); }

    async function load() {
        const res = await fetch('/api/wiki');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        pages = await res.json();
        draw();
    }

    // Leaves the form if there is one. False when unsaved text should stay.
    async function leaveForm() {
        if (editing && formState() !== saved && !await showConfirm('Your changes are not saved.', 'Discard', 'Discard changes?')) return false;
        editing = null;
        return true;
    }

    async function go(id) {
        if (!await leaveForm()) return;
        history.pushState(null, '', pageUrl(id));
        draw();
        $('wiki').scrollIntoView({ block: 'nearest' });
    }

    // ---- Writing ----

    const formState = () => JSON.stringify([$('wiki-title').value, $('wiki-category').value, $('wiki-pinned').checked, $('wiki-body').value]);

    function preview(on) {
        $('wiki-preview-btn').setAttribute('aria-pressed', on);
        $('wiki-preview').style.display = on ? 'block' : 'none';
        $('wiki-body').style.display = on ? 'none' : 'block';
        if (on) $('wiki-preview').replaceChildren(...render($('wiki-body').value));
    }

    async function edit(p) {
        if (!await leaveForm()) return;
        editing = p;
        $('wiki-title').value = p.title || '';
        $('wiki-category').value = p.category || '';
        $('wiki-pinned').checked = !!p.pinned;
        $('wiki-body').value = p.body || '';
        saved = formState();
        $('wiki-categories').replaceChildren(...[...new Set(pages.map(x => x.category).filter(Boolean))].sort().map(c => {
            const o = el('option');
            o.value = c;
            return o;
        }));
        const first = el('option', '', I18n.t('Link to a page...'));
        first.value = '';
        $('wiki-page-link').replaceChildren(first, ...pages.filter(x => x.id !== p.id).map(x => {
            const o = el('option', '', x.title);
            o.value = x.title;
            return o;
        }));
        preview(false);
        drawView();
        $('wiki-title').focus();
    }

    async function save() {
        const btn = $('wiki-save');
        btn.disabled = true;
        try {
            const res = await fetch('/api/wiki' + (editing.id ? '/' + editing.id : ''), {
                method: editing.id ? 'PUT' : 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    title: $('wiki-title').value, category: $('wiki-category').value,
                    pinned: $('wiki-pinned').checked, body: $('wiki-body').value, version: editing.version || 0,
                }),
            });
            if (!res.ok) { showToast((await res.text()).trim() || 'Save failed.', 'error', 7000); return; }
            const { id } = await res.json();
            editing = null;
            if (id !== currentId()) history.pushState(null, '', pageUrl(id));
            await load();
            showToast('Page saved.');
        } catch {
            showToast('Save failed.', 'error');
        } finally {
            btn.disabled = false;
        }
    }

    async function remove(p) {
        if (!await showConfirm(I18n.t('The page and its history will be deleted. This cannot be undone.') + ' (' + p.title + ')', 'Delete', 'Delete page?')) return;
        const res = await fetch('/api/wiki/' + p.id, { method: 'DELETE' });
        if (!res.ok) { showToast((await res.text()).trim() || 'Delete failed.', 'error'); return; }
        history.replaceState(null, '', pageUrl(0));
        await load();
        showToast('Page deleted.');
    }

    async function showHistory(p) {
        const res = await fetch('/api/wiki/' + p.id + '/versions');
        if (!res.ok) { showToast('Failed to load data.', 'error'); return; }
        versions = await res.json();
        $('wiki-version').replaceChildren(...versions.map((v, i) => {
            const o = el('option', '', [when(v.updated_at), v.updated_by].filter(Boolean).join(' · '));
            o.value = i;
            return o;
        }));
        drawVersion();
        $('wiki-history-modal').style.display = 'flex';
    }

    function drawVersion() {
        const i = Number($('wiki-version').value);
        $('wiki-version-text').replaceChildren(...render(versions[i].body));
        $('wiki-restore').disabled = i === 0;   // the newest is the page as it is
    }

    // Replaces the selection through execCommand, which keeps the browser's undo working.
    function insert(text, selectFrom, selectTo) {
        const ta = $('wiki-body');
        preview(false);
        ta.focus();
        const at = ta.selectionStart;
        if (!document.execCommand('insertText', false, text)) ta.setRangeText(text, at, ta.selectionEnd, 'end');
        if (selectFrom !== undefined) ta.setSelectionRange(at + selectFrom, at + selectTo);
    }

    function wrap(before, after, filler) {
        const ta = $('wiki-body');
        const text = ta.value.slice(ta.selectionStart, ta.selectionEnd) || I18n.t(filler);
        insert(before + text + after, before.length, before.length + text.length);
    }

    // A block starts on a line of its own.
    function lineStart() {
        const ta = $('wiki-body');
        return ta.selectionStart === 0 || ta.value[ta.selectionStart - 1] === '\n' ? '' : '\n';
    }

    const TOOLS = {
        heading: () => wrap(lineStart() + '## ', '\n', 'Heading'),
        bold: () => wrap('**', '**', 'Text'),
        list: () => {
            const ta = $('wiki-body');
            const text = ta.value.slice(ta.selectionStart, ta.selectionEnd) || I18n.t('Text');
            insert(lineStart() + text.split('\n').map(l => '- ' + l).join('\n') + '\n');
        },
        table: () => {
            const c = I18n.t('Column'), t = I18n.t('Text');
            insert(`${lineStart()}| ${c} 1 | ${c} 2 |\n|---|---|\n| ${t} | ${t} |\n| ${t} | ${t} |\n`);
        },
        link: () => {
            const ta = $('wiki-body');
            const text = ta.value.slice(ta.selectionStart, ta.selectionEnd) || I18n.t('Text');
            insert(`[${text}](https://)`, text.length + 3, text.length + 11);
        },
        image: () => $('wiki-file').click(),
    };

    async function addImage(file) {
        try {
            const img = await createImageBitmap(file);
            const scale = Math.min(1, MAX_IMAGE_PX / Math.max(img.width, img.height));
            const canvas = document.createElement('canvas');
            canvas.width = Math.round(img.width * scale);
            canvas.height = Math.round(img.height * scale);
            const ctx = canvas.getContext('2d');
            ctx.fillStyle = 'white';   // JPEG has no transparency
            ctx.fillRect(0, 0, canvas.width, canvas.height);
            ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
            const blob = await new Promise(done => canvas.toBlob(done, 'image/jpeg', 0.86));
            const res = await fetch('/api/wiki/images', { method: 'POST', body: blob });
            if (!res.ok) { showToast((await res.text()).trim(), 'error'); return; }
            insert(`${lineStart()}![](img:${(await res.json()).id})\n`);
        } catch {
            showToast('This picture cannot be read.', 'error');
        }
    }

    document.addEventListener('DOMContentLoaded', () => {
        const search = $('wiki-search'), clear = $('wiki-search-clear');
        const onSearch = () => { clear.style.display = search.value ? '' : 'none'; drawList(); };
        search.addEventListener('input', onSearch);
        clear.addEventListener('click', () => { search.value = ''; onSearch(); search.focus(); });
        document.querySelector('.wiki').addEventListener('click', e => {
            const a = e.target.closest('a[data-page]');
            if (!a || e.ctrlKey || e.metaKey || e.shiftKey) return;
            e.preventDefault();
            if (!a.closest('#wiki-preview')) go(Number(a.dataset.page));
        });
        $('wiki-back').addEventListener('click', () => go(0));
        window.addEventListener('popstate', async () => {
            if (editing && formState() !== saved) { history.pushState(null, '', pageUrl(editing.id)); return; }
            editing = null;
            draw();
        });
        if (CAN_MANAGE) {
            $('wiki-new').addEventListener('click', () => edit({ title: '', category: (pages.find(p => p.id === currentId()) || {}).category }));
            $('wiki-form').addEventListener('submit', e => { e.preventDefault(); save(); });
            $('wiki-cancel').addEventListener('click', async () => { if (await leaveForm()) drawView(); });
            $('wiki-preview-btn').addEventListener('click', () => preview($('wiki-preview').style.display === 'none'));
            $('wiki-tools').addEventListener('click', e => {
                const b = e.target.closest('[data-tool]');
                if (b) TOOLS[b.dataset.tool]();
            });
            $('wiki-page-link').addEventListener('change', e => {
                if (e.target.value) insert(`[[${e.target.value}]]`);
                e.target.value = '';
            });
            $('wiki-file').addEventListener('change', e => {
                if (e.target.files[0]) addImage(e.target.files[0]);
                e.target.value = '';
            });
            $('wiki-body').addEventListener('paste', e => {
                const file = [...e.clipboardData.files].find(f => f.type.startsWith('image/'));
                if (file) { e.preventDefault(); addImage(file); }
            });
            $('wiki-version').addEventListener('change', drawVersion);
            $('wiki-history-close').addEventListener('click', () => { $('wiki-history-modal').style.display = ''; });
            $('wiki-restore').addEventListener('click', async () => {
                const v = versions[Number($('wiki-version').value)];
                const p = pages.find(x => x.id === v.id);
                $('wiki-history-modal').style.display = '';
                await edit(p);
                $('wiki-title').value = v.title;
                $('wiki-category').value = v.category;
                $('wiki-body').value = v.body;
                showToast('Check the text, then save it.', 'info');
            });
            window.addEventListener('beforeunload', e => { if (editing && formState() !== saved) e.preventDefault(); });
        }
        load();
    });
})();
