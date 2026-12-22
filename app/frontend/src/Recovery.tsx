import type { devices } from './devices'
import styles from './Recovery.module.css'

export function Recovery() {
  return (
    <>
      <button type="button" id="grants" hidden>
        復旧の許可
      </button>
      <dialog id="recovery" aria-labelledby="recoveryTitle" className={styles.dialog}>
        <h2 id="recoveryTitle">復旧を許可する端末</h2>
        <p id="recoveryScope" />
        <p>保存すると、選んだ端末から復旧受付中に接続する際、このPCでの承認を省略します。</p>
        <div id="candidates" />
        <p role="status" id="grantStatus" />
        <section>
          <button type="button" id="dismiss">
            キャンセル
          </button>
          <button type="button" id="saveGrants" disabled>
            保存
          </button>
        </section>
      </dialog>
    </>
  )
}

export function bindRecovery(request: ReturnType<typeof devices>, platform: 'windows' | 'linux') {
  const open = document.querySelector<HTMLButtonElement>('#grants')
  const dialog = document.querySelector<HTMLDialogElement>('#recovery')
  const scope = document.querySelector('#recoveryScope')
  const list = document.querySelector('#candidates')
  const status = document.querySelector('#grantStatus')
  const cancel = document.querySelector<HTMLButtonElement>('#dismiss')
  const save = document.querySelector<HTMLButtonElement>('#saveGrants')
  if (!open || !scope || !dialog || !list || !status || !cancel || !save) return
  scope.textContent =
    platform === 'linux'
      ? '復旧にはWayVNCとSandwichの復旧受付の設定が必要です。接続時にWayVNCで認証します。'
      : 'サインイン前の復旧にはリモートデスクトップと起動時の受付の設定が必要です。接続時にWindowsで認証します。'
  let revision = 0
  open.hidden = false
  cancel.onclick = () => dialog.close()
  dialog.oncancel = (event) => {
    if (cancel.disabled) event.preventDefault()
  }
  open.onclick = async (event) => {
    if (!event.isTrusted || dialog.open) return
    const current = ++revision
    list.replaceChildren()
    save.disabled = true
    save.onclick = null
    status.textContent = '登録を確認しています…'
    dialog.showModal()
    try {
      const reply = await request('recovery-list')
      if (!dialog.open || revision !== current) return
      if (!reply.devices?.length) {
        status.textContent = '登録済み端末で自動許可にした端末が候補になります。'
        return
      }
      const choices = reply.devices.map(({ id, key, binding, recovery }) => {
        const label = document.createElement('label')
        const box = document.createElement('input')
        box.type = 'checkbox'
        box.checked = Boolean(recovery)
        label.append(box, id)
        list.append(label)
        return { box, device: { id, key, binding } }
      })
      status.textContent = 'すべて外して保存すると、復旧の許可をすべて取り消します。'
      save.disabled = false
      save.onclick = async (click) => {
        if (!click.isTrusted || save.disabled || !dialog.open || revision !== current) return
        const selected = choices.filter(({ box }) => box.checked).map(({ device }) => device)
        save.disabled = true
        cancel.disabled = true
        try {
          await request('recovery-save', { self: reply.self, selected })
          dialog.close()
        } catch {
          status.textContent = '保存結果を確認できません。閉じてからもう一度開いてください。'
        } finally {
          cancel.disabled = false
        }
      }
    } catch {
      if (dialog.open && revision === current)
        status.textContent = 'このPCで端末登録を済ませ、受信を停止してから開いてください。'
    }
  }
}
