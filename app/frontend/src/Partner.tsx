export function Partner() {
	return (
		<section hidden id="partner">
			<span id="remote"></span>
			<small id="textSync" hidden>
				テキスト同期中
			</small>
			<button type="button" id="revoke">
				切断して登録解除
			</button>
		</section>
	);
}
