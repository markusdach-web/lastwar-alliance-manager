// The interface in German, French and Italian.
//
// Pages are written in English. For a reader of another language (i18n-lang.js picks it) this
// module replaces the app's own texts as they reach the page: it looks each text node and each
// placeholder / title / aria-label up in that language's dictionary (i18n-de.js, i18n-fr.js,
// i18n-it.js), before the browser paints. Page code keeps building English and needs no
// changes. A text the dictionary lacks stays English.
//
// Loaded in <head>, before anything else that draws. What it never touches: form values,
// member-written prose under .tl-text, an element that itself carries translate="no", and
// (inside a translate="no" container such as a data table) anything but whole known texts.
(function () {
    'use strict';

    // How each language writes a date. `own` recognises one the browser already formatted.
    const DATES = {
        de: {
            locale: 'de-DE', dot: '.', comma: ',',
            days: { Sun: 'So', Mon: 'Mo', Tue: 'Di', Wed: 'Mi', Thu: 'Do', Fri: 'Fr', Sat: 'Sa' },
            months: { Jan: 'Jan.', Feb: 'Feb.', Mar: 'März', Apr: 'Apr.', May: 'Mai', Jun: 'Juni',
                Jul: 'Juli', Aug: 'Aug.', Sep: 'Sept.', Oct: 'Okt.', Nov: 'Nov.', Dec: 'Dez.' },
            own: /^(?:[A-Za-z]+[.,]{1,2} )?\d{1,2}\. [A-Za-zä]+\.?(?: \d{4})?$/,
        },
        fr: {
            locale: 'fr-FR', dot: '', comma: '',
            days: { Sun: 'dim.', Mon: 'lun.', Tue: 'mar.', Wed: 'mer.', Thu: 'jeu.', Fri: 'ven.', Sat: 'sam.' },
            months: { Jan: 'janv.', Feb: 'févr.', Mar: 'mars', Apr: 'avr.', May: 'mai', Jun: 'juin',
                Jul: 'juil.', Aug: 'août', Sep: 'sept.', Oct: 'oct.', Nov: 'nov.', Dec: 'déc.' },
            own: /^(?:[a-z]{3,8}\.? )?\d{1,2}(?:er)? [a-zéû]+\.?(?: \d{4})?$/,
        },
        it: {
            locale: 'it-IT', dot: '', comma: '',
            days: { Sun: 'dom', Mon: 'lun', Tue: 'mar', Wed: 'mer', Thu: 'gio', Fri: 'ven', Sat: 'sab' },
            months: { Jan: 'gen', Feb: 'feb', Mar: 'mar', Apr: 'apr', May: 'mag', Jun: 'giu',
                Jul: 'lug', Aug: 'ago', Sep: 'set', Oct: 'ott', Nov: 'nov', Dec: 'dic' },
            own: /^(?:[a-zì]{3,9} )?\d{1,2} [a-z]+(?: \d{4})?$/,
        },
    };
    const lang = window.I18N_LANG || 'en';
    const texts = window.I18N_TEXTS;
    const L = DATES[lang];

    const originals = new WeakMap();  // text node → { src, out }
    const attrOriginals = new WeakMap();

    // The text as the page wrote it, whatever is on screen: exports and stored column keys use it.
    function source(el) {
        let s = '';
        const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
        for (let n = walker.nextNode(); n; n = walker.nextNode()) {
            const o = originals.get(n);
            s += o && o.out === n.nodeValue ? o.src : n.nodeValue;
        }
        return s;
    }

    window.I18n = { lang, locale: L && L.locale, t: s => s, source };
    if (!L || !texts) return;
    document.documentElement.lang = lang;

    // Dates the page formats in "the browser's language" follow the app's language instead.
    ['toLocaleDateString', 'toLocaleTimeString', 'toLocaleString'].forEach(fn => {
        const native = Date.prototype[fn];
        Date.prototype[fn] = function (locales, opts) { return native.call(this, locales || L.locale, opts); };
    });

    // ---- Lookup ----

    const exact = new Map();
    const patterns = [];
    const HOLE = /\{\d+\}/g;
    Object.keys(texts).forEach(k => {
        const own = texts[k];
        exact.set(k, own);
        if (!/\{\d+\}/.test(k)) return;
        const parts = k.split(HOLE);
        const letters = parts.join('').replace(/[^A-Za-z]/g, '').length;
        patterns.push({
            letters,
            literal: parts.reduce((a, b) => (b.length > a.length ? b : a), ''),
            holes: k.match(HOLE).map(h => h.slice(1, -1)),
            re: new RegExp('^' + parts.map(p => p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('(.{0,120}?)') + '$'),
            own,
        });
    });
    patterns.sort((a, b) => b.letters - a.letters);   // the most specific wording wins

    const DAYS = L.days, MONTHS = L.months;
    const M = '(' + Object.keys(MONTHS).join('|') + ')';
    const DATE = new RegExp('^(?:(' + Object.keys(DAYS).join('|') + '),? )?' + M + ' (\\d{1,2})(?:, (\\d{4}))?$');
    const DATE_RANGE = new RegExp('^' + M + ' (\\d{1,2})[–-](?:' + M + ' )?(\\d{1,2})(?:, (\\d{4}))?$');

    const WHEN = new RegExp('^(Today|Tomorrow|' + Object.keys(DAYS).join('|') + ')(?: ' + M + ' (\\d{1,2}))? (\\d{2}:\\d{2})$');

    function date(s) {
        let m = WHEN.exec(s);
        if (m) return (DAYS[m[1]] || exact.get(m[1])) + (m[2] ? ' ' + m[3] + L.dot + ' ' + MONTHS[m[2]] : '') + ' ' + m[4];
        m = DATE.exec(s);
        if (m) return (m[1] ? DAYS[m[1]] + L.comma + ' ' : '') + m[3] + L.dot + ' ' + MONTHS[m[2]] + (m[4] ? ' ' + m[4] : '');
        m = DATE_RANGE.exec(s);
        if (m) return m[2] + L.dot + (m[3] ? ' ' + MONTHS[m[1]] : '') + '–' + m[4] + L.dot + ' ' + MONTHS[m[3] || m[1]] + (m[5] ? ' ' + m[5] : '');
        return null;
    }

    // A short wording ("{0} days") only counts when what fills it is plainly a value, so a
    // sentence or a name that happens to share a word is left alone.
    const VALUE = /^[\d.,+\-–−%KMBG\s/:#?]*$/;
    const okHole = v => VALUE.test(v) || L.own.test(v) || exact.has(v) || date(v) !== null;

    function byPattern(s, depth) {
        for (const p of patterns) {
            if (p.literal && !s.includes(p.literal)) continue;
            const m = p.re.exec(s);
            if (!m) continue;
            const values = m.slice(1);
            if (p.letters < 8 && !values.every(okHole)) continue;
            const byHole = {};
            p.holes.forEach((h, i) => { byHole[h] = values[i]; });
            return p.own.replace(HOLE, h => {
                const v = byHole[h.slice(1, -1)];
                return v === undefined ? '' : (phrase(v, true, depth + 1) || v);
            });
        }
        return null;
    }

    // "Zombie Siege (ZS)": a known name followed by its short code.
    function withShortCode(s) {
        const m = /^(.+) (\([A-Z]{2,4}\))$/.exec(s);
        return m && exact.has(m[1]) ? exact.get(m[1]) + ' ' + m[2] : null;
    }

    const LEAD = /^[^A-Za-z0-9{“"'([]*/;
    const TAIL = /[\s:…*→↓↑▾▸✕×✓·—–,|]+$/;

    // One phrase: known text, date, then pattern. Null when there is nothing to say.
    function phrase(s, patternsToo, depth) {
        const lead = LEAD.exec(s)[0];
        const rest = s.slice(lead.length);
        let tail = (TAIL.exec(rest) || [''])[0];
        const body = tail ? rest.slice(0, -tail.length) : rest;
        if (lang === 'fr') tail = tail.replace(/^:/, '\u00a0:');   // French sets a space before a colon
        const key = body.replace(/\s+/g, ' ');
        if (!/[A-Za-z]{2}/.test(key)) return null;
        let own = exact.get(key);
        if (own === undefined) own = date(key);
        if (own === null) own = withShortCode(key);
        if (own === null && patternsToo && depth < 3) own = byPattern(key, depth);
        return own === null || own === undefined ? null : lead + own + tail;
    }

    function parts(s, sep, patternsToo) {
        let hit = false;
        const out = s.split(sep).map(p => {
            const own = phrase(p, patternsToo, 0);
            if (own !== null) hit = true;
            return own === null ? p : own;
        });
        return hit ? out.join(sep) : null;
    }

    const cache = [new Map(), new Map()];
    function translate(s, patternsToo) {
        if (s.length > 1500 || !/[A-Za-z]{2}/.test(s)) return null;
        const c = cache[patternsToo ? 1 : 0];
        if (c.has(s)) return c.get(s);
        let own = phrase(s, patternsToo, 0);
        if (own === null && s.includes(' · ')) own = parts(s, ' · ', patternsToo);
        if (own === null && s.includes('\n')) own = parts(s, '\n', patternsToo);
        if (own === null && s.includes(' — ')) own = parts(s, ' — ', patternsToo);
        if (c.size > 20000) c.clear();
        c.set(s, own);
        return own;
    }
    window.I18n.t = s => (typeof s === 'string' && translate(s, true)) || s;

    // ---- Page ----

    const SKIP = 'script, style, textarea, code, pre, [contenteditable="true"], .tl-text';
    // Inside a translate="no" container these still hold the app's own words.
    const OWN_WORDS = 'th, button, label, h1, h2, h3, h4, caption, .status-msg, .empty-state, td[colspan]';

    function mode(el) {               // 0 leave alone, 1 whole known texts, 2 patterns too
        if (!el || el.closest(SKIP)) return 0;
        const no = el.closest('[translate]');
        if (!no || no.getAttribute('translate') !== 'no') return 2;
        if (no === el) return 0;
        const own = el.closest(OWN_WORDS);
        return own && no.contains(own) ? 2 : 1;
    }

    function doText(n) {
        const el = n.parentElement;
        const s = n.nodeValue;
        if (!s || s.length < 2) return;
        const seen = originals.get(n);
        if (seen && seen.out === s) return;
        if (el && el.tagName === 'TITLE') {
            const out = parts(s, ' - ', true);
            if (out !== null) { originals.set(n, { src: s, out }); n.nodeValue = out; }
            return;
        }
        const m = mode(el);
        if (!m) return;
        const own = translate(s, m === 2);
        if (own === null || own === s) return;
        // An <option> without a value attribute submits its text, which must stay the original.
        if (el.tagName === 'OPTION' && !el.hasAttribute('value')) el.setAttribute('value', s.trim());
        originals.set(n, { src: s, out: own });
        n.nodeValue = own;
    }

    const ATTRS = ['placeholder', 'title', 'aria-label', 'alt'];
    function doAttr(el, a) {
        const s = el.getAttribute(a);
        if (!s) return;
        let seen = attrOriginals.get(el);
        if (seen && seen[a] === s) return;
        if (el.closest('.tl-text')) return;
        const own = translate(s, true);
        if (own === null || own === s) return;
        if (!seen) attrOriginals.set(el, seen = {});
        seen[a] = own;
        el.setAttribute(a, own);
    }

    const ATTR_SEL = ATTRS.map(a => '[' + a + ']').join(',');
    function walk(node) {
        if (node.nodeType === Node.TEXT_NODE) { doText(node); return; }
        if (node.nodeType !== Node.ELEMENT_NODE) return;
        if (node.matches(ATTR_SEL)) ATTRS.forEach(a => doAttr(node, a));
        node.querySelectorAll(ATTR_SEL).forEach(el => ATTRS.forEach(a => doAttr(el, a)));
        const texts = [];
        const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT);
        for (let n = walker.nextNode(); n; n = walker.nextNode()) texts.push(n);
        texts.forEach(doText);
    }

    new MutationObserver(records => {
        records.forEach(r => {
            if (r.type === 'childList') r.addedNodes.forEach(n => { if (n.isConnected) walk(n); });
            else if (r.type === 'characterData') doText(r.target);
            else doAttr(r.target, r.attributeName);
        });
    }).observe(document, {
        subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRS,
    });
    walk(document.documentElement);
})();
