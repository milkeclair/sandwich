export function Settings() {
	return (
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
			{!window.sandwichAndroid && (
				<button type="button" id="openCloud">
					仲介サーバーを構築・更新
				</button>
			)}
		</details>
	);
}
