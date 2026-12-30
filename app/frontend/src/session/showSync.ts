export function showSync(mode: "host" | "sender" | "both") {
	const label = document.querySelector<HTMLElement>("#textSync");

	if (!label) {
		return;
	}

	const names = {
		host: window.sandwichAndroid ? "テキスト受信中" : "テキスト同期中",
		sender: "テキスト送信中",
		both: "テキスト同期中",
	};
	label.textContent = names[mode];
	label.hidden = false;

	return label;
}
