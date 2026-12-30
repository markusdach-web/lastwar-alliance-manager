// team-editor.js - the T1–T4 fields (type and power) shared by the member modal and My Profile.
// Powers are typed in millions, as the game shows them, and stored in full units.

const TEAM_TYPES = ['Tank', 'Aircraft', 'Missile', 'Tank Hybrid', 'Aircraft Hybrid', 'Missile Hybrid'];

// Builds the four rows inside container. A member recorded before teams existed has only a
// primary squad: that fills T1.
function renderTeamEditor(container, member, canUpload = false) {
    const powers = [...(member.team_powers || [0, 0, 0, 0])];
    const types = [...(member.team_types || ['', '', '', ''])];
    if (!powers[0]) powers[0] = member.squad_power || 0;
    if (!types[0]) types[0] = member.squad_type || '';

    container.replaceChildren(...powers.map((power, i) => {
        const row = document.createElement('div');
        row.className = 'form-row';

        const typeGroup = document.createElement('div');
        typeGroup.className = 'form-group';
        const typeLabel = document.createElement('label');
        typeLabel.htmlFor = `team-type-${i + 1}`;
        typeLabel.textContent = `T${i + 1} Type:`;
        const select = document.createElement('select');
        select.id = typeLabel.htmlFor;
        select.className = 'form-input';
        select.add(new Option('Unknown', ''));
        TEAM_TYPES.forEach(t => select.add(new Option(t, t)));
        select.value = types[i];
        typeGroup.append(typeLabel, select);

        const powerGroup = document.createElement('div');
        powerGroup.className = 'form-group';
        const powerLabel = document.createElement('label');
        powerLabel.htmlFor = `team-power-${i + 1}`;
        powerLabel.textContent = `T${i + 1} Power (M):`;
        const input = document.createElement('input');
        input.type = 'number';
        input.id = powerLabel.htmlFor;
        input.className = 'form-input';
        input.min = '0';
        input.step = 'any';
        input.placeholder = '40.16';
        input.value = power ? power / 1e6 : '';
        powerGroup.append(powerLabel, input);

        row.append(typeGroup, powerGroup);
        return row;
    }));
    const lineups = document.createElement('div');
    lineups.className = 'lineups';
    const levels = document.createElement('div');
    levels.className = 'hero-levels';
    container.append(lineups, levels);
    lineupsDrawn = startLineups(lineups, member.team_heroes, canUpload, levels, member.hero_levels);
}

// ---- Lineups: which hero stands where ----

let lineup = null;      // hero ids [team][slot], 0 = nobody; null until the hero list is there
let lineupsDrawn = null; // settles once the open editor shows its lineups
let heroList = null;    // the request, made once per page

const HERO_FRONT = 2;   // slots 0-1 stand in front, 2-4 behind

