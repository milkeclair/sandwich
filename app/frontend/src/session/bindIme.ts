import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { query } from "./query";
import { viewerFocused } from "./viewerFocused";

export function bindIme(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
		macCursor,
	}: Pick<Services, "video" | "transmit" | "macCursor">,
) {
	function send(code: string) {
		transmit("key", { code, down: true });
		transmit("key", { code, down: false });
	}

	if (macCursor) {
		bindSource(connection, { video, send });
	}

	function press(code: string) {
		return (event: MouseEvent) => {
			const session = connection.current;

			if (
				!event.isTrusted ||
				!session?.enabled ||
				session.touchOnly ||
				session.role !== "viewer" ||
				session.consent ||
				video.hidden
			) {
				return;
			}

			query("#tools").open = false;
			video.focus({ preventScroll: true });
			send(code);
		};
	}
	query("#imeOn").onclick = press("IMEOn");
	query("#imeOff").onclick = press("IMEOff");
}

function bindSource(
	connection: Pick<Connection, "current">,
	{ video, send }: { video: HTMLCanvasElement; send: (code: string) => void },
) {
	const pending: { resume?: () => void } = {};
	const recent = { code: "", at: 0 };
	window.addEventListener("focus", () => {
		const restore = pending.resume;
		delete pending.resume;
		restore?.();
	});
	video.addEventListener("blur", () => {
		delete pending.resume;
	});
	window.sandwichIme = (code) => {
		delete pending.resume;
		const session = connection.current;

		if (
			!session?.enabled ||
			session.touchOnly ||
			session.consent ||
			video.hidden
		) {
			return;
		}

		// 入力メニューを閉じたときだけ、同じ映像に最後の選択を反映する。
		if (!document.hasFocus() && document.activeElement === video) {
			const generation = session.generation;
			pending.resume = () => {
				if (
					session === connection.current &&
					session.generation === generation &&
					viewerFocused(connection, video)
				) {
					window.sandwichIme?.(code);
				}
			};

			return;
		}

		if (!viewerFocused(connection, video)) {
			return;
		}

		const now = performance.now();
		const duplicateMs = 250;

		if (recent.code === code && now - recent.at < duplicateMs) {
			return;
		}

		recent.code = code;
		recent.at = now;
		send(code);
	};
}
