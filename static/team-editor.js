// team-editor.js - the T1–T4 fields (type and power) shared by the member modal and My Profile.
// Powers are typed in millions, as the game shows them, and stored in full units.

const TEAM_TYPES = ['Tank', 'Aircraft', 'Missile', 'Tank Hybrid', 'Aircraft Hybrid', 'Missile Hybrid'];

// Builds the four rows inside container. A member recorded before teams existed has only a
// primary squad: that fills T1.
function renderTeamEditor(container, member) {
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
        input.placeholder = 'e.g. 40.16';
        input.value = power ? power / 1e6 : '';
        powerGroup.append(powerLabel, input);

        row.append(typeGroup, powerGroup);
        return row;
    }));
}

// What the server's /teams routes take.
function readTeamEditor() {
    const n = [1, 2, 3, 4];
    return {
        powers: n.map(i => Math.round((parseFloat(document.getElementById(`team-power-${i}`).value) || 0) * 1e6)),
        types: n.map(i => document.getElementById(`team-type-${i}`).value),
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
