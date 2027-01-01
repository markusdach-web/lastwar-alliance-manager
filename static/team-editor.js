// team-editor.js - the T1–T4 fields (type and power) shared by the member modal and My Profile.
// Powers are typed in millions, as the game shows them, and stored in full units.

const TEAM_TYPES = ['Tank', 'Aircraft', 'Missile', 'Tank Hybrid', 'Aircraft Hybrid', 'Missile Hybrid'];

// Builds the four rows inside container. A member recorded before teams existed has only a
// primary squad: that fills T1.
// officer = another member's teams: hero pictures can be added, a lineup suggested.
function renderTeamEditor(container, member, officer = false) {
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
    const suggestions = document.createElement('div');
    suggestions.className = 'lineups';
    container.append(...(officer ? [lineups, suggestions] : [suggestions, lineups]));
    lineupsDrawn = startLineups(member, officer, lineups, levels, suggestions);
}

// ---- Lineups: which hero stands where ----

let lineup = null;      // hero ids [team][slot], 0 = nobody; null until the hero list is there
let lineupsDrawn = null; // settles once the open editor shows its lineups
let heroList = null;    // the request, made once per page

const DOUBLE_TAP = 500; // ms between the two taps
const TOUCH_HOLD = 300; // ms a finger rests before it drags
const HERO_FRONT = 2;   // slots 0-1 stand in front, 2-4 behind

async function startLineups(member, officer, box, levelBox, suggestionBox) {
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
    const saved = [0, 1, 2, 3].map(t => [0, 1, 2, 3, 4].map(s => member.team_heroes?.[t]?.[s] || 0));
    lineup = structuredClone(saved);
    const setLineup = lineupEditor(box, heroes, lineup, 'Lineup', startHeroLevels(levelBox, member.hero_levels, member.companions), levelBox, officer);
    if (member.id) startSuggestions(suggestionBox, member.id, officer, heroes, saved, setLineup);
}

