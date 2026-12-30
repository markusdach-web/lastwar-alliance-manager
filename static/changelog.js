// The changelog page. Newest first; add an entry here with every change members can see.
// Each entry: [kind, page it is on (or ''), German title, German text, English title, English text].
// This file is public: no member names, figures or anything else about the alliance.
(() => {
    const DAYS = [
        ['2026-12-30', [
            ['new', '', 'Changelog', 'Diese Seite: alle Änderungen an der Webseite, die neuesten zuerst.',
                'Changelog', 'This page: every change to the website, newest first.'],
            ['new', '/rankings#growth', 'Aufstellung auf einen Blick', 'R4 und R5 sehen unter jedem Namen in den Listen Kampfkraft-Wachstum und T1–T4, welche Teams aufgestellt sind, und kommen mit einem Klick zur Aufstellung des Mitglieds.',
                'Lineups at a glance', 'In the power growth and T1–T4 lists, R4 and R5 see under each name which teams have a lineup, and open the member\'s lineup with one click.'],
            ['better', '/rankings#growth', 'Verlauf per Klick auf den Namen', 'Auch in der Rangliste Kampfkraft-Wachstum öffnet ein Klick auf den Namen den Verlauf des Mitglieds. Werte von 0 bleiben im Verlauf weg.',
                'History from the name', 'In the power growth list, too, a click on a name opens the member\'s history. Readings of 0 are left out.'],
            ['new', '/profile', 'Aufstellung je Team', 'Für T1 bis T4 lassen sich je fünf Helden auf ihre Plätze ziehen oder antippen, zwei vorn und drei hinten. Zu finden im eigenen Profil und bei „Mitglied bearbeiten“.',
                'Lineup per team', 'Place five heroes for each of T1 to T4 by dragging or tapping, two in front and three behind. In your own profile and under “Edit member”.'],
            ['better', '/rankings#growth', 'Gesamtkampfkraft mit Prozent', 'Die Gesamtkampfkraft steht jetzt ganz hinten, ihr Wachstum in Prozent.',
                'Total power in percent', 'Total power is now the last column, with its growth in percent.'],
            ['new', '/wiki', 'Season 5 im Wiki', 'Eine Übersicht zur Season 5 auf Deutsch, Englisch und Französisch.',
                'Season 5 in the wiki', 'An overview of Season 5 in German, English and French.'],
        ]],
        ['2026-12-29', [
            ['new', '/', 'Saison-Karte auf der Übersicht', 'Zeigt die Saison-Gruppe unseres Servers und den nächsten Tag mit vielen Stern-Geheimaufträgen.',
                'Season card on the dashboard', 'Shows our server\'s season group and the next day with many starred secret tasks.'],
            ['new', '', 'Suche auf jeder Seite', 'Das Suchfeld oben findet Mitglieder, Bereiche und Wiki-Seiten.',
                'Search on every page', 'The search box at the top finds members, areas and wiki pages.'],
            ['better', '/rankings', 'Tabellen sortieren', 'In der Auswertung sortiert ein Klick auf die Spaltenüberschrift jede Tabelle.',
                'Sortable tables', 'Under Tracking, a click on a column heading sorts any table.'],
            ['new', '/external-alliances', 'Andere Allianzen über lastintel', 'Suche, Werte und Spähbericht kommen jetzt von lastintel.io statt von LastRank.',
                'Other alliances from lastintel', 'Search, figures and the Scout Report now come from lastintel.io instead of LastRank.'],
            ['new', '', 'Werte der Mitglieder von lastintel', 'Gesamtkampfkraft, Kills und HQ unserer Mitglieder werden täglich abgerufen, der Verlauf reicht 30 Tage zurück. Quelle und Abrufzeit stehen auf den Seiten.',
                'Member figures from lastintel', 'Our members\' total power, kills and HQ level are fetched daily, with 30 days of history. Source and fetch time are shown on the pages.'],
            ['new', '/wiki', 'Wiki', 'Anleitungen, Regeln und Wissen der Allianz mit Kategorien, Bildern und Suche. Lesen ab R2, schreiben R4 und R5.',
                'Wiki', 'The alliance\'s guides, rules and knowledge, with categories, pictures and search. R2 and up can read, R4 and R5 can write.'],
        ]],
        ['2026-12-28', [
            ['new', '/desert-storm', 'Wüstensturm und Schluchtsturm', 'Wochenplanung mit Team A und B, Ergebnissen, Abwesenheiten, Zuverlässigkeit und Sperren.',
                'Desert Storm and Canyon Storm', 'Weekly planning with teams A and B, results, absences, reliability and bans.'],
            ['new', '/rankings#top20', 'Top 20 über vier Wochen', 'VS-Punkte und Spenden der letzten vier abgeschlossenen Wochen, im Mittelwert.',
                'Top 20 over four weeks', 'VS points and donations of the last four completed weeks, on average.'],
            ['new', '/power-table', 'Kampfkraft-Übersicht', 'T1 bis T3 aller Mitglieder mit Piktogrammen für die Waffengattung, sortierbar. Ab R3.',
                'Combat Power Table', 'T1 to T3 of every member with weapon type icons, sortable. R3 and up.'],
            ['new', '/rankings#teams', 'Teams T1 bis T4', 'Stärke und Waffengattung je Team mit Verlauf, die Steigerung in Prozent.',
                'Teams T1 to T4', 'Power and weapon type per team with history, growth in percent.'],
            ['new', '/member-map', 'Mitgliederkarte', 'Eine Karte mit den Wohnorten der Mitglieder, die ihn angegeben haben. Ab R3.',
                'Member Map', 'A map of where members live, for those who shared it. R3 and up.'],
            ['new', '', 'Profilbilder', 'Mitglieder haben Profilbilder, auch auf der Karte.',
                'Profile pictures', 'Members have profile pictures, on the map as well.'],
            ['new', '/hive', 'Hive-Planer', 'Basen per Ziehen anordnen und den Plan als Bild speichern.',
                'Hive Planner', 'Arrange bases by dragging and save the plan as a picture.'],
            ['better', '', 'Rechte je Rang', 'Nach der Anmeldung öffnet sich das eigene Profil. Jeder sieht nur die Menüpunkte, die für seinen Rang freigegeben sind.',
                'Access by rank', 'Signing in opens your own profile. Everyone sees only the menu items open to their rank.'],
            ['new', '', 'Deutsche Oberfläche', 'Die Webseite ist auf Deutsch, die Sprache lässt sich im Benutzermenü umstellen.',
                'German interface', 'The website is in German; the language can be switched in the user menu.'],
            ['new', '', 'Start der Webseite', 'Der Alliance Manager der German Allstarz ist online.',
                'Website launched', 'The German Allstarz Alliance Manager is online.'],
        ]],
    ];
    const KINDS = {
        new: ['Neu', 'New'],
        better: ['Verbessert', 'Improved'],
        fixed: ['Behoben', 'Fixed'],
    };

    const de = I18n.lang === 'de';
    const make = (tag, text, className) => {
        const node = document.createElement(tag);
        if (text) node.textContent = text;
        if (className) node.className = className;
        return node;
    };
    // A link only where this reader's own menu has the page.
    const open = new Set([...document.querySelectorAll('.sidebar .sidebar-nav a')].map(a => a.getAttribute('href')));

    document.getElementById('changelog').replaceChildren(...DAYS.map(([day, entries]) => {
        const card = make('section', '', 'card');
        const list = make('ul', '', 'changelog-list');
        list.append(...entries.map(([kind, page, titleDe, textDe, titleEn, textEn]) => {
            const li = make('li');
            const body = make('div');
            body.append(make('strong', de ? titleDe : titleEn), make('p', de ? textDe : textEn));
            if (page && open.has(page.split('#')[0])) {
                const link = make('a', de ? 'Ansehen' : 'Open');
                link.href = page;
                link.setAttribute('aria-label', `${link.textContent}: ${de ? titleDe : titleEn}`);
                body.append(link);
            }
            li.append(make('span', KINDS[kind][de ? 0 : 1], 'changelog-kind ' + kind), body);
            return li;
        }));
        const date = new Date(day + 'T12:00:00').toLocaleDateString(de ? 'de-DE' : 'en-GB', { day: 'numeric', month: 'long', year: 'numeric' });
        const head = make('div', '', 'card-header');
        head.append(make('h2', date));
        card.append(head, list);
        return card;
    }));
})();