async function startLineups(box, current, canUpload, levelBox, currentLevels) {
    lineup = null;
    heroLevels = null;
    heroList = heroList || fetch('/api/heroes').then(r => r.ok ? r.json() : Promise.reject(new Error('heroes')));
    let heroes;
    try {
        heroes = await heroList;
    } catch {
        heroList = null;    // the next opening tries again; saving leaves the lineup alone
        return;
    }
    if (!box.isConnected) return;   // another member was opened meanwhile
    lineup = [0, 1, 2, 3].map(t => [0, 1, 2, 3, 4].map(s => (current && current[t] && current[t][s]) || 0));
    const byId = new Map(heroes.map(h => [h.id, h]));
    const drawLevels = startHeroLevels(levelBox, currentLevels);
    let picked = null;      // the hero id tapped, waiting for its place
    let dragged = false;    // the click that ends a drag is not a tap

    const placeOf = id => {
        for (let t = 0; t < lineup.length; t++) {
            const s = lineup[t].indexOf(id);
            if (s >= 0) return [t, s];
        }
        return null;
    };

    // to = [team, slot], or null for the list. Whoever stood there takes the hero's old place.
    function move(id, to) {
        const from = placeOf(id);
        const there = to ? lineup[to[0]][to[1]] : 0;
        if (from) lineup[from[0]][from[1]] = there === id ? 0 : there;
        if (to) lineup[to[0]][to[1]] = id;
        picked = null;
        draw();
    }

    function tile(id, to) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'hero-tile';
        if (to) b.dataset.place = to.join();
        const h = byId.get(id);
        if (h) {
            b.dataset.hero = id;
            b.title = h.name;
            b.setAttribute('aria-pressed', id === picked);
            const name = document.createElement('span');
            name.className = 'hero-name';
            name.textContent = h.name;
            b.append(face(h), noTranslate(name));
            noTranslate(b);
        } else {
            b.setAttribute('aria-label', I18n.t('Empty place'));
            const empty = document.createElement('span');
            empty.className = 'hero-face hero-empty';
            b.append(empty);
        }
        return b;
    }

    function draw() {
        const teams = document.createElement('div');
        teams.className = 'lineup-teams';
        lineup.forEach((slots, t) => {
            const team = document.createElement('div');
            team.className = 'lineup-team';
            const head = document.createElement('strong');
            head.textContent = `T${t + 1}`;
            const row = (from, to) => {
                const r = document.createElement('div');
                r.className = 'lineup-row';
                r.append(...slots.slice(from, to).map((id, i) => tile(id, [t, from + i])));
                return r;
            };
            team.append(head, row(0, HERO_FRONT), row(HERO_FRONT, slots.length));
            teams.append(team);
        });
        const title = document.createElement('p');
        title.className = 'lineup-title';
        title.textContent = 'Lineup';
        const hint = document.createElement('p');
        hint.className = 'lineup-hint';
        hint.textContent = 'Drag a hero to its place, or tap the hero and then the place. The two upper places are the front row.';
        const list = document.createElement('div');
        list.className = 'hero-list';
        if (picked && placeOf(picked)) {
            const out = tile(0, null);
            out.removeAttribute('aria-label');
            const label = document.createElement('span');
            label.className = 'hero-out';
            label.textContent = 'Take out';
            out.append(label);
            list.append(out);
        }
        list.append(...heroes.filter(h => !placeOf(h.id)).map(h => tile(h.id, null)));
        box.replaceChildren(title, hint, teams, list, ...(canUpload ? [pictureUpload()] : []));
        drawLevels(heroes);
    }

    // Several pictures at once, each named after its hero ("Kimberly.png").
    function pictureUpload() {
        const files = document.createElement('input');
        files.type = 'file';
        files.accept = 'image/*';
        files.multiple = true;
        files.hidden = true;
        files.setAttribute('aria-label', I18n.t('Upload hero pictures'));
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'btn btn-secondary btn-sm';
        btn.title = 'Choose several pictures at once, each named after its hero';
        btn.append(svgIcon('photo', 14), ' Upload hero pictures');
        btn.addEventListener('click', () => files.click());
        files.addEventListener('change', async () => {
            btn.disabled = true;
            const missed = [];
            let saved = 0;
            for (const file of files.files) {
                const name = file.name.replace(/\.[^.]+$/, '').trim();
                const h = heroes.find(x => foldSearch(x.name) === foldSearch(name));
                try {
                    if (!h) throw new Error('no hero of that name');
                    const res = await fetch(`/api/heroes?name=${encodeURIComponent(h.name)}`, { method: 'POST', body: file });
                    if (!res.ok) throw new Error(await res.text());
                    saved++;
                } catch (error) {
                    console.error('Hero picture not saved:', file.name, error);
                    missed.push(name);
                }
            }
            showToast(`${saved} hero pictures saved.`, saved ? 'success' : 'error');
            if (missed.length) showToast(`Not saved: ${missed.join(', ')}`, 'error', 12000);
            const res = await fetch('/api/heroes');
            if (res.ok) {
                const fresh = await res.json();
                heroList = Promise.resolve(fresh);
                fresh.forEach(h => byId.set(h.id, h));
                heroes = fresh;
            }
            draw();
        });
        const row = document.createElement('div');
        row.className = 'hero-upload';
        row.append(btn, files);
        return row;
    }

    const targetAt = e => {
        const at = document.elementFromPoint(e.clientX, e.clientY);
        if (!at || !box.contains(at)) return undefined;
        const place = at.closest('[data-place]');
        if (place) return place.dataset.place.split(',').map(Number);
        return at.closest('.hero-list') ? null : undefined;
    };

    box.addEventListener('click', e => {
        if (dragged) { dragged = false; return; }
        const list = e.target.closest('.hero-list');
        const b = e.target.closest('.hero-tile');
        if (!b && !(list && picked)) return;
        const id = b ? Number(b.dataset.hero) || 0 : 0;
        const to = b && b.dataset.place ? b.dataset.place.split(',').map(Number) : null;
        if (picked && picked === id) picked = null;
        else if (picked && to) { move(picked, to); return; }
        else if (picked && placeOf(picked)) {   // a hero from the list takes the place, anything else empties it
            if (id) move(id, placeOf(picked)); else move(picked, null);
            return;
        }
        else picked = id || null;
        draw();
    });

    // Dragging is for the mouse; on a phone the same gesture scrolls, so there one taps.
    box.addEventListener('pointerdown', e => {
        dragged = false;
        const b = e.target.closest('[data-hero]');
        if (!b || e.pointerType !== 'mouse' || e.button !== 0) return;
        const id = Number(b.dataset.hero);
        let ghost = null;
        const follow = ev => {
            if (!ghost) {
                if (Math.hypot(ev.clientX - e.clientX, ev.clientY - e.clientY) < 5) return;
                ghost = face(byId.get(id));
                ghost.classList.add('hero-ghost');
                document.body.append(ghost);
                b.classList.add('dragging');
            }
            ghost.style.left = `${ev.clientX}px`;
            ghost.style.top = `${ev.clientY}px`;
        };
        const stop = ev => {
            document.removeEventListener('pointermove', follow);
            document.removeEventListener('pointerup', stop);
            document.removeEventListener('pointercancel', stop);
            if (!ghost) return;
            ghost.remove();
            b.classList.remove('dragging');
            dragged = true;
            setTimeout(() => { dragged = false; });    // no click follows a drop elsewhere
            const to = ev.type === 'pointerup' ? targetAt(ev) : undefined;
            if (to !== undefined) move(id, to);
        };
        e.preventDefault();
        document.addEventListener('pointermove', follow);
        document.addEventListener('pointerup', stop);
        document.addEventListener('pointercancel', stop);
    });

    draw();
}

