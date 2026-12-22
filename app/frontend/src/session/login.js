import { $ } from './status'

export function login(session, msg, bridge) {
  const dialog = $('#desktopLogin')
  const form = dialog.querySelector('form')
  const target = $('#desktopTarget')
  const cancel = $('#desktopCancel')
  const domain = $('#desktopDomain')
  const vnc = session.protocol === 'vnc'
  $('#desktopTitle').textContent = session.system + ' にサインイン'
  domain.parentElement.hidden = domain.disabled = vnc
  function close() {
    form.onsubmit = dialog.oncancel = cancel.onclick = null
    form.reset()
    target.textContent = ''
    if (dialog.open) dialog.close()
  }
  function reply(fields) {
    if (!dialog.open) return
    close()
    bridge.postMessage(
      'sandwich:desktop:login:' +
        JSON.stringify({
          id: session.nonce,
          token: msg.token,
          ...fields,
        }),
    )
  }
  form.onsubmit = (event) => {
    event.preventDefault()
    reply({
      user: $('#desktopUser').value,
      domain: vnc ? '' : domain.value,
      password: $('#desktopPassword').value,
    })
  }
  dialog.oncancel = cancel.onclick = (event) => {
    event.preventDefault()
    reply({ cancel: true })
  }
  target.textContent = msg.host + ' · ' + session.device.id
  dialog.showModal()
  $('#desktopUser').focus()
  return close
}
