import styles from "./App.module.css";
import { Diagnostics } from "./Diagnostics";
import { Header } from "./Header";
import { Login } from "./Login";
import { Partner } from "./Partner";
import { Reception } from "./Reception";
import { Recovery } from "./Recovery";
import { Resolution } from "./Resolution";
import { Settings } from "./Settings";
import cursorStyle from "./touch/Cursor.module.css";
import { TouchCursor } from "./touch/TouchCursor";
import { TouchMode } from "./touch/TouchMode";
import viewer from "./Viewer.module.css";
export function App() {
	return (
		<>
			<Login />
			<Header />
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
				<Reception />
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
					<input
						id="nickname"
						maxLength={32}
						autoComplete="off"
						aria-describedby="nameError"
					/>
				</label>
				<small id="nameError" role="alert" hidden />
				<small>
					相手には確認済みのメールアドレス、端末名、公開鍵が表示されます。
				</small>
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
				<Settings />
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
					<small>
						許可すると相手は全モニターを操作でき、再生音が共有されます。
						{window.sandwichAndroid
							? "相手が新しくコピーしたテキストをこの端末で受け取ります。"
							: "PCの共有中は新しくコピーしたテキストも同期します。"}
					</small>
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
					<div
						id="monitor"
						className={viewer.tabs}
						role="tablist"
						aria-label="モニター"
						hidden
					/>
					<details id="tools" hidden>
						<summary>操作</summary>
						<section className={viewer.bar}>
							<button type="button" id="sound" hidden>
								消音
							</button>
							<button type="button" id="leave" className={styles.stop}>
								切断
							</button>
						</section>
						<section className={viewer.options}>
							<Resolution />
							<TouchMode />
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
							<button type="button" id="full" hidden>
								全画面切替
							</button>
							<button id="lockMouse" type="button" hidden>
								マウス固定
							</button>
							<small id="lockInfo" role="status" hidden></small>
							<button type="button" id="imeOn">
								IME オン
							</button>
							<button type="button" id="imeOff">
								IME オフ
							</button>
							<small id="size"></small>
							<button type="button" id="stats">
								性能
							</button>
						</section>
					</details>
					<Partner />
				</div>
				<p id="metrics" hidden></p>
				<div className={viewer.viewport}>
					<canvas
						id="display"
						tabIndex={-1}
						style={{ objectFit: "contain", touchAction: "none" }}
						hidden
					></canvas>
					<span
						hidden
						id="hostCursor"
						aria-hidden="true"
						className={cursorStyle.cursor}
					/>
					<TouchCursor />
				</div>
			</div>
			<Diagnostics className={styles.panel} />
		</>
	);
}
