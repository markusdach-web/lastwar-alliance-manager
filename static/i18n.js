// German interface.
//
// Pages are written in English. For a reader whose language is German (the default; the
// Language options in the user menu change it, per browser) this module replaces the app's own
// texts as they reach the page: it looks each text node and each placeholder / title /
// aria-label up in i18n-de.js, before the browser paints. Page code keeps building English and
// needs no changes. A text the dictionary lacks stays English.
//
// Loaded in <head>, before anything else that draws. What it never touches: form values,
// member-written prose under .tl-text, an element that itself carries translate="no", and
// (inside a translate="no" container such as a data table) anything but whole known texts.
(function () {
    'use strict';

    const PREF = 'amPref:language';   // UserPrefs' key; read here because global.js loads later
    let lang = 'de';
    try { lang = localStorage.getItem(PREF) === 'en' ? 'en' : 'de'; } catch (_) { /* storage unavailable */ }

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

    window.I18n = { lang, t: s => s, source };
    if (lang !== 'de' || !window.I18N_DE) return;
    document.documentElement.lang = 'de';

    // Dates the page formats in "the browser's language" follow the app's language instead.
    ['toLocaleDateString', 'toLocaleTimeString', 'toLocaleString'].forEach(fn => {
        const native = Date.prototype[fn];
        Date.prototype[fn] = function (locales, opts) { return native.call(this, locales || 'de-DE', opts); };
    });

    // ---- Lookup ----

    const exact = new Map();
    const patterns = [];
    const HOLE = /\{\d+\}/g;
    Object.keys(window.I18N_DE).forEach(k => {
        const de = window.I18N_DE[k];
        exact.set(k, de);
        if (!/\{\d+\}/.test(k)) return;
        const parts = k.split(HOLE);
        const letters = parts.join('').replace(/[^A-Za-z]/g, '').length;
        patterns.push({
            letters,
            literal: parts.reduce((a, b) => (b.length > a.length ? b : a), ''),
            holes: k.match(HOLE).map(h => h.slice(1, -1)),
            re: new RegExp('^' + parts.map(p => p.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('(.{0,120}?)') + '$'),
            de,
        });
    });
    patterns.sort((a, b) => b.letters - a.letters);   // the most specific wording wins

    const DAYS = { Sun: 'So', Mon: 'Mo', Tue: 'Di', Wed: 'Mi', Thu: 'Do', Fri: 'Fr', Sat: 'Sa' };
    const MONTHS = { Jan: 'Jan.', Feb: 'Feb.', Mar: 'März', Apr: 'Apr.', May: 'Mai', Jun: 'Juni',
        Jul: 'Juli', Aug: 'Aug.', Sep: 'Sept.', Oct: 'Okt.', Nov: 'Nov.', Dec: 'Dez.' };
    const M = '(' + Object.keys(MONTHS).join('|') + ')';
    const DATE = new RegExp('^(?:(' + Object.keys(DAYS).join('|') + '),? )?' + M + ' (\\d{1,2})(?:, (\\d{4}))?$');
    const DATE_RANGE = new RegExp('^' + M + ' (\\d{1,2})[–-](?:' + M + ' )?(\\d{1,2})(?:, (\\d{4}))?$');

    const WHEN = new RegExp('^(Today|Tomorrow|' + Object.keys(DAYS).join('|') + ')(?: ' + M + ' (\\d{1,2}))? (\\d{2}:\\d{2})$');
    const GERMAN_DATE = /^(?:[A-Za-z]+[.,]{1,2} )?\d{1,2}\. [A-Za-zä]+\.?(?: \d{4})?$/;   // already formatted by the page

    function date(s) {
        let m = WHEN.exec(s);
        if (m) return (DAYS[m[1]] || exact.get(m[1])) + (m[2] ? ' ' + m[3] + '. ' + MONTHS[m[2]] : '') + ' ' + m[4];
        m = DATE.exec(s);
        if (m) return (m[1] ? DAYS[m[1]] + ', ' : '') + m[3] + '. ' + MONTHS[m[2]] + (m[4] ? ' ' + m[4] : '');
        m = DATE_RANGE.exec(s);
        if (m) return m[2] + '.' + (m[3] ? ' ' + MONTHS[m[1]] : '') + '–' + m[4] + '. ' + MONTHS[m[3] || m[1]] + (m[5] ? ' ' + m[5] : '');
        return null;
    }

    // A short wording ("{0} days") only counts when what fills it is plainly a value, so a
    // sentence or a name that happens to share a word is left alone.
    const VALUE = /^[\d.,+\-–−%KMBG\s/:#?]*$/;
    const okHole = v => VALUE.test(v) || GERMAN_DATE.test(v) || exact.has(v) || date(v) !== null;

    function byPattern(s, depth) {
        for (const p of patterns) {
            if (p.literal && !s.includes(p.literal)) continue;
            const m = p.re.exec(s);
            if (!m) continue;
            const values = m.slice(1);
            if (p.letters < 8 && !values.every(okHole)) continue;
            const byHole = {};
            p.holes.forEach((h, i) => { byHole[h] = values[i]; });
            return p.de.replace(HOLE, h => {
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
        const tail = (TAIL.exec(rest) || [''])[0];
        const body = tail ? rest.slice(0, -tail.length) : rest;
        const key = body.replace(/\s+/g, ' ');
        if (!/[A-Za-z]{2}/.test(key)) return null;
        let de = exact.get(key);
        if (de === undefined) de = date(key);
        if (de === null) de = withShortCode(key);
        if (de === null && patternsToo && depth < 3) de = byPattern(key, depth);
        return de === null || de === undefined ? null : lead + de + tail;
    }

    function parts(s, sep, patternsToo) {
        let hit = false;
        const out = s.split(sep).map(p => {
            const de = phrase(p, patternsToo, 0);
            if (de !== null) hit = true;
            return de === null ? p : de;
        });
        return hit ? out.join(sep) : null;
    }

    const cache = [new Map(), new Map()];
    function translate(s, patternsToo) {
        if (s.length > 1500 || !/[A-Za-z]{2}/.test(s)) return null;
        const c = cache[patternsToo ? 1 : 0];
        if (c.has(s)) return c.get(s);
        let de = phrase(s, patternsToo, 0);
        if (de === null && s.includes(' · ')) de = parts(s, ' · ', patternsToo);
        if (de === null && s.includes('\n')) de = parts(s, '\n', patternsToo);
        if (de === null && s.includes(' — ')) de = parts(s, ' — ', patternsToo);
        if (c.size > 20000) c.clear();
        c.set(s, de);
        return de;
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
        const de = translate(s, m === 2);
        if (de === null || de === s) return;
        // An <option> without a value attribute submits its text, which must stay the original.
        if (el.tagName === 'OPTION' && !el.hasAttribute('value')) el.setAttribute('value', s.trim());
        originals.set(n, { src: s, out: de });
        n.nodeValue = de;
    }

    const ATTRS = ['placeholder', 'title', 'aria-label', 'alt'];
    function doAttr(el, a) {
        const s = el.getAttribute(a);
        if (!s) return;
        let seen = attrOriginals.get(el);
        if (seen && seen[a] === s) return;
        if (el.closest('.tl-text')) return;
        const de = translate(s, true);
        if (de === null || de === s) return;
        if (!seen) attrOriginals.set(el, seen = {});
        seen[a] = de;
        el.setAttribute(a, de);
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
