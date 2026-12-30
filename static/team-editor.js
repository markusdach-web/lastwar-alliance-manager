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
    container.append(lineups);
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
    const showLevels = startHeroLevels(levelBox, currentLevels);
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
        box.replaceChildren(title, hint, teams, list, levelBox, ...(canUpload ? [pictureUpload()] : []));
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
        // A tap on a hero also opens its levels; a tap that places one leaves them open.
        if (id && (!picked || picked === id)) showLevels(picked === id ? null : byId.get(id));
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
// Top left, top right, bottom left, bottom right, as on the game's skill screen.
const HERO_SKILLS = [['Auto attack', 'crosshair'], ['Combat skill', 'bolt'], ['Passive', 'shield'], ['Skill 4', 'helmet']];

// Returns the function that shows one hero's card (null = none). Unticking the box only
// hides it; the levels stay.
function startHeroLevels(box, current) {
    const levels = heroLevels = new Map(Object.entries(current || {}).map(([id, l]) => [Number(id), { weapon: l.weapon, skills: [...l.skills] }]));
    let hero = null;
    let open = levels.size > 0;     // opt-in: whoever has no levels yet sees only the checkbox

    // Laid out as the game's skill screen: the hero in the middle, a skill in each corner.
    function levelCard(h) {
        const l = levels.get(h.id) || { weapon: 0, skills: [0, 0, 0, 0] };
        const store = () => levels.set(h.id, l);
        const card = document.createElement('div');
        card.className = 'hero-level-card';
        card.dataset.levels = h.id;
        const name = document.createElement('strong');
        name.className = 'hero-level-name';
        name.textContent = h.name;

        const weapon = document.createElement('label');
        weapon.className = 'hero-level-weapon';
        const weaponText = document.createElement('span');
        weaponText.textContent = 'Weapon';
        const input = document.createElement('input');
        input.type = 'number';
        input.className = 'form-input';
        input.min = '0';
        input.max = '100';
        input.step = '1';
        input.placeholder = '–';
        input.value = l.weapon || '';
        input.setAttribute('aria-label', `${h.name}: ${I18n.t('Weapon')}`);
        input.addEventListener('input', () => { l.weapon = parseInt(input.value, 10) || 0; store(); });
        weapon.append(weaponText, input);

        const skills = HERO_SKILLS.map(([label, icon], i) => {
            const box = document.createElement('label');
            box.className = 'hero-skill';
            box.title = I18n.t(label);
            const tile = document.createElement('span');
            tile.className = 'hero-skill-icon';
            tile.append(svgIcon(icon, 24));
            const s = document.createElement('select');
            s.className = 'form-input';
            s.add(new Option('–', 0));
            s.add(new Option('Max', SKILL_MAX));
            for (let n = SKILL_LIMIT; n > 0; n--) s.add(new Option(n, n));
            s.value = l.skills[i];
            s.setAttribute('aria-label', `${h.name}: ${I18n.t(label)}`);
            s.addEventListener('change', () => { l.skills[i] = Number(s.value); store(); });
            const text = document.createElement('span');
            text.className = 'hero-skill-label';
            text.textContent = label;
            // The names are the game's German ones; other languages show the kind of skill.
            if (I18n.lang === 'de' && h.skills[i]) noTranslate(text).textContent = h.skills[i];
            box.append(tile, s, text);
            return box;
        });
        card.append(noTranslate(name), noTranslate(face(h)), ...skills, weapon);
        return card;
    }

    const title = document.createElement('label');
    title.className = 'lineup-title checkbox-label';
    const toggle = document.createElement('input');
    toggle.type = 'checkbox';
    toggle.className = 'hero-levels-toggle';
    toggle.checked = open;
    toggle.addEventListener('change', () => { open = toggle.checked; draw(); });
    const caption = document.createElement('span');
    caption.textContent = 'Enter weapons and skills';
    title.append(toggle, caption);

    function draw() {
        const hint = document.createElement('p');
        hint.className = 'lineup-hint';
        hint.textContent = hero ? 'Choose Max where the game shows Max.' : 'Tap a hero to see and enter its weapon and skill levels.';
        box.replaceChildren(title, ...(open ? [hint] : []), ...(open && hero ? [levelCard(hero)] : []));
    }
    draw();
    return h => {
        hero = h;
        draw();
        // On a phone the lineup is a screen away from the card.
        if (h && open) box.lastChild.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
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
