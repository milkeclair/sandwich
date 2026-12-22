import styles from './Login.module.css'

export function Login() {
  return (
    <dialog id="desktopLogin" className={styles.login} aria-labelledby="desktopTitle">
      <form method="dialog" autoComplete="off">
        <h2 id="desktopTitle">Windows にサインイン</h2>
        <p id="desktopTarget" />
        <label>
          ユーザー名
          <input
            id="desktopUser"
            required
            maxLength={256}
            autoCapitalize="none"
            spellCheck={false}
          />
        </label>
        <label>
          パスワード
          <input
            id="desktopPassword"
            type="password"
            required
            maxLength={1024}
            autoComplete="off"
          />
        </label>
        <label>
          ドメイン（任意）
          <input id="desktopDomain" maxLength={255} autoCapitalize="none" spellCheck={false} />
        </label>
        <section>
          <button type="button" id="desktopCancel">
            キャンセル
          </button>
          <button type="submit">サインイン</button>
        </section>
      </form>
    </dialog>
  )
}
