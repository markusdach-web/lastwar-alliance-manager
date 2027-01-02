// The changelog page. Newest first; add an entry here with every change members can see.
// Each entry: [kind, page it is on (or ''), then title and text in German, English, French, Italian].
// This file is public: no member names, figures or anything else about the alliance.
(() => {
    const DAYS = [
        ['2027-01-02', [
            ['new', '', 'Angemeldet bleiben', 'Setz beim Anmelden das Häkchen „30 Tage angemeldet bleiben“, dann musst du dich auf deinem eigenen Gerät nicht jeden Tag neu anmelden. Änderst du dein Passwort, werden andere Geräte mit diesem Häkchen abgemeldet.',
                'Stay signed in', 'Tick "Stay signed in for 30 days" when you log in and you won\'t have to log in every day on your own device. Changing your password signs out your other devices that use it.',
                'Rester connecté', 'Coche « Rester connecté pendant 30 jours » à la connexion et tu n\'auras plus à te connecter chaque jour sur ton propre appareil. Changer ton mot de passe déconnecte tes autres appareils qui l\'utilisent.',
                'Resta connesso', 'Spunta "Resta connesso per 30 giorni" quando accedi e non dovrai accedere ogni giorno sul tuo dispositivo. Se cambi la password, gli altri dispositivi con questa opzione vengono disconnessi.'],
        ]],
        ['2027-01-01', [
            ['better', '/profile', 'Fähigkeitschips wie im Spiel', 'Die Fähigkeitschips der Drohne sind jetzt angeordnet wie im Spiel: Set 1 bis 4 auswählen und an den vier Plätzen die Sterne eintragen, jetzt bis 10.',
                'Skill chips as in the game', 'The drone\'s skill chips are now laid out as in the game: choose set 1 to 4 and enter the stars at the four places, now up to 10.',
                'Puces de compétence comme dans le jeu', 'Les puces de compétence du drone sont maintenant disposées comme dans le jeu : choisis le set 1 à 4 et saisis les étoiles aux quatre emplacements, maintenant jusqu\'à 10.',
                'Chip abilità come nel gioco', 'I chip abilità del drone sono ora disposti come nel gioco: scegli il set da 1 a 4 e inserisci le stelle nei quattro posti, ora fino a 10.'],
        ]],
        ['2026-12-31', [
            ['new', '/profile', 'Gorilla und Drohne im Profil', 'Unter der Aufstellung kannst du jetzt auch Gorilla und Drohne eintragen: Level, Fähigkeiten und Training des Gorillas, dazu Komponenten und Fähigkeitschips der Drohne.',
                'Gorilla and drone in the profile', 'Below the lineup you can now enter your gorilla and drone too: the gorilla\'s level, skills and training, and the drone\'s level, components and skill chips.',
                'Gorille et drone dans le profil', 'Sous la composition, tu peux maintenant saisir aussi ton gorille et ton drone : niveau, compétences et entraînement du gorille, niveau, composants et puces de compétence du drone.',
                'Gorilla e drone nel profilo', 'Sotto la formazione ora puoi inserire anche gorilla e drone: livello, abilità e addestramento del gorilla, livello, componenti e chip abilità del drone.'],
            ['new', '/desert-storm', 'Ersatzspieler auf den Sturmkarten', 'Unter der Karte für Wüsten- und Schluchtsturm steht jetzt eine Leiste mit bis zu zehn Ersatzspielern, auch auf dem Bild für den Chat. Sie füllt sich aus der Aufstellung; R4 und R5 können Namen hinein- und herausziehen.',
                'Substitutes on the storm maps', 'Below the Desert Storm and Canyon Storm maps there is now a bar with up to ten substitutes, on the picture for the chat too. It fills itself from the lineup; R4 and R5 can drag names in and out.',
                'Remplaçants sur les cartes de tempête', 'Sous les cartes des Tempêtes du Désert et du Canyon, une barre affiche maintenant jusqu\'à dix remplaçants, aussi sur l\'image pour le chat. Elle se remplit depuis la composition ; les R4 et R5 peuvent y faire glisser des noms ou les en sortir.',
                'Riserve sulle mappe delle tempeste', 'Sotto le mappe delle Tempeste del Deserto e del Canyon ora c\'è una barra con fino a dieci riserve, anche nell\'immagine per la chat. Si riempie dalla formazione; R4 e R5 possono trascinare i nomi dentro e fuori.'],
            ['new', '/profile', 'Vorschläge für deine Aufstellung', 'R4 und R5 können dir eine andere Aufstellung vorschlagen, mit Notiz. Du siehst sie über deiner eigenen und entscheidest, ob du sie übernimmst.',
                'Suggestions for your lineup', 'R4 and R5 can suggest another lineup to you, with a note. You see it above your own and decide whether to use it.',
                'Propositions pour ta composition', 'Les R4 et R5 peuvent te proposer une autre composition, avec une note. Tu la vois au-dessus de la tienne et tu décides de l\'utiliser ou non.',
                'Proposte per la tua formazione', 'R4 e R5 possono proporti un\'altra formazione, con una nota. La vedi sopra la tua e decidi se usarla.'],
            ['new', '/profile', 'Neues Heldenbild ab Waffe Level 30', 'Hat ein Held bei dir die Exklusivwaffe auf Level 30, zeigt deine Aufstellung ihn im neuen Aussehen, sobald das Bild dafür hinterlegt ist.',
                'New hero picture from weapon level 30', 'Once a hero\'s exclusive weapon is level 30 in your profile, your lineup shows the hero in the new look, as soon as its picture is there.',
                'Nouvelle image du héros dès l\'arme niveau 30', 'Quand l\'arme exclusive d\'un héros est au niveau 30 dans ton profil, ta composition le montre avec sa nouvelle apparence, dès que l\'image est disponible.',
                'Nuova immagine dell\'eroe dall\'arma livello 30', 'Quando l\'arma esclusiva di un eroe è al livello 30 nel tuo profilo, la formazione lo mostra con il nuovo aspetto, appena l\'immagine è disponibile.'],
            ['new', '/profile', 'Fähigkeiten, Ausrüstung und Waffen im Profil', 'Unter der Aufstellung gibt es ein neues Häkchen: Setz es, tippe einen Helden an und trage seine vier Fähigkeiten, seine Ausrüstung mit Sternen und seine Exklusivwaffe ein, angeordnet wie im Spiel.',
                'Skills, equipment and weapons in the profile', 'There is a new checkbox below the lineup: tick it, tap a hero and enter its four skills, its equipment with stars and its exclusive weapon, placed as in the game.',
                'Compétences, équipement et armes dans le profil', 'Une nouvelle case se trouve sous la composition : coche-la, touche un héros et saisis ses quatre compétences, son équipement avec les étoiles et son arme exclusive, disposés comme dans le jeu.',
                'Abilità, equipaggiamento e armi nel profilo', 'Sotto la formazione c\'è una nuova casella: spuntala, tocca un eroe e inserisci le quattro abilità, l\'equipaggiamento con le stelle e l\'arma esclusiva, disposti come nel gioco.'],
            ['better', '/profile', 'Aufstellung ohne versehentliches Tauschen', 'Ein Klick auf einen aufgestellten Helden zeigt nur noch seine Karte. Zum Verschieben hältst und ziehst du ihn, auch am Handy; ein Doppelklick nimmt ihn heraus.',
                'Lineup without accidental swaps', 'A tap on a placed hero now only shows its card. To move it, hold and drag it, on a phone too; a double tap takes it out.',
                'Composition sans échange involontaire', 'Toucher un héros placé affiche seulement sa fiche. Pour le déplacer, maintiens-le et fais-le glisser, aussi sur téléphone ; un double-clic le retire.',
                'Formazione senza scambi involontari', 'Toccare un eroe schierato mostra solo la sua scheda. Per spostarlo, tienilo premuto e trascinalo, anche sul telefono; un doppio clic lo toglie.'],
        ]],
        ['2026-12-30', [
            ['better', '/profile', 'Mein Profil neu geordnet', 'Deine Werte im Spiel stehen jetzt zuerst und nutzen die ganze Breite. Passwort und Kontodaten sind ganz nach unten gerückt.',
                'My Profile rearranged', 'Your in-game stats now come first and use the full width. Password and account information have moved to the bottom.',
                'Mon profil réorganisé', 'Tes valeurs en jeu viennent maintenant en premier et occupent toute la largeur. Le mot de passe et les informations du compte sont tout en bas.',
                'Il mio profilo riordinato', 'I tuoi valori di gioco ora vengono per primi e usano tutta la larghezza. Password e informazioni sull\'account sono in fondo.'],
            ['new', '/canyon-storm', 'Karte für den Schluchtsturm', 'Auch im Schluchtsturm lassen sich die Starter jetzt auf einer Karte verteilen: zwölf Gebäude, dazu links und rechts je drei Springer. Zu jedem Namen steht die Kampfkraft von T1, T2 und T3.',
                'Map for Canyon Storm', 'Starters can now be placed on a map in Canyon Storm too: twelve buildings, plus three floaters each on the left and right. Every name shows the power of T1, T2 and T3.',
                'Carte pour la Tempête du Canyon', 'Les titulaires peuvent maintenant être répartis sur une carte aussi pour la Tempête du Canyon : douze bâtiments, plus trois volants à gauche et à droite. Chaque nom affiche la puissance de T1, T2 et T3.',
                'Mappa per la Tempesta del Canyon', 'Ora i titolari si possono distribuire su una mappa anche nella Tempesta del Canyon: dodici edifici, più tre jolly a sinistra e a destra. Ogni nome mostra la potenza di T1, T2 e T3.'],
            ['better', '/allies#nap', 'NAP-Liste wieder da', 'Der NAP-Tab zeigt wieder die stärksten Allianzen unseres Servers mit Kampfkraft, Kills und Mitgliederzahl. Die Rangliste kommt jetzt von lastintel.io und erneuert sich von selbst.',
                'NAP list is back', 'The NAP tab shows the strongest alliances on our server again, with power, kills and member count. The ranking now comes from lastintel.io and renews itself.',
                'La liste NAP est de retour', 'L\'onglet NAP affiche de nouveau les alliances les plus fortes de notre serveur, avec puissance, éliminations et nombre de membres. Le classement vient maintenant de lastintel.io et se met à jour tout seul.',
                'La lista NAP è tornata', 'La scheda NAP mostra di nuovo le alleanze più forti del nostro server, con potenza, uccisioni e numero di membri. La classifica ora arriva da lastintel.io e si aggiorna da sola.'],
            ['new', '/desert-storm', 'Karte für den Wüstensturm', 'Jeder Starter lässt sich auf einer eigenen Karte einem Gebäude zuweisen, je Team. Die fertige Karte gibt es auch als Bild für den Chat.',
                'Desert Storm map', 'Every starter can be given a building on a map of our own, for each team. The finished map can be saved as a picture for the chat.',
                'Carte de la Tempête du Désert', 'Chaque titulaire peut recevoir un bâtiment sur notre propre carte, par équipe. La carte terminée s\'enregistre aussi en image pour le chat.',
                'Mappa della Tempesta del Deserto', 'Ogni titolare può ricevere un edificio su una mappa tutta nostra, per squadra. La mappa finita si può salvare come immagine per la chat.'],
            ['better', '', 'Quellenhinweis nur, wo er hingehört', 'Der Hinweis auf lastintel.io steht jetzt nur noch auf Seiten, die Zahlen von dort zeigen.',
                'Source note only where it belongs', 'The note naming lastintel.io now appears only on pages that show its figures.',
                'Mention de la source au bon endroit', 'La mention de lastintel.io n\'apparaît plus que sur les pages qui affichent ses chiffres.',
                'Nota sulla fonte solo dove serve', 'La nota su lastintel.io compare ora solo nelle pagine che mostrano i suoi dati.'],
            ['new', '/tip-jar', 'Kaffeekasse', 'Wer mag, kann etwas zu den Kosten der Webseite beitragen. Das ist freiwillig und schaltet nichts frei.',
                'Tip jar', 'If you like, you can put something towards the cost of the website. It is voluntary and unlocks nothing.',
                'Cagnotte café', 'Si tu veux, tu peux participer aux frais du site. C\'est facultatif et ne débloque rien.',
                'Cassa caffè', 'Se vuoi, puoi contribuire ai costi del sito. È facoltativo e non sblocca nulla.'],
            ['new', '', 'Unser Logo', 'Oben links steht jetzt das Banner unserer Allianz.',
                'Our logo', 'Our alliance\'s banner is now at the top left.',
                'Notre logo', 'La bannière de notre alliance figure maintenant en haut à gauche.',
                'Il nostro logo', 'In alto a sinistra ora c\'è lo stendardo della nostra alleanza.'],
            ['new', '', 'Französisch und Italienisch', 'Die Webseite gibt es jetzt in vier Sprachen: Deutsch, Englisch, Französisch und Italienisch. Umstellen im Benutzermenü unter „Sprache“.',
                'French and Italian', 'The website now comes in four languages: German, English, French and Italian. Switch in the user menu under “Language”.',
                'Français et italien', 'Le site existe maintenant en quatre langues : allemand, anglais, français et italien. À changer dans le menu utilisateur, sous « Langue ».',
                'Francese e italiano', 'Il sito è ora disponibile in quattro lingue: tedesco, inglese, francese e italiano. Si cambia nel menu utente, sotto "Lingua".'],
            ['new', '', 'Changelog', 'Diese Seite: alle Änderungen an der Webseite, die neuesten zuerst.',
                'Changelog', 'This page: every change to the website, newest first.',
                'Nouveautés', 'Cette page : toutes les modifications du site, les plus récentes d\'abord.',
                'Novità', 'Questa pagina: tutte le modifiche al sito, le più recenti per prime.'],
            ['new', '/rankings#growth', 'Aufstellung auf einen Blick', 'R4 und R5 sehen unter jedem Namen in den Listen Kampfkraft-Wachstum und T1–T4, welche Teams aufgestellt sind, und kommen mit einem Klick zur Aufstellung des Mitglieds.',
                'Lineups at a glance', 'In the power growth and T1–T4 lists, R4 and R5 see under each name which teams have a lineup, and open the member\'s lineup with one click.',
                'Les compositions en un coup d\'œil', 'Dans les listes de croissance de puissance et T1–T4, les R4 et R5 voient sous chaque nom quelles équipes sont composées, et ouvrent la composition du membre en un clic.',
                'Le formazioni a colpo d\'occhio', 'Negli elenchi di crescita della potenza e T1–T4, R4 e R5 vedono sotto ogni nome quali squadre hanno una formazione e aprono quella del membro con un clic.'],
            ['better', '/rankings#growth', 'Verlauf per Klick auf den Namen', 'Auch in der Rangliste Kampfkraft-Wachstum öffnet ein Klick auf den Namen den Verlauf des Mitglieds. Werte von 0 bleiben im Verlauf weg.',
                'History from the name', 'In the power growth list, too, a click on a name opens the member\'s history. Readings of 0 are left out.',
                'L\'historique depuis le nom', 'Dans la liste de croissance de puissance aussi, un clic sur le nom ouvre l\'historique du membre. Les valeurs 0 n\'y figurent pas.',
                'Lo storico dal nome', 'Anche nell\'elenco di crescita della potenza un clic sul nome apre lo storico del membro. I valori 0 sono esclusi.'],
            ['new', '/profile', 'Aufstellung je Team', 'Für T1 bis T4 lassen sich je fünf Helden auf ihre Plätze ziehen oder antippen, zwei vorn und drei hinten. Zu finden im eigenen Profil und bei „Mitglied bearbeiten“.',
                'Lineup per team', 'Place five heroes for each of T1 to T4 by dragging or tapping, two in front and three behind. In your own profile and under “Edit member”.',
                'Composition par équipe', 'Pour T1 à T4, glisse ou touche cinq héros pour les placer, deux devant et trois derrière. Dans ton profil et sous « Modifier le membre ».',
                'Formazione per squadra', 'Per T1–T4 trascina o tocca cinque eroi per schierarli, due davanti e tre dietro. Nel tuo profilo e in "Modifica membro".'],
            ['better', '/rankings#growth', 'Gesamtkampfkraft mit Prozent', 'Die Gesamtkampfkraft steht jetzt ganz hinten, ihr Wachstum in Prozent.',
                'Total power in percent', 'Total power is now the last column, with its growth in percent.',
                'Puissance totale en pourcentage', 'La puissance totale est maintenant la dernière colonne, avec sa croissance en pourcentage.',
                'Potenza totale in percentuale', 'La potenza totale è ora l\'ultima colonna, con la crescita in percentuale.'],
            ['new', '/wiki', 'Season 5 im Wiki', 'Eine Übersicht zur Season 5 auf Deutsch, Englisch und Französisch.',
                'Season 5 in the wiki', 'An overview of Season 5 in German, English and French.',
                'La Saison 5 dans le wiki', 'Un aperçu de la Saison 5 en allemand, anglais et français.',
                'La Stagione 5 nel wiki', 'Una panoramica della Stagione 5 in tedesco, inglese e francese.'],
        ]],
        ['2026-12-29', [
            ['new', '/', 'Saison-Karte auf der Übersicht', 'Zeigt die Saison-Gruppe unseres Servers und den nächsten Tag mit vielen Stern-Geheimaufträgen.',
                'Season card on the dashboard', 'Shows our server\'s season group and the next day with many starred secret tasks.',
                'Carte de saison sur le tableau de bord', 'Affiche le groupe de saison de notre serveur et le prochain jour avec beaucoup de tâches secrètes étoilées.',
                'Riquadro stagione nella panoramica', 'Mostra il gruppo di stagione del nostro server e il prossimo giorno con molti compiti segreti stellati.'],
            ['new', '', 'Suche auf jeder Seite', 'Das Suchfeld oben findet Mitglieder, Bereiche und Wiki-Seiten.',
                'Search on every page', 'The search box at the top finds members, areas and wiki pages.',
                'Recherche sur chaque page', 'Le champ de recherche en haut trouve membres, rubriques et pages du wiki.',
                'Ricerca in ogni pagina', 'Il campo di ricerca in alto trova membri, aree e pagine del wiki.'],
            ['better', '/rankings', 'Tabellen sortieren', 'In der Auswertung sortiert ein Klick auf die Spaltenüberschrift jede Tabelle.',
                'Sortable tables', 'Under Tracking, a click on a column heading sorts any table.',
                'Tableaux triables', 'Dans le suivi, un clic sur un en-tête de colonne trie n\'importe quel tableau.',
                'Tabelle ordinabili', 'Nel monitoraggio un clic sull\'intestazione di una colonna ordina qualsiasi tabella.'],
            ['new', '/external-alliances', 'Andere Allianzen über lastintel', 'Suche, Werte und Spähbericht kommen jetzt von lastintel.io statt von LastRank.',
                'Other alliances from lastintel', 'Search, figures and the Scout Report now come from lastintel.io instead of LastRank.',
                'Autres alliances via lastintel', 'La recherche, les valeurs et le rapport d\'espionnage viennent maintenant de lastintel.io au lieu de LastRank.',
                'Altre alleanze da lastintel', 'Ricerca, valori e rapporto di esplorazione arrivano ora da lastintel.io invece che da LastRank.'],
            ['new', '', 'Werte der Mitglieder von lastintel', 'Gesamtkampfkraft, Kills und HQ unserer Mitglieder werden täglich abgerufen, der Verlauf reicht 30 Tage zurück. Quelle und Abrufzeit stehen auf den Seiten.',
                'Member figures from lastintel', 'Our members\' total power, kills and HQ level are fetched daily, with 30 days of history. Source and fetch time are shown on the pages.',
                'Valeurs des membres via lastintel', 'La puissance totale, les éliminations et le QG de nos membres sont récupérés chaque jour, avec 30 jours d\'historique. La source et l\'heure figurent sur les pages.',
                'Valori dei membri da lastintel', 'Potenza totale, uccisioni e QG dei nostri membri vengono recuperati ogni giorno, con 30 giorni di storico. Fonte e orario sono indicati nelle pagine.'],
            ['new', '/wiki', 'Wiki', 'Anleitungen, Regeln und Wissen der Allianz mit Kategorien, Bildern und Suche. Lesen ab R2, schreiben R4 und R5.',
                'Wiki', 'The alliance\'s guides, rules and knowledge, with categories, pictures and search. R2 and up can read, R4 and R5 can write.',
                'Wiki', 'Guides, règles et savoir de l\'alliance, avec catégories, images et recherche. Lecture dès R2, écriture pour R4 et R5.',
                'Wiki', 'Guide, regole e conoscenze dell\'alleanza, con categorie, immagini e ricerca. Lettura da R2, scrittura per R4 e R5.'],
        ]],
        ['2026-12-28', [
            ['new', '/desert-storm', 'Wüstensturm und Schluchtsturm', 'Wochenplanung mit Team A und B, Ergebnissen, Abwesenheiten, Zuverlässigkeit und Sperren.',
                'Desert Storm and Canyon Storm', 'Weekly planning with teams A and B, results, absences, reliability and bans.',
                'Tempête du Désert et Tempête du Canyon', 'Planification hebdomadaire avec les équipes A et B, résultats, absences, fiabilité et exclusions.',
                'Tempesta del Deserto e Tempesta del Canyon', 'Pianificazione settimanale con le squadre A e B, risultati, assenze, affidabilità ed esclusioni.'],
            ['new', '/rankings#top20', 'Top 20 über vier Wochen', 'VS-Punkte und Spenden der letzten vier abgeschlossenen Wochen, im Mittelwert.',
                'Top 20 over four weeks', 'VS points and donations of the last four completed weeks, on average.',
                'Top 20 sur quatre semaines', 'Points VS et dons des quatre dernières semaines terminées, en moyenne.',
                'Top 20 su quattro settimane', 'Punti VS e donazioni delle ultime quattro settimane concluse, in media.'],
            ['new', '/power-table', 'Kampfkraft-Übersicht', 'T1 bis T3 aller Mitglieder mit Piktogrammen für die Waffengattung, sortierbar. Ab R3.',
                'Combat Power Table', 'T1 to T3 of every member with weapon type icons, sortable. R3 and up.',
                'Tableau de puissance de combat', 'T1 à T3 de tous les membres avec des icônes pour le type d\'arme, triable. Dès R3.',
                'Tabella potenza di combattimento', 'T1–T3 di tutti i membri con icone per il tipo di arma, ordinabile. Da R3.'],
            ['new', '/rankings#teams', 'Teams T1 bis T4', 'Stärke und Waffengattung je Team mit Verlauf, die Steigerung in Prozent.',
                'Teams T1 to T4', 'Power and weapon type per team with history, growth in percent.',
                'Équipes T1 à T4', 'Puissance et type d\'arme par équipe avec historique, croissance en pourcentage.',
                'Squadre T1–T4', 'Potenza e tipo di arma per squadra con storico, crescita in percentuale.'],
            ['new', '/member-map', 'Mitgliederkarte', 'Eine Karte mit den Wohnorten der Mitglieder, die ihn angegeben haben. Ab R3.',
                'Member Map', 'A map of where members live, for those who shared it. R3 and up.',
                'Carte des membres', 'Une carte des lieux où habitent les membres qui l\'ont indiqué. Dès R3.',
                'Mappa dei membri', 'Una mappa di dove vivono i membri che lo hanno indicato. Da R3.'],
            ['new', '', 'Profilbilder', 'Mitglieder haben Profilbilder, auch auf der Karte.',
                'Profile pictures', 'Members have profile pictures, on the map as well.',
                'Photos de profil', 'Les membres ont des photos de profil, aussi sur la carte.',
                'Foto del profilo', 'I membri hanno foto del profilo, anche sulla mappa.'],
            ['new', '/hive', 'Hive-Planer', 'Basen per Ziehen anordnen und den Plan als Bild speichern.',
                'Hive Planner', 'Arrange bases by dragging and save the plan as a picture.',
                'Planificateur de ruche', 'Dispose les bases en les glissant et enregistre le plan comme image.',
                'Pianificatore alveare', 'Disponi le basi trascinandole e salva il piano come immagine.'],
            ['better', '', 'Rechte je Rang', 'Nach der Anmeldung öffnet sich das eigene Profil. Jeder sieht nur die Menüpunkte, die für seinen Rang freigegeben sind.',
                'Access by rank', 'Signing in opens your own profile. Everyone sees only the menu items open to their rank.',
                'Droits par rang', 'La connexion ouvre ton propre profil. Chacun ne voit que les menus ouverts à son rang.',
                'Permessi per rango', 'L\'accesso apre il tuo profilo. Ognuno vede solo le voci di menu aperte al suo rango.'],
            ['new', '', 'Deutsche Oberfläche', 'Die Webseite ist auf Deutsch, die Sprache lässt sich im Benutzermenü umstellen.',
                'German interface', 'The website is in German; the language can be switched in the user menu.',
                'Interface en allemand', 'Le site est en allemand ; la langue se change dans le menu utilisateur.',
                'Interfaccia in tedesco', 'Il sito è in tedesco; la lingua si cambia nel menu utente.'],
            ['new', '', 'Start der Webseite', 'Der Alliance Manager der German Allstarz ist online.',
                'Website launched', 'The German Allstarz Alliance Manager is online.',
                'Lancement du site', 'L\'Alliance Manager des German Allstarz est en ligne.',
                'Lancio del sito', 'L\'Alliance Manager dei German Allstarz è online.'],
        ]],
    ];
    const KINDS = {
        new: ['Neu', 'New', 'Nouveau', 'Nuovo'],
        better: ['Verbessert', 'Improved', 'Amélioré', 'Migliorato'],
        fixed: ['Behoben', 'Fixed', 'Corrigé', 'Corretto'],
    };

    const at = Math.max(0, ['de', 'en', 'fr', 'it'].indexOf(I18n.lang));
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
        list.append(...entries.map(([kind, page, ...texts]) => {
            const [title, text] = texts.slice(at * 2, at * 2 + 2);
            const li = make('li');
            const body = make('div');
            body.append(make('strong', title), make('p', text));
            if (page && open.has(page.split('#')[0])) {
                const link = make('a', ['Ansehen', 'Open', 'Voir', 'Apri'][at]);
                link.href = page;
                link.setAttribute('aria-label', `${link.textContent}: ${title}`);
                body.append(link);
            }
            li.append(make('span', KINDS[kind][at], 'changelog-kind ' + kind), body);
            return li;
        }));
        const date = new Date(day + 'T12:00:00').toLocaleDateString(I18n.locale || 'en-GB', { day: 'numeric', month: 'long', year: 'numeric' });
        const head = make('div', '', 'card-header');
        head.append(make('h2', date));
        card.append(head, list);
        return card;
    }));
})();
