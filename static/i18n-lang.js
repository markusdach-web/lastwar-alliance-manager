// Which language this page is in, and the one dictionary it needs.
//
// Loaded in <head> just before i18n.js. The choice in the user menu wins; without one, a
// browser set to French or Italian gets that language, everybody else German. English needs
// no dictionary. document.write puts the script straight behind this one, so the parser waits
// for it and i18n.js, the next script, finds the texts; the addresses come from this tag's
// data attributes because only the template knows a file's version.
(function () {
    'use strict';
    const LANGS = ['de', 'en', 'fr', 'it'];
    let lang = null;
    try { lang = localStorage.getItem('amPref:language'); } catch (_) { /* storage unavailable */ }
    if (!LANGS.includes(lang)) {
        const browser = (navigator.language || '').slice(0, 2).toLowerCase();
        lang = browser === 'fr' || browser === 'it' ? browser : 'de';
    }
    window.I18N_LANG = lang;
    const src = document.currentScript.dataset[lang];
    if (src) document.write('<script src="' + src + '"><\/script>');
})();
