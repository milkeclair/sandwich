export function Reception() {
	return (
		<>
			<button type="button" id="setup" hidden>
				共有の準備
			</button>
			<article hidden id="receive">
				<div>
					<h2>この端末への接続</h2>
				</div>
				<button type="button" id="host">
					受信を開始
				</button>
			</article>
		</>
	);
}
