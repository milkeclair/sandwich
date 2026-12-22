// jsdom の click() では、利用者の操作だけを受け付けるハンドラーに到達できない。
export function trustedClick(button: HTMLElement) {
	const handler = button.onclick;

	if (!handler) {
		throw Error("クリック処理が登録されていません");
	}

	return Reflect.apply(handler, button, [{ isTrusted: true }]);
}
