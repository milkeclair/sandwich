export function Header() {
	return (
		<header>
			<h1>🥪 sandwich</h1>
			<button type="button" id="updates" hidden>
				更新を確認
			</button>
			<button type="button" id="workerUpdate" hidden>
				仲介サーバーを更新
			</button>
			<button type="button" id="minimise" hidden>
				最小化
			</button>
			<section id="updateResult" hidden>
				<small id="updateNotice" aria-live="polite" />
				<button id="installUpdate" type="button" hidden>
					更新する
				</button>
			</section>
		</header>
	);
}
