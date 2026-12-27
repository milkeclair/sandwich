import styles from "./Recovery.module.css";

export function Recovery() {
	return (
		<>
			<button type="button" id="grants" aria-controls="recovery" hidden>
				復旧の許可
			</button>
			<dialog
				id="recovery"
				aria-labelledby="recoveryTitle"
				className={styles.dialog}
			>
				<h2 id="recoveryTitle">復旧を許可する端末</h2>
				<p id="recoveryScope" />
				<p id="recoveryNotice" aria-live="polite" hidden />
				<p>
					保存すると、選んだ端末から復旧受付中に接続する際、このPCでの承認を省略します。
				</p>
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
	);
}
