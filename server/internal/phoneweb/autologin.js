// Kiestoon one-click sign-in for a phone's own web interface.
// Added by the Kiestoon gateway to the phone's pages. It fills in the phone's admin user name and
// password on a sign-in form and submits it, so the phone's own page signs in the way its firmware
// expects (some phones encrypt the password in the page first). It only acts on a real sign-in form:
// exactly one empty password field and few other fields, never on settings pages.
(function () {
  'use strict'
  if (window.__kiestoonPhoneweb) return
  window.__kiestoonPhoneweb = true

  var KEY = 'kiestoon-phoneweb-tries'
  var nl = /^nl\b/i.test(navigator.language || '')
  var text = nl
    ? { ok: 'Ingelogd via Kiestoon', busy: 'Inloggen via Kiestoon…', failed: 'Automatisch inloggen lukte niet. De telefoon heeft het wachtwoord uit Kiestoon misschien nog niet: start hem opnieuw of gebruik Resync.', close: 'Sluiten' }
    : { ok: 'Signed in via Kiestoon', busy: 'Signing in via Kiestoon…', failed: 'Automatic sign-in did not work. The phone may not have the password from Kiestoon yet: restart it or use Resync.', close: 'Close' }

  function tries(v) {
    try {
      if (v === undefined) return +(sessionStorage.getItem(KEY) || 0)
      if (v === 0) sessionStorage.removeItem(KEY)
      else sessionStorage.setItem(KEY, String(v))
    } catch (e) { /* storage blocked */ }
    return 0
  }

  function visible(el) {
    if (!el || el.disabled || el.type === 'hidden') return false
    var r = el.getBoundingClientRect()
    if (r.width === 0 && r.height === 0) return false
    var s = window.getComputedStyle(el)
    return s.visibility !== 'hidden' && s.display !== 'none'
  }

  // The sign-in form on this page, or null.
  function findLogin() {
    var inputs = Array.prototype.filter.call(document.querySelectorAll('input'), visible)
    var pws = inputs.filter(function (i) { return i.type === 'password' })
    if (pws.length !== 1 || pws[0].value) return null
    var others = inputs.filter(function (i) { return /^(text|email|tel|number|search|)$/.test(i.type) })
    if (others.length > 3) return null
    var pw = pws[0]
    var scope = pw.form || document
    var user = null
    others.forEach(function (i) {
      if (user || !(scope === document || i.form === scope)) return
      if (i.compareDocumentPosition(pw) & Node.DOCUMENT_POSITION_FOLLOWING) user = i
    })
    if (!user && others.length === 1) user = others[0]
    return { pw: pw, user: user, scope: scope }
  }

  // Sets a value the way typing does, so pages built with Vue or React notice it.
  function setValue(el, v) {
    var proto = Object.getPrototypeOf(el)
    var d = Object.getOwnPropertyDescriptor(proto, 'value') || Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')
    if (d && d.set) d.set.call(el, v)
    else el.value = v
    el.dispatchEvent(new Event('input', { bubbles: true }))
    el.dispatchEvent(new Event('change', { bubbles: true }))
  }

  // Phones without a user name field often let you pick the admin account (Poly: a radio button).
  function pickAdmin(scope) {
    var picked = false
    Array.prototype.forEach.call(scope.querySelectorAll('input[type=radio]'), function (r) {
      var label = (r.value + ' ' + (r.id || '') + ' ' + ((r.labels && r.labels[0] && r.labels[0].textContent) || '')).toLowerCase()
      if (!picked && /admin/.test(label)) { r.click(); picked = true }
    })
    Array.prototype.forEach.call(scope.querySelectorAll('select'), function (s) {
      Array.prototype.forEach.call(s.options, function (o) {
        if (!picked && /admin/i.test(o.value + ' ' + o.text)) { s.value = o.value; s.dispatchEvent(new Event('change', { bubbles: true })); picked = true }
      })
    })
  }

  var loginWords = /^(log ?in|sign ?in|login|inloggen|aanmelden|anmelden|connexion|submit|ok|confirm)$/i

  function submit(f) {
    var scope = f.scope
    var buttons = Array.prototype.filter.call(scope.querySelectorAll('button, input[type=submit], input[type=button], input[type=image], a'), visible)
    var btn = buttons.filter(function (b) { return b.type === 'submit' && b.tagName !== 'A' })[0] ||
      buttons.filter(function (b) {
        var t = (b.value || b.textContent || b.id || '').trim()
        return loginWords.test(t) || /login|logon|signin/i.test(b.id || '')
      })[0]
    if (btn) { btn.click(); return }
    if (f.pw.form && f.pw.form.requestSubmit) { f.pw.form.requestSubmit(); return }
    if (f.pw.form) { f.pw.form.submit(); return }
    ;['keydown', 'keypress', 'keyup'].forEach(function (type) {
      f.pw.dispatchEvent(new KeyboardEvent(type, { key: 'Enter', code: 'Enter', keyCode: 13, which: 13, bubbles: true }))
    })
  }

  var badgeEl = null
  function badge(kind) {
    if (window.top !== window.self) return
    if (!document.body) return
    if (!badgeEl) {
      badgeEl = document.createElement('div')
      badgeEl.setAttribute('role', 'status')
      badgeEl.style.cssText = 'position:fixed;z-index:2147483647;right:16px;bottom:16px;max-width:340px;display:flex;gap:10px;align-items:flex-start;' +
        'padding:10px 14px;border-radius:12px;font:13px/1.4 Inter,system-ui,sans-serif;box-shadow:0 8px 30px rgba(0,0,0,.25);' +
        'background:#0e1524;color:#e6edf7;border:1px solid #1c2638'
      document.body.appendChild(badgeEl)
    }
    var dot = kind === 'failed' ? '#f59e0b' : kind === 'ok' ? '#22c55e' : '#38bdf8'
    badgeEl.innerHTML = ''
    var d = document.createElement('span')
    d.style.cssText = 'flex:none;width:8px;height:8px;margin-top:6px;border-radius:50%;background:' + dot
    var s = document.createElement('span')
    s.textContent = text[kind]
    var x = document.createElement('a')
    x.href = '/__kiestoon/close'
    x.textContent = text.close
    x.style.cssText = 'flex:none;color:#38bdf8;text-decoration:none;margin-left:6px'
    badgeEl.appendChild(d); badgeEl.appendChild(s); badgeEl.appendChild(x)
    if (kind === 'ok') setTimeout(function () { if (badgeEl) { badgeEl.remove(); badgeEl = null } }, 4000)
  }

  var busy = false
  var done = false
  function attempt() {
    if (busy || done) return
    var f = findLogin()
    if (!f) return
    var n = tries()
    if (n >= 2) { done = true; badge('failed'); return }
    busy = true
    tries(n + 1)
    badge('busy')
    fetch('/__kiestoon/login', { credentials: 'same-origin', headers: { 'X-Kiestoon-Phoneweb': '1' } })
      .then(function (r) { return r.ok ? r.json() : Promise.reject(r.status) })
      .then(function (c) {
        if (f.user) setValue(f.user, c.user)
        else pickAdmin(f.scope)
        setValue(f.pw, c.password)
        setTimeout(function () { submit(f); busy = false; done = true; watchResult() }, 150)
      })
      .catch(function () { busy = false; done = true })
  }

  // Single page interfaces swap the form out without a new page: the form going away means it worked.
  function watchResult() {
    var t0 = Date.now()
    var iv = setInterval(function () {
      if (!findLogin()) { clearInterval(iv); tries(0); badge('ok'); return }
      if (Date.now() - t0 > 8000) { clearInterval(iv); done = false; attempt() }
    }, 400)
  }

  function start() {
    // A page without a sign-in form after a sign-in: it worked.
    if (!findLogin() && tries() > 0) { tries(0); badge('ok') }
    attempt()
    // Pages that draw their form with script: keep looking for a little while.
    var t0 = Date.now()
    var mo = new MutationObserver(function () {
      if (Date.now() - t0 > 15000) { mo.disconnect(); return }
      attempt()
    })
    mo.observe(document.documentElement, { childList: true, subtree: true })
    setTimeout(function () { mo.disconnect() }, 15000)
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start)
  else start()
})()
