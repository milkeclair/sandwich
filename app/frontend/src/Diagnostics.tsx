import { useState, useSyncExternalStore } from "react";
import { copyText } from "./copyText";
import { journal } from "./journal";
import { replies } from "./replies";
import { available as hasSamples } from "./samples/available";
import { clear as clearSamples } from "./samples/clear";
import { subscribe as observeSamples } from "./samples/subscribe";
import { text as samples } from "./samples/text";
import { updateLog } from "./updateLog";

const revokeDelayMs = 1000;
function subscribe(fn: () => void) {
	journal.observers.add(fn);

	return () => {
		journal.observers.delete(fn);
	};
}

type Format = "metrics" | "log";
function download(content: string, format: Format) {
	const link = document.createElement("a");
	link.href = URL.createObjectURL(new Blob([content], { type: "text/plain" }));
	link.download = format === "metrics" ? "sandwich.jsonl" : "sandwich.log";
	link.click();
	setTimeout(() => URL.revokeObjectURL(link.href), revokeDelayMs);
}

function useExport(text: string) {
	const [busy, setBusy] = useState(false);

	const [notice, report] = useState("");
	async function copy() {
		report("");
		setBusy(true);
		try {
			await copyText(text);
			report("コピーしました");
		} catch {
			report("コピーできません");
		} finally {
			setBusy(false);
		}
	}

	function save(format: Format) {
		const content = format === "metrics" ? samples() : text;

		if (journal.viewing()) {
			report("接続を維持するため、切断後に保存してください");

			return;
		}

		report("");

		if (journal.output) {
			setBusy(true);
			replies.saveReply = (result) => {
				delete replies.saveReply;
				setBusy(false);

				if (result === "saved") {
					report("保存しました");
				} else if (result === "failed") {
					report("保存できません");
				}
			};
			try {
				journal.output.postMessage(
					(format === "metrics" ? "sandwich:metrics:" : "sandwich:save:") +
						content,
				);
			} catch {
				replies.saveReply?.("failed");
			}

			return;
		}

		download(content, format);
	}

	function clear() {
		clearSamples();
		delete journal.motion;
		updateLog([]);
		report("");
	}

	return { busy, notice, copy, save, clear };
}

function useLog() {
	const items = useSyncExternalStore(subscribe, () => journal.entries);
	const [level, filter] = useState("");
	const [query, search] = useState("");
	const text = items
		.filter(
			(row) => (!level || row.level === level) && row.text.includes(query),
		)
		.map((row) => `${row.level} ${row.text}`)
		.join("\n");

	return { text, filter, search };
}

export function Diagnostics({ className }: { className: string }) {
	const motion = useSyncExternalStore(subscribe, () => journal.motion);
	const available = useSyncExternalStore(observeSamples, hasSamples);

	const { text, filter, search } = useLog();
	const { busy, notice, copy, save, clear } = useExport(text);

	return (
		<details className={className}>
			<summary>診断ログ</summary>
			<section>
				<label>
					<input
						type="checkbox"
						defaultChecked={journal.isEnabled}
						onChange={(event) => {
							journal.isEnabled = event.target.checked;
							journal.recordMoves?.();
						}}
					/>
					この起動中に記録
				</label>
				<select
					aria-label="レベル"
					onChange={(event) => filter(event.target.value)}
				>
					<option value="">すべて</option>
					<option>エラー</option>
					<option>情報</option>
				</select>
				<input
					placeholder="ログを検索"
					onChange={(event) => search(event.target.value)}
				/>
				<button type="button" disabled={!text || busy} onClick={copy}>
					コピー
				</button>
				<button
					type="button"
					disabled={!text || busy}
					onClick={() => save("log")}
				>
					保存
				</button>
				{available && (
					<button type="button" disabled={busy} onClick={() => save("metrics")}>
						性能ログを保存
					</button>
				)}
				<button type="button" disabled={busy} onClick={clear}>
					クリア
				</button>
				<small aria-live="polite">{notice}</small>
			</section>
			{motion && <p>{motion}</p>}
			<pre>{text}</pre>
		</details>
	);
}
