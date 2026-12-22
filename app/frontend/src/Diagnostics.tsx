import { useState, useSyncExternalStore } from "react";
import { copyText } from "./clipboard";
import { available as hasSamples } from "./samples/available";
import { clear as clearSamples } from "./samples/clear";
import { subscribe as observeSamples } from "./samples/subscribe";
import { text as samples } from "./samples/text";

const entryLimit = 200;
const messageLimit = 160;
const revokeDelayMs = 1000;

type Result = "saved" | "cancelled" | "failed";
declare global {
	interface Window {
		saveReply?: (result: Result) => void;
	}
}

type Bridge = { postMessage: (message: string) => void };
let output: Bridge | undefined;
let viewing = () => false;

export function logExport(bridge?: Bridge, active = () => false) {
	viewing = active;
	output = bridge;
}

type Entry = { level: "情報" | "エラー"; text: string };
let enabled = false;
export function recording() {
	return enabled;
}
let entries: Entry[] = [];
const observers = new Set<() => void>();
function subscribe(fn: () => void) {
	observers.add(fn);

	return () => {
		observers.delete(fn);
	};
}

function update(next: Entry[]) {
	entries = next;

	for (const fn of observers) {
		fn();
	}
}

export function record(message: string, severity?: Entry["level"]) {
	if (!enabled) {
		return;
	}

	const level =
		severity ??
		(/失敗|できません|タイムアウト|権限|途切れ|拒否/.test(message)
			? "エラー"
			: "情報");
	const text =
		new Date().toLocaleTimeString() + " " + message.slice(0, messageLimit);
	update([...entries.slice(1 - entryLimit), { level, text }]);
}

export function Diagnostics({ className }: { className: string }) {
	const available = useSyncExternalStore(observeSamples, hasSamples);
	const items = useSyncExternalStore(subscribe, () => entries);
	const [level, filter] = useState("");
	const [query, search] = useState("");
	const [busy, setBusy] = useState(false);

	const [notice, report] = useState("");
	const text = items
		.filter(
			(row) => (!level || row.level === level) && row.text.includes(query),
		)
		.map((row) => row.level + " " + row.text)
		.join("\n");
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

	function save(metrics: boolean) {
		const content = metrics ? samples() : text;

		if (viewing()) {
			report("接続を維持するため、切断後に保存してください");

			return;
		}

		report("");

		if (output) {
			setBusy(true);
			window.saveReply = (result) => {
				delete window.saveReply;
				setBusy(false);

				if (result === "saved") {
					report("保存しました");
				} else if (result === "failed") {
					report("保存できません");
				}
			};
			try {
				output.postMessage(
					(metrics ? "sandwich:metrics:" : "sandwich:save:") + content,
				);
			} catch {
				window.saveReply?.("failed");
			}

			return;
		}

		const link = document.createElement("a");
		link.href = URL.createObjectURL(
			new Blob([content], { type: "text/plain" }),
		);
		link.download = metrics ? "sandwich.jsonl" : "sandwich.log";
		link.click();
		setTimeout(() => URL.revokeObjectURL(link.href), revokeDelayMs);
	}

	return (
		<details className={className}>
			<summary>診断ログ</summary>
			<section>
				<label>
					<input
						type="checkbox"
						defaultChecked={enabled}
						onChange={(e) => {
							enabled = e.target.checked;
						}}
					/>
					この起動中に記録
				</label>
				<select aria-label="レベル" onChange={(e) => filter(e.target.value)}>
					<option value="">すべて</option>
					<option>エラー</option>
					<option>情報</option>
				</select>
				<input
					placeholder="ログを検索"
					onChange={(e) => search(e.target.value)}
				/>
				<button type="button" disabled={!text || busy} onClick={copy}>
					コピー
				</button>
				<button
					type="button"
					disabled={!text || busy}
					onClick={() => save(false)}
				>
					保存
				</button>
				{available && (
					<button type="button" disabled={busy} onClick={() => save(true)}>
						性能ログを保存
					</button>
				)}
				<button
					type="button"
					disabled={busy}
					onClick={() => {
						clearSamples();
						update([]);
						report("");
					}}
				>
					クリア
				</button>
				<small aria-live="polite">{notice}</small>
			</section>
			<pre>{text}</pre>
		</details>
	);
}
