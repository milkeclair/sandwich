import { requests } from "./copyRequests";

const copyTimeoutMs = 5000;

export function copyText(text: string) {
	const bridge = requests.desktop;

	if (!bridge) {
		return navigator.clipboard.writeText(text);
	}

	const seq = ++requests.sequence;

	return new Promise<void>((resolve, reject) => {
		function finish(isSuccessful: boolean) {
			clearTimeout(timer);
			requests.pending.delete(seq);

			if (isSuccessful) {
				resolve();
			} else {
				reject(Error());
			}
		}
		const timer = setTimeout(() => finish(false), copyTimeoutMs);
		requests.pending.set(seq, finish);
		try {
			bridge.postMessage("sandwich:copy:" + JSON.stringify({ seq, text }));
		} catch {
			finish(false);
		}
	});
}
