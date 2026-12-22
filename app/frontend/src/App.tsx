import styles from './App.module.css'
import { Diagnostics } from './Diagnostics'
import { Login } from './Login'
import { Recovery } from './Recovery'
import { Resolution } from './Resolution'
import viewer from './Viewer.module.css'
export function App() {
  return (
    <>
      <Login />
      <header>
        <h1>🥪 sandwich</h1>
        <button type="button" id="updates">
          更新を確認
        </button>
        <button type="button" id="minimise" hidden>
          最小化
        </button>
      </header>
      <section>
        <p role="status" id="status" />
        <button type="button" hidden className={styles.stop} id="end">
          切断
        </button>
      </section>
      <div id="home">
        <small id="outcome"></small>
        <button type="button" id="enroll" hidden>
          この端末を登録
        </button>
        <button type="button" hidden id="verifyHost">
          本人確認して受信を開始
        </button>
        <article hidden id="receive">
          <div>
            <h2>この端末への接続</h2>
          </div>
          <button type="button" id="host">
            受信を開始
          </button>
        </article>
        <article>
          <div>
            <label htmlFor="code">
              <b>相手の端末ID</b>
            </label>
            <input
              id="code"
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
              placeholder="ABCD-EFGH-JKMN"
            />
          </div>
          <button type="button" id="join">
            接続を要求
          </button>
        </article>
        <label>
          端末名（任意）
          <input id="nickname" maxLength={32} autoComplete="off" />
        </label>
        <small>相手には確認済みのメールアドレス、端末名、公開鍵が表示されます。</small>
        <section>
          <button type="button" id="owned">
            自分の端末
          </button>
          <button type="button" id="devices">
            登録済み端末
          </button>
          <Recovery />
          <button type="button" id="logout">
            この端末でログアウト
          </button>
          <small id="self"></small>
        </section>
        <div id="peers"></div>
        <details id="settings">
          <summary>仲介先の設定</summary>
          <article>
            <div>
              <label htmlFor="endpoint">仲介先URL</label>
              <input
                id="endpoint"
                placeholder="https://example.com/"
                type="url"
                autoComplete="off"
                spellCheck={false}
                maxLength={512}
              />
              <small>
                変更には受信の停止が必要です。端末登録とログイン情報は仲介先ごとに保存されます。
              </small>
            </div>
            <button type="button" id="saveEndpoint">
              仲介先を保存
            </button>
          </article>
        </details>
      </div>
      <article hidden id="waiting">
        <div>
          <p>この端末の ID</p>
          <strong id="number"></strong>
        </div>
        <button type="button" id="copy">
          コピー
        </button>
      </article>
      <article hidden id="comparison">
        <div>
          <h2>確認コード</h2>
          <strong id="digits" />
          <p>両端のコードを照合し、違えば切断してください。</p>
        </div>
        <button type="button" id="match" hidden>
          一致する
        </button>
      </article>
      <article hidden id="prompt">
        <div>
          <h2>遠隔操作の要求</h2>
          <p id="identity"></p>
          <small>許可すると相手は全モニターを切り替えて端末を操作でき、再生音も聞こえます。</small>
        </div>
        <button type="button" id="reject" className={styles.stop}>
          拒否
        </button>
        <button type="button" id="forget" hidden>
          要求を終了して登録解除
        </button>
        <button type="button" id="share">
          許可して登録
        </button>
      </article>
      <div id="stage" className={viewer.stage}>
        <div className={viewer.overlay}>
          <details id="tools" hidden>
            <summary>操作</summary>
            <section className={viewer.bar}>
              <label>
                モニター<select id="monitor"></select>
              </label>
              <button type="button" id="sound" hidden>
                消音
              </button>
              <button type="button" id="leave" className={styles.stop}>
                切断
              </button>
            </section>
            <section className={viewer.options}>
              <Resolution />
              <label id="rate" hidden>
                フレームレート
                <select id="fps">
                  <option value="30">30 fps</option>
                  <option value="60">60 fps</option>
                </select>
              </label>
              <label>
                倍率
                <select id="zoom">
                  <option value="100">画面に合わせる</option>
                  <option value="75">75%</option>
                  <option value="125">125%</option>
                  <option value="150">150%</option>
                  <option value="200">200%</option>
                </select>
              </label>
              <button type="button" id="full">
                全画面
              </button>
              <small id="size"></small>
              <button type="button" id="stats">
                性能
              </button>
            </section>
          </details>
          <section hidden id="partner">
            <span id="remote"></span>
            <button type="button" id="revoke">
              切断して登録解除
            </button>
          </section>
        </div>
        <p id="metrics" hidden></p>
        <div className={viewer.viewport}>
          <canvas
            tabIndex={-1}
            style={{ objectFit: 'contain', touchAction: 'none' }}
            hidden
          ></canvas>
        </div>
      </div>
      <Diagnostics className={styles.panel} />
    </>
  )
}
