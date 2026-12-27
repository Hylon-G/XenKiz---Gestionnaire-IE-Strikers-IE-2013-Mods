// Écran Connexion / Créer un compte, style éclair noir et jaune.
'use strict';
(() => {
  const css = document.createElement('style');
  css.textContent = `
#auth{border:2px solid #ffd400;border-radius:4px;background:#0a0a0a;color:#fff;padding:0;width:min(580px,94vw);box-shadow:0 0 50px -8px #ffd400aa;overflow-x:hidden}
#auth::backdrop{background:#000 url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 1000 700' fill='none' stroke='%23ffd400' stroke-linejoin='bevel'%3E%3Cpath stroke-width='7' opacity='.55' d='M190-10 120 190l75 8-105 230 62 4-90 290'/%3E%3Cpath stroke-width='3' opacity='.3' d='M195 198l90 90-20 45 60 80M90 428l-70 60'/%3E%3Cpath stroke-width='7' opacity='.55' d='M860-10l45 170-80 25 110 240-70 12 55 280'/%3E%3Cpath stroke-width='3' opacity='.3' d='M825 185l-85 70 18 40-70 90M935 425l70 45'/%3E%3C/svg%3E") center/cover}
#auth .head{background:#ffd400;color:#0a0a0a;padding:14px 22px 16px;font:italic 900 34px/1 Impact,"Arial Narrow",sans-serif;letter-spacing:2px;clip-path:polygon(0 0,100% 0,100% 74%,62% 74%,54% 100%,55% 80%,0 80%)}
#auth form{display:grid;gap:8px;padding:12px 22px 20px}
#auth .tabs2{display:grid;grid-template-columns:1fr 1fr;gap:4px;border:1px solid #3a3300;padding:4px;margin:0}
#auth button{border-radius:0;background:#141414;border:1px solid #3a3300;color:#fff;text-transform:uppercase;letter-spacing:2px;font-style:italic;font-weight:900}
#auth .tabs2 button[aria-selected=true]{background:#ffd400;color:#0a0a0a;border-color:#ffd400}
#auth label{font-size:13px;color:#ffd400;font-weight:700;text-transform:uppercase;letter-spacing:1px}
#auth input:not([type=checkbox]){width:100%;margin-top:4px;padding:11px 12px;font:inherit;color:#fff;background:#111;border:0;border-bottom:2px solid #5c5000;text-transform:none}
#auth input:focus{outline:0;border-bottom-color:#ffd400;background:#181600}
#auth .ok{display:flex;gap:10px;align-items:flex-start;color:#ddd;text-transform:none;letter-spacing:0;font-weight:400;margin-top:4px}
#auth .ok input{accent-color:#ffd400;width:17px;height:17px;flex:none}
#auth .send{margin-top:10px;padding:14px;font-size:19px;background:#ffd400;color:#0a0a0a;border:0}
#auth #authErr{color:#ff7b6b;min-height:1.4em;font-size:14px}
#auth details{font-size:12px;color:#999;text-align:center}#auth summary{cursor:pointer}`;
  document.head.append(css);

  const dlg = document.createElement('dialog');
  dlg.id = 'auth';
  dlg.setAttribute('aria-label', 'Connexion à Xenkiz');
  dlg.innerHTML = `<div class="head"><svg viewBox="0 0 32 32" width="24" height="24" style="vertical-align:-3px;margin-right:8px" aria-hidden="true"><path fill="currentColor" d="M19 2 6 18h8l-2 12 14-17h-9z"/></svg>XENKIZ</div><form novalidate>
    <div class="tabs2" role="tablist"><button type="button" role="tab" data-mode="login">Connexion</button><button type="button" role="tab" data-mode="register">Créer un compte</button></div>
    <label>Pseudo<input name="name" autocomplete="username" maxlength="20"></label>
    <label>Mot de passe<input name="password" type="password" maxlength="100"></label>
    <label class="reg">Confirmer le mot de passe<input name="confirm" type="password" maxlength="100"></label>
    <label class="ok reg"><input name="accept" type="checkbox"><span>J'accepte les CGU / RGPD et je confirme avoir 15 ans+ (ou accord parental)</span></label>
    <button class="send"></button>
    <p id="authErr" role="alert"></p>
    <details><summary>CGU et confidentialité</summary><p>Ton pseudo et une empreinte de ton mot de passe sont enregistrés uniquement sur ce PC, dans le fichier config.json de Xenkiz. Ils ne sont pas envoyés sur Internet. Pour supprimer ton compte, demande au propriétaire du PC de le retirer de ce fichier.</p></details>
  </form>`;
  document.body.append(dlg);

  const form = dlg.querySelector('form'), err = dlg.querySelector('#authErr');
  let mode = 'login', clear = 0;
  function setMode(m) {
    mode = m;
    err.textContent = '';
    dlg.querySelectorAll('[data-mode]').forEach(b => b.setAttribute('aria-selected', b.dataset.mode === m));
    dlg.querySelectorAll('.reg').forEach(e => e.style.display = m === 'register' ? '' : 'none');
    dlg.querySelector('.send').textContent = m === 'register' ? 'Créer mon compte' : 'Se connecter';
    form.password.autocomplete = m === 'register' ? 'new-password' : 'current-password';
  }
  setMode('login');

  dlg.addEventListener('click', e => { const m = e.target.closest('[data-mode]'); if (m) setMode(m.dataset.mode); });
  dlg.addEventListener('cancel', e => e.preventDefault());
  // Échap ou la manette ne permettent pas de passer l'écran.
  dlg.addEventListener('close', () => { if (st && !st.user) dlg.showModal(); });
  form.addEventListener('submit', async e => {
    e.preventDefault();
    err.textContent = '';
    await act(mode, {name: form.name.value, password: form.password.value, confirm: form.confirm.value, accept: form.accept.checked});
    if (st.user) form.reset(); else err.textContent = st.error || '';
  });

  const chip = document.querySelector('#bUser');
  chip.onclick = () => { setMode('login'); view = 'mine'; act('logout'); };
  window.renderAuth = () => {
    chip.hidden = !st.user;
    chip.textContent = `⚡ ${st.user}${st.admin.open ? ' (admin)' : ''} · Déconnexion`;
    if (st.user && dlg.open) dlg.close();
  };
  // On attend la fin de l'intro avant d'afficher la connexion.
  setInterval(() => {
    clear = st && !st.user && !document.querySelector('#intro') ? clear + 1 : 0;
    if (clear >= 2 && !dlg.open) dlg.showModal();
  }, 300);
})();
