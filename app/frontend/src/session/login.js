import { $ } from './status'

export function login(session, msg, bridge) {
  const dialog = $('#windowsLogin')
  const form = dialog.querySelector('form')
  const target = $('#windowsTarget')
  const cancel = $('#windowsCancel')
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
      user: $('#windowsUser').value,
      domain: $('#windowsDomain').value,
      password: $('#windowsPassword').value,
    })
  }
  dialog.oncancel = cancel.onclick = (event) => {
    event.preventDefault()
    reply({ cancel: true })
  }
  target.textContent = msg.host + ' · ' + session.device.id
  dialog.showModal()
  $('#windowsUser').focus()
  return close
}