function face(h) {
    const f = document.createElement('span');
    f.className = 'hero-face';
    f.dataset.type = h.type;
    if (h.picture) {
        const img = document.createElement('img');
        img.src = h.picture;
        img.alt = '';
        img.draggable = false;
        f.append(img);
    } else {
        f.textContent = h.name.slice(0, 2);
    }
    return f;
}

// ---- Weapon and skill levels per hero ----

let heroLevels = null;  // hero id -> {weapon, skills}; null until the hero list is there
const SKILL_MAX = -1;   // the game shows "Max" instead of a number
const SKILL_LIMIT = 40;

// Returns the function that draws the table: a row for every hero in the lineup, with
// levels, or added by hand. Unticking the box only hides the table; the levels stay.
function startHeroLevels(box, current) {
    const levels = heroLevels = new Map(Object.entries(current || {}).map(([id, l]) => [Number(id), { weapon: l.weapon, skills: [...l.skills] }]));
    const added = new Set(levels.keys());
    let open = levels.size > 0;     // opt-in: whoever has no levels yet sees only the checkbox

    function levelRow(h) {
        const l = levels.get(h.id) || { weapon: 0, skills: [0, 0, 0, 0] };
        const store = () => { levels.set(h.id, l); added.add(h.id); };
        const row = document.createElement('div');
        row.className = 'hero-level-row';
        row.dataset.levels = h.id;
        const name = document.createElement('span');
        name.className = 'hero-level-name';
        name.textContent = h.name;
        const who = document.createElement('span');
        who.className = 'hero-level-hero';
        who.append(face(h), name);
        const weapon = document.createElement('input');
        weapon.type = 'number';
        weapon.className = 'form-input';
        weapon.min = '0';
        weapon.max = '100';
        weapon.step = '1';
        weapon.value = l.weapon || '';
        weapon.setAttribute('aria-label', `${h.name}: ${I18n.t('Weapon')}`);
        weapon.addEventListener('input', () => { l.weapon = parseInt(weapon.value, 10) || 0; store(); });
        const skills = l.skills.map((value, i) => {
            const s = document.createElement('select');
            s.className = 'form-input';
            s.add(new Option('–', 0));
            s.add(new Option('Max', SKILL_MAX));
            for (let n = SKILL_LIMIT; n > 0; n--) s.add(new Option(n, n));
            s.value = value;
            s.setAttribute('aria-label', `${h.name}: ${I18n.t('Skill')} ${i + 1}`);
            s.addEventListener('change', () => { l.skills[i] = Number(s.value); store(); });
            return s;
        });
        row.append(noTranslate(who), weapon, ...skills);
        return row;
    }

    return function draw(list) {
        const inLineup = new Set(lineup.flat());
        const shown = list.filter(h => inLineup.has(h.id) || added.has(h.id));
        const title = document.createElement('label');
        title.className = 'lineup-title checkbox-label';
        const toggle = document.createElement('input');
        toggle.type = 'checkbox';
        toggle.className = 'hero-levels-toggle';
        toggle.checked = open;
        toggle.addEventListener('change', () => { open = toggle.checked; body.hidden = !open; });
        const caption = document.createElement('span');
        caption.textContent = 'Enter weapons and skills';
        title.append(toggle, caption);
        const body = document.createElement('div');
        body.hidden = !open;
        const hint = document.createElement('p');
        hint.className = 'lineup-hint';
        hint.textContent = 'Level of the exclusive weapon and of the four skills, in the order the game shows them. Choose Max where the game shows Max.';
        const head = document.createElement('div');
        head.className = 'hero-level-row hero-level-head';
        head.append(...['Hero', 'Weapon', 'Skill 1', 'Skill 2', 'Skill 3', 'Skill 4'].map(t => {
            const s = document.createElement('span');
            s.textContent = t;
            return s;
        }));
        const more = document.createElement('select');
        more.className = 'form-input hero-level-add';
        more.setAttribute('aria-label', I18n.t('Add a hero'));
        more.add(new Option('Add a hero', ''));
        list.filter(h => !shown.includes(h)).forEach(h => {
            const o = new Option(h.name, h.id);
            more.add(noTranslate(o));
        });
        more.addEventListener('change', () => { added.add(Number(more.value)); draw(list); });
        body.append(hint, ...(shown.length ? [head, ...shown.map(levelRow)] : []), ...(more.length > 1 ? [more] : []));
        box.replaceChildren(title, body);
    };
}

// What the server's /teams routes take.
function readTeamEditor() {
    const n = [1, 2, 3, 4];
    return {
        powers: n.map(i => Math.round((parseFloat(document.getElementById(`team-power-${i}`).value) || 0) * 1e6)),
        types: n.map(i => document.getElementById(`team-type-${i}`).value),
        ...(lineup && { heroes: lineup }),
        ...(heroLevels && { levels: Object.fromEntries(heroLevels) }),
    };
}

async function saveTeamEditor(url) {
    const res = await fetch(url, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(readTeamEditor()),
    });
    if (!res.ok) throw new Error(await res.text() || 'Failed to save teams');
}