// Draws the four teams and the hero list into box and keeps lineup in step with what the
// user does. Returns the function that puts another lineup in.
function lineupEditor(box, heroes, lineup, caption, showLevels = () => {}, below = '', canUpload = false) {
    const byId = new Map(heroes.map(h => [h.id, h]));
    let picked = null;      // the hero tapped last; one from the list waits for its place
    let place = null;       // the empty place [team, slot] tapped last, waiting for a hero
    let tapped = { id: 0, at: 0 };  // for the double tap that takes a hero out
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
        picked = place = null;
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
            b.setAttribute('aria-pressed', String(to) === String(place));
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
        title.textContent = caption;
        const hint = document.createElement('p');
        hint.className = 'lineup-hint';
        hint.textContent = 'Tap a hero and an empty place to put it there. To move a hero, hold and drag it; a double tap takes it out. The two upper places are the front row.';
        const list = document.createElement('div');
        list.className = 'hero-list';
        list.append(...heroes.filter(h => !placeOf(h.id)).map(h => tile(h.id, null)));
        box.replaceChildren(title, hint, teams, list, below, ...(canUpload ? [pictureUpload()] : []));
    }

    // Several pictures at once, each named after its hero ("Kimberly.png");
    // "Kimberly 30.png" is its look with a level 30 weapon.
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
        btn.title = 'Choose several pictures at once, each named after its hero. Add 30 for the look with a level 30 weapon: Kimberly 30.png';
        btn.append(svgIcon('photo', 14), ' Upload hero pictures');
        btn.addEventListener('click', () => files.click());
        files.addEventListener('change', async () => {
            btn.disabled = true;
            const missed = [];
            let saved = 0;
            for (const file of files.files) {
                const [, name, look] = file.name.replace(/\.[^.]+$/, '').trim().match(/^(.*?)(?:[ _-]*(30))?$/);
                const h = heroes.find(x => foldSearch(x.name) === foldSearch(name));
                try {
                    if (!h) throw new Error('no hero of that name');
                    const res = await fetch(`/api/heroes?name=${encodeURIComponent(h.name)}${look ? '&look=30' : ''}`, { method: 'POST', body: file });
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

    // A click never moves a hero that has its place: it only shows the hero's card.
    box.addEventListener('click', e => {
        if (dragged) { dragged = false; return; }
        const b = e.target.closest('.hero-tile');
        if (!b) return;
        const id = Number(b.dataset.hero) || 0;
        const to = b.dataset.place ? b.dataset.place.split(',').map(Number) : null;
        const twice = id && id === tapped.id && e.timeStamp - tapped.at < DOUBLE_TAP;
        tapped = { id, at: e.timeStamp };
        if (to && twice) {
            move(id, null);
            place = to;         // the next hero tapped goes here
            showLevels(null);
        } else if (to && id) {
            picked = id;
            place = null;
            showLevels(byId.get(id));
        } else if (to) {
            if (picked && !placeOf(picked)) { move(picked, to); return; }
            picked = null;
            place = String(place) === String(to) ? null : to;
        } else if (place) {
            showLevels(byId.get(id), false);
            move(id, place);
            return;
        } else {
            picked = picked === id ? null : id;
            showLevels(picked && byId.get(id));
        }
        draw();
    });

    // A mouse drags at once. A finger has to rest on the hero first, or the page scrolls.
    let ghost = null;
    box.addEventListener('touchmove', e => { if (ghost) e.preventDefault(); }, { passive: false });
    box.addEventListener('contextmenu', e => { if (ghost) e.preventDefault(); });
    box.addEventListener('pointerdown', e => {
        dragged = false;
        const b = e.target.closest('[data-hero]');
        if (!b || !e.isPrimary || e.button !== 0) return;
        const id = Number(b.dataset.hero);
        const mouse = e.pointerType === 'mouse';
        const lift = ev => {
            ghost = face(byId.get(id));
            ghost.classList.add('hero-ghost');
            document.body.append(ghost);
            b.classList.add('dragging');
            follow(ev);
        };
        const follow = ev => {
            if (ghost) {
                ghost.style.left = `${ev.clientX}px`;
                ghost.style.top = `${ev.clientY}px`;
            } else if (Math.hypot(ev.clientX - e.clientX, ev.clientY - e.clientY) >= (mouse ? 5 : 10)) {
                if (mouse) lift(ev); else stop(ev);
            }
        };
        const stop = ev => {
            clearTimeout(hold);
            document.removeEventListener('pointermove', follow);
            document.removeEventListener('pointerup', stop);
            document.removeEventListener('pointercancel', stop);
            if (!ghost) return;
            ghost.remove();
            ghost = null;
            b.classList.remove('dragging');
            dragged = true;
            setTimeout(() => { dragged = false; }, 50);    // no click follows a drop elsewhere
            const to = ev.type === 'pointerup' ? targetAt(ev) : undefined;
            if (to !== undefined) move(id, to);
        };
        const hold = mouse ? 0 : setTimeout(() => lift(e), TOUCH_HOLD);
        if (mouse) e.preventDefault();
        document.addEventListener('pointermove', follow);
        document.addEventListener('pointerup', stop);
        document.addEventListener('pointercancel', stop);
    });

    draw();
    return other => {
        lineup.forEach((team, t) => team.splice(0, team.length, ...other[t]));
        picked = place = null;
        draw();
    };
}

const WEAPON_LOOK = 30;    // the weapon level from which the game shows a hero in its new look

// A hero's picture, as the member whose teams are open has it.
function face(h) {
    const f = document.createElement('span');
    f.className = 'hero-face';
    f.dataset.type = h.type;
    f.dataset.face = h.id;
    const picture = (heroLevels?.get(h.id)?.weapon >= WEAPON_LOOK && h.picture30) || h.picture;
    if (picture) {
        const img = document.createElement('img');
        img.src = picture;
        img.alt = '';
        img.draggable = false;
        f.append(img);
    } else {
        f.textContent = h.name.slice(0, 2);
    }
    return f;
}

// ---- Weapon, skill and equipment levels per hero ----

let companions = null;  // the server's companionLevels: gorilla and drone
let heroLevels = null;  // hero id -> the server's heroLevel; null until the hero list is there
const SKILL_MAX = -1;   // the game shows "Max" instead of a number
const SKILL_LIMIT = 40;
const SKILL_OPTIONS = [['–', 0], ['Max', SKILL_MAX], ...Array.from({ length: SKILL_LIMIT }, (_, i) => [SKILL_LIMIT - i, SKILL_LIMIT - i])];
const STAR_OPTIONS = [0, 1, 2, 3, 4, 5].map(n => ['★'.repeat(n) + '☆'.repeat(5 - n), n]);
// Top left, top right, bottom left, bottom right, as on the game's skill screen.
const HERO_SKILLS = [['Auto attack', 'crosshair'], ['Combat skill', 'bolt'], ['Passive', 'shield'], ['Skill 4', 'helmet']];

const HERO_GEAR = [['Gun', 'focus-2'], ['Armor', 'shirt'], ['Data chip', 'cpu'], ['Radar', 'radar-2']];
const HERO_TABS = ['Skills', 'Equipment', 'Weapon'];

const COMPANIONS = {
    gorilla: ['Gorilla', 'paw', ['Skills', 'Training']],
    drone: ['Drone', 'drone', ['Components', 'Skill chips']],
};
// In the game's order; the number is the skill's place in the server's list.
const GORILLA_SKILLS = [['Riot Shot', 'crosshair', 3], ["Overlord's Armor", 'shield', 1], ['Brutal Roar', 'speakerphone', 0], ['Furious Hunt', 'bolt', 2]];
const GORILLA_TRAINING = [['Attack', 'swords'], ['Defense', 'shield'], ['Survival', 'heart']];
const DRONE_PARTS = [['Radar', 'radar-2'], ['Engine', 'engine'], ['Armor', 'shirt'], ['Thermal imager', 'temperature'], ['Fuel cell', 'battery'], ['Missile', 'rocket']];
// A set's four places as the game draws them; the order is the server's.
const CHIP_PLACES = [['Top', 'focus-2'], ['Center', 'plane'], ['Left', 'bolt'], ['Right', 'hexagon']];
const starCounts = most => Array.from({ length: most + 1 }, (_, n) => [n ? `${n}★` : '–', n]);

// The fields of a card; each names its owner for a screen reader.
function levelFields(owner, store = () => {}) {
    const label = (el, text) => { el.setAttribute('aria-label', `${owner}: ${text}`); return el; };
    return {
        number(value, text, set) {
            const input = document.createElement('input');
            input.type = 'number';
            input.className = 'form-input';
            input.min = '0';
            input.step = '1';
            input.placeholder = '–';
            input.value = value || '';
            input.addEventListener('input', () => { set(parseInt(input.value, 10) || 0); store(); });
            return label(input, text);
        },
        choice(options, value, text, set) {
            const s = document.createElement('select');
            s.className = 'form-input';
            options.forEach(([t, v]) => s.add(new Option(t, v)));
            s.value = value;
            s.addEventListener('change', () => { set(Number(s.value)); store(); });
            return label(s, text);
        },
    };
}

// An icon with its fields and its name below.
function corner([text, icon], ...fields) {
    const box = document.createElement('div');
    box.className = 'hero-corner';
    const tile = document.createElement('span');
    tile.className = 'hero-corner-icon';
    tile.append(svgIcon(icon, 24));
    const caption = document.createElement('span');
    caption.className = 'hero-corner-label';
    caption.textContent = text;
    box.append(tile, ...fields, caption);
    return box;
}

function tabRow(names, current, choose) {
    const row = document.createElement('div');
    row.className = 'hero-level-tabs';
    row.append(...names.map(t => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'filter-chip';
        b.classList.toggle('active', t === current);
        b.setAttribute('aria-pressed', t === current);
        b.textContent = t;
        b.addEventListener('click', () => choose(t));
        return b;
    }));
    return row;
}

// Returns the function that shows one hero's card (null = none; scroll = bring it into
// view). Unticking the box only hides it; the levels stay.
function startHeroLevels(box, current, currentCompanions) {
    const levels = heroLevels = new Map(Object.entries(current || {}).map(([id, l]) => [Number(id), structuredClone(l)]));
    companions = structuredClone(currentCompanions) || {
        gorilla: { level: 0, skills: [0, 0, 0, 0], stars: [0, 0, 0, 0], training: [0, 0, 0] },
        drone: { level: 0, parts: [0, 0, 0, 0, 0, 0], chips: [0, 1, 2, 3].map(() => [0, 0, 0, 0]) },
    };
    let hero = null;
    let companion = null;           // 'gorilla' or 'drone' while its card is open instead of a hero's
    let tab = HERO_TABS[0];
    let scrolling = 0;
    // opt-in: whoever has no levels yet sees only the checkbox
    let open = levels.size > 0 || Boolean(currentCompanions);

    // Laid out as the game's screens of a hero: the hero in the middle, a skill or a piece
    // of equipment in each corner; the weapon's modules stand in a row below.
    function levelCard(h) {
        const l = levels.get(h.id) || { weapon: 0, skills: [0, 0, 0, 0], modules: [0, 0, 0], gear: [0, 0, 0, 0], stars: [0, 0, 0, 0] };
        const store = () => levels.set(h.id, l);
        const { number, choice } = levelFields(h.name, store);

        const views = {
            Skills: () => HERO_SKILLS.map((skill, i) => {
                const c = corner(skill, choice(SKILL_OPTIONS, l.skills[i], I18n.t(skill[0]), v => { l.skills[i] = v; }));
                // The names are the game's German ones; other languages show the kind of skill.
                if (I18n.lang === 'de' && h.skills[i]) {
                    noTranslate(c.lastChild).textContent = h.skills[i];
                    c.title = I18n.t(skill[0]);
                }
                return c;
            }),
            Equipment: () => HERO_GEAR.map((piece, i) => corner(piece,
                number(l.gear[i], I18n.t(piece[0]), v => { l.gear[i] = v; }),
                choice(STAR_OPTIONS, l.stars[i], `${I18n.t(piece[0])}, ${I18n.t('Stars')}`, v => { l.stars[i] = v; }))),
            Weapon: () => {
                const row = document.createElement('div');
                row.className = 'hero-weapon';
                const field = (text, input) => {
                    const f = document.createElement('label');
                    const caption = document.createElement('span');
                    caption.textContent = text;
                    f.append(caption, input);
                    return f;
                };
                row.append(field('Weapon level', number(l.weapon, I18n.t('Weapon level'), v => {
                    l.weapon = v;
                    store();
                    document.querySelectorAll(`[data-face="${h.id}"]`).forEach(f => f.replaceWith(face(h)));
                })),
                    ...l.modules.map((m, i) => field(`Module ${i + 1}`, number(m, I18n.t(`Module ${i + 1}`), v => { l.modules[i] = v; }))));
                return [row];
            },
        };

        const card = document.createElement('div');
        card.className = 'hero-level-card';
        card.dataset.levels = h.id;
        const name = document.createElement('strong');
        name.className = 'hero-level-name';
        name.textContent = h.name;
        card.append(noTranslate(name), tabRow(HERO_TABS, tab, t => { tab = t; draw(); }), noTranslate(face(h)), ...views[tab]());
        return card;
    }

    const companionTab = { gorilla: 'Skills', drone: 'Components' };
    let chipSet = 0;

    function companionCard(key) {
        const c = companions[key];
        const { number, choice } = levelFields(I18n.t(COMPANIONS[key][0]));
        const tiles = (parts, values, field) => parts.map((p, i) => corner(p, field(values[i], I18n.t(p[0]), v => { values[i] = v; })));
        const views = {
            Skills: () => GORILLA_SKILLS.map(([name, icon, i]) => corner([name, icon],
                choice(SKILL_OPTIONS, c.skills[i], I18n.t(name), v => { c.skills[i] = v; }),
                choice(starCounts(6), c.stars[i], `${I18n.t(name)}, ${I18n.t('Stars')}`, v => { c.stars[i] = v; }))),
            Training: () => tiles(GORILLA_TRAINING, c.training, number),
            Components: () => tiles(DRONE_PARTS, c.parts, number),
            'Skill chips': () => {
                const board = document.createElement('div');
                board.className = 'chip-board';
                const set = c.chips[chipSet];
                board.append(...CHIP_PLACES.map((place, i) => corner(place,
                    choice(starCounts(10), set[i], `${I18n.t(`Set ${chipSet + 1}`)}, ${I18n.t(place[0])}`, v => { set[i] = v; }))));
                const names = c.chips.map((_, n) => `Set ${n + 1}`);
                return [board, tabRow(names, names[chipSet], t => { chipSet = names.indexOf(t); draw(); })];
            },
        };
        const card = document.createElement('div');
        card.className = 'hero-level-card';
        card.dataset.companion = key;
        const name = document.createElement('strong');
        name.className = 'hero-level-name';
        name.textContent = COMPANIONS[key][0];
        const level = corner(['Level', COMPANIONS[key][1]], number(c.level, I18n.t('Level'), v => { c.level = v; }));
        level.classList.add('companion-level');
        const parts = document.createElement('div');
        parts.className = 'companion-parts';
        parts.append(...views[companionTab[key]]());
        card.append(name, tabRow(COMPANIONS[key][2], companionTab[key], t => { companionTab[key] = t; draw(); }), level, parts);
        return card;
    }

    function companionButtons() {
        const row = document.createElement('div');
        row.className = 'companion-buttons';
        row.append(...Object.entries(COMPANIONS).map(([key, [text, icon]]) => {
            const b = document.createElement('button');
            b.type = 'button';
            b.className = 'filter-chip';
            b.classList.toggle('active', key === companion);
            b.setAttribute('aria-pressed', key === companion);
            const caption = document.createElement('span');
            caption.textContent = text;
            b.append(svgIcon(icon, 18), caption);
            b.addEventListener('click', () => { companion = key === companion ? null : key; draw(); });
            return b;
        }));
        return row;
    }

    const title = document.createElement('label');
    title.className = 'lineup-title checkbox-label';
    const toggle = document.createElement('input');
    toggle.type = 'checkbox';
    toggle.className = 'hero-levels-toggle';
    toggle.checked = open;
    toggle.addEventListener('change', () => { open = toggle.checked; draw(); });
    const caption = document.createElement('span');
    caption.textContent = 'Enter skills, equipment and weapons';
    title.append(toggle, caption);

    function draw() {
        const hint = document.createElement('p');
        hint.className = 'lineup-hint';
        const skills = (companion ? companionTab[companion] : tab) === 'Skills';
        hint.textContent = !companion && !hero ? 'Tap a hero, the gorilla or the drone to see and enter its levels.'
            : skills ? 'Choose Max where the game shows Max.' : 'Enter the levels the game shows.';
        const card = companion ? companionCard(companion) : hero && levelCard(hero);
        box.replaceChildren(title, ...(open ? [companionButtons(), hint] : []), ...(open && card ? [card] : []));
    }
    draw();
    return (h, scroll = true) => {
        hero = h;
        if (h) companion = null;
        draw();
        // On a phone the lineup is a screen away from the card. Not before a second tap could
        // have come: the hero must not slide away from under the finger.
        clearTimeout(scrolling);
        if (h && open && scroll) scrolling = setTimeout(() => box.lastChild.scrollIntoView({ block: 'nearest', behavior: 'smooth' }), DOUBLE_TAP);
    };
}

// What the server's /teams routes take.
function readTeamEditor() {
    const n = [1, 2, 3, 4];
    return {
        powers: n.map(i => Math.round((parseFloat(document.getElementById(`team-power-${i}`).value) || 0) * 1e6)),
        types: n.map(i => document.getElementById(`team-type-${i}`).value),
        ...(lineup && { heroes: lineup }),
        ...(heroLevels && { levels: Object.fromEntries(heroLevels), companions }),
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
