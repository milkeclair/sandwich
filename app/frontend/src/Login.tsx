import styles from './Login.module.css'

export function Login() {
  return (
    <dialog id="windowsLogin" className={styles.login} aria-labelledby="windowsTitle">
      <form method="dialog" autoComplete="off">
        <h2 id="windowsTitle">Windows にサインイン</h2>
        <p id="windowsTarget" />
        <label>
          ユーザー名
          <input
            id="windowsUser"
            required
            maxLength={256}
            autoCapitalize="none"
            spellCheck={false}
          />
        </label>
        <label>
          パスワード
          <input
            id="windowsPassword"
            type="password"
            required
            maxLength={1024}
            autoComplete="off"
          />
        </label>
        <label>
          ドメイン（任意）
          <input id="windowsDomain" maxLength={255} autoCapitalize="none" spellCheck={false} />
        </label>
        <section>
          <button type="button" id="windowsCancel">
            キャンセル
          </button>
          <button type="submit">サインイン</button>
        </section>
      </form>
    </dialog>
  )
}
