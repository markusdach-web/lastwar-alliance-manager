// lineup-suggestions.js - lineups an officer suggests to a member (loaded beside
// team-editor.js). The member's own lineup changes only when the member accepts one.

// officer: in the member dialog, where suggestions are written; otherwise My Profile, where
// they are accepted. saved = the member's lineup as stored; setLineup puts one in the editor.
function startSuggestions(box, memberId, officer, heroes, saved, setLineup) {
    const url = officer ? `/api/members/${memberId}/lineup-suggestions` : '/api/profile/me/lineup-suggestions';
    const byId = new Map(heroes.map(h => [h.id, h]));
    let suggestions = [];

    const element = (tag, className, text) => {
        const e = document.createElement(tag);
        e.className = className;
        if (text) e.textContent = text;
        return e;
    };
    const button = (text, className, onClick) => {
        const b = element('button', `btn btn-sm ${className}`, text);
        b.type = 'button';
        b.addEventListener('click', async () => {
            b.disabled = true;
            try {
                await onClick();
            } catch (error) {
                console.error('Lineup suggestion:', error);
                showToast(error.message || 'Something went wrong.', 'error');
            } finally {
                b.disabled = false;
            }
        });
        return b;
    };
    const send = async (method, query = '', body) => {
        const res = await fetch(url + query, {
            method,
            ...(body && { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }),
        });
        if (!res.ok) throw new Error((await res.text()).trim());
        return res;
    };

    async function load() {
        suggestions = await (await send('GET')).json();
        draw();
    }

    // One team of a suggestion; a place that differs from the member's lineup is marked.
    function team(slots, t) {
        const row = (from, to) => {
            const r = element('div', 'lineup-row');
            r.append(...slots.slice(from, to).map((id, i) => {
                const h = byId.get(id);
                const place = element('div', 'hero-tile');
                place.classList.toggle('hero-changed', id !== saved[t][from + i]);
                place.append(h ? noTranslate(face(h)) : element('span', 'hero-face hero-empty'));
                if (h) place.append(noTranslate(element('span', 'hero-name', h.name)));
                return place;
            }));
            return r;
        };
        const card = element('div', 'lineup-team');
        card.append(element('strong', '', `T${t + 1}`), row(0, HERO_FRONT), row(HERO_FRONT, slots.length));
        return card;
    }

    function suggestionCard(s) {
        const card = element('div', 'suggestion');
        const head = element('p', 'suggestion-head');
        setLabeledName(head, 'Suggested by ', s.author);
        head.append(element('span', 'suggestion-date', new Date(s.created_at).toLocaleDateString()));
        card.append(head);
        if (s.note) {
            const note = element('p', 'suggestion-note', s.note);
            card.append(note);
            TranslateBlock.attach(note, s.note);
        }
        const teams = element('div', 'lineup-teams');
        teams.append(...s.heroes.map((slots, t) => String(slots) === String(saved[t]) ? '' : team(slots, t)));
        const same = !teams.querySelector('.lineup-team');
        card.append(same ? element('p', 'lineup-hint', 'The lineup already looks like this.') : teams);

        const query = `?suggestion=${s.id}`;
        const actions = element('div', 'suggestion-actions');
        if (!officer) {
            actions.append(button('Use this lineup', 'btn-primary', async () => {
                if (!await showConfirm('Replace your lineup with this suggestion?', 'Use this lineup')) return;
                await send('POST', query);
                s.heroes.forEach((slots, t) => { saved[t] = [...slots]; });
                setLineup(saved);
                showToast('Lineup updated.');
                await load();
            }));
        }
        actions.append(button('Remove', 'btn-secondary', async () => {
            if (!await showConfirm('Remove this suggestion?', 'Remove')) return;
            await send('DELETE', query);
            await load();
        }));
        card.append(actions);
        return card;
    }

    function openForm() {
        const lineup = structuredClone(saved);
        const form = element('div', 'suggestion');
        const editor = element('div', '');
        const label = element('label', 'suggestion-label');
        const note = element('textarea', 'form-input');
        note.rows = 2;
        note.maxLength = 500;
        label.append(element('span', '', 'Note for the member (optional)'), note);
        const actions = element('div', 'suggestion-actions');
        actions.append(
            button('Send suggestion', 'btn-primary', async () => {
                await send('POST', '', { heroes: lineup, note: note.value });
                showToast('Suggestion saved. The member sees it on their profile.');
                await load();
            }),
            button('Cancel', 'btn-secondary', draw));
        form.append(editor, label, actions);
        lineupEditor(editor, heroes, lineup, 'New suggestion');
        draw(form);
        form.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    }

    function draw(form) {
        if (!officer && !suggestions.length) { box.replaceChildren(); return; }
        const title = element('p', 'lineup-title', 'Suggested lineups');
        const hint = element('p', 'lineup-hint', officer
            ? 'The member sees a suggestion on their profile and decides. Their own lineup stays as it is.'
            : 'Your lineup stays as it is until you use a suggestion. Places that would change have a green frame.');
        const add = button('Suggest a lineup', 'btn-secondary', openForm);
        add.classList.add('suggestion-add');
        box.replaceChildren(title, hint, ...suggestions.map(suggestionCard), ...(officer ? [form || add] : []));
    }

    load().then(() => {
        if (!officer && suggestions.length) showToast('An officer suggested a lineup for you. You find it above your lineup.', 'info', 8000);
    }).catch(error => console.error('Lineup suggestions not loaded:', error));
}
