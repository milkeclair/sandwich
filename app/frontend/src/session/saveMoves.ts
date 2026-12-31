import { hostSample } from "../hostSample";
import { journal } from "../journal";
import { append } from "../samples/append";

export function saveMoves(raw?: string) {
	if (!journal.isEnabled || !raw) {
		return;
	}

	try {
		const sample = hostSample(JSON.parse(raw));

		if (sample.moveReceived === undefined) {
			return;
		}

		const moves = Object.entries(sample).filter(([name]) =>
			name.startsWith("move"),
		);
		append(Object.fromEntries(moves));
		const counts = [
			sample.moveReceived,
			sample.moveGate,
			sample.moveMatched,
			sample.moveMismatch,
			sample.moveFailed,
		]
			.map((value) => value ?? 0)
			.join("/");
		const message = `マウス累計 受信/入力/位置一致/位置不一致/失敗 ${counts}`;

		if (message !== journal.motion) {
			journal.motion = message;

			for (const notify of journal.observers) {
				notify();
			}
		}
	} catch {
		// 診断情報の不備で共有を切断しない。
	}
}
