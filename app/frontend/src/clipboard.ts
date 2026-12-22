type Bridge = { postMessage: (message: string) => void };

const copyTimeoutMs = 5000;

declare global {
	interface Window {
		copyReply?: (seq: number, success: boolean) => void;
	}
}

let desktop: Bridge | undefined;
let sequence = 0;
const pending = new Map<number, (success: boolean) => void>();

export function clipboard(bridge?: Bridge) {
	desktop = bridge;
	window.copyReply = (seq, success) => pending.get(seq)?.(success);
}

export function copyText(text: string) {
	const bridge = desktop;

	if (!bridge) {
		return navigator.clipboard.writeText(text);
	}

	const seq = ++sequence;

	return new Promise<void>((resolve, reject) => {
		function finish(success: boolean) {
			clearTimeout(timer);
			pending.delete(seq);

			if (success) {
				resolve();
			} else {
				reject(Error());
			}
		}
		const timer = setTimeout(() => finish(false), copyTimeoutMs);
		pending.set(seq, finish);
		try {
			bridge.postMessage("sandwich:copy:" + JSON.stringify({ seq, text }));
		} catch {
			finish(false);
		}
	});
}
