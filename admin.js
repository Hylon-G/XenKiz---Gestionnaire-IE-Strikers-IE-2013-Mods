// Onglet Admin (propriétaire) : 100 %, argent et jauges.
'use strict';
(() => {
  const box = document.querySelector('#admin');
  let drawn = '';
  const names = {s1: 'Inazuma Eleven Strikers', s13: 'Inazuma Eleven GO Strikers 2013'};

  window.renderAdmin = () => {
    const a = st.admin;
    document.querySelector('[data-view=admin]').hidden = !a.open;
    box.hidden = !a.open || view !== 'admin';
    let html = '';
    if (a.open) {
      html = ['s1', 's13'].map(k => {
        const id = st.games[k].id;
        const list = a.codes.filter(c => c.game === k && (!id || c.disc === id));
        return `<article class="mod on"><h4>${names[k]}</h4><p class="note">${id ? 'Version détectée : ' + esc(id) : 'Jeu pas encore choisi : toutes les versions sont affichées.'}</p>
          ${list.length ? list.map(c => `<label class="opt"><span>${esc(c.title)}<br><small>${esc(c.cat)}${id ? '' : ' · ' + esc(c.disc)}${c.note ? ' · ' + esc(c.note) : ''}</small></span>
            <input type="checkbox" data-code="${c.id}" ${c.on ? 'checked' : ''}></label>`).join('') : '<p class="note">Aucun code connu pour cette version.</p>'}</article>`;
      }).join('') + `<div style="grid-column:1/-1"><button id="aFull">★ Activer tout le 100 %</button> <button id="aOff">Tout désactiver</button></div>`;
    }
    // Ne pas redessiner pour rien : la saisie en cours serait effacée.
    if (html !== drawn) box.innerHTML = drawn = html;
  };

  const active = () => st.admin.codes.filter(c => c.on).map(c => c.id);
  const apply = codes => { drawn = ''; return act('admin-codes', {codes}); };

  box.addEventListener('change', e => {
    const id = e.target.dataset.code;
    if (id) apply(e.target.checked ? [...active(), id] : active().filter(x => x !== id));
  });
  box.addEventListener('click', e => {
    const id = e.target.closest('button')?.id;
    if (id === 'aFull') apply([...new Set([...active(), ...st.admin.codes.filter(c => c.cat.startsWith('100') && (!st.games[c.game].id || st.games[c.game].id === c.disc)).map(c => c.id)])]);
    if (id === 'aOff') apply([]);
  });
})();
