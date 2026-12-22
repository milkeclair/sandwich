import { bindDirectory } from "./directory";
import { query } from "./query";
import { statusText } from "./status";

export function bindDevices(state, { bridge, home, request, connect, finish }) {
	async function change(action, device) {
		home.inert = true;
		try {
			return await request(action, { device });
		} finally {
			home.inert = false;
		}
	}
	let revision = 0;
	const clearDirectory = bindDirectory(state, home, request, () => ++revision);
	async function list() {
		clearDirectory();
		const requested = revision;
		const { self, devices } = await request("list");

		if ((state.current && !state.current.waiting) || requested !== revision) {
			return;
		}

		query("#self").textContent = "この端末 " + self.id;
		const peers = query("#peers");
		peers.replaceChildren();

		if (!devices.length) {
			peers.textContent = "登録済みの端末はありません。";

			return;
		}

		for (const device of devices) {
			const row = document.createElement("article");
			const join = document.createElement("button");
			join.textContent = device.id;
			join.onclick = () => connect("viewer", device.id);
			const label = document.createElement("small");
			label.textContent = device.key;
			const remove = document.createElement("button");
			remove.textContent = "登録解除";
			remove.onclick = async () => {
				if (state.current && !state.current.waiting) {
					return;
				}

				try {
					await change("revoke", device);
					await list();
				} catch {
					statusText("登録を解除できません。");
				}
			};
			const mode = document.createElement("select");
			mode.size = 2;
			mode.setAttribute("aria-label", device.id + " からの遠隔操作");
			mode.add(new Option("毎回確認", "confirm"));
			mode.add(new Option("自動許可", "auto"));
			mode.disabled = !device.binding;

			if (!device.binding) {
				mode.title = "次の接続で9桁のコードを照合してください。";
			}

			mode.value = device.automatic ? "auto" : "confirm";
			mode.onchange = async (e) => {
				if (!e.isTrusted || (state.current && !state.current.waiting)) {
					return;
				}

				mode.disabled = true;
				try {
					await change(mode.value, device);
					device.automatic = mode.value === "auto";
					statusText("承認設定を保存しました。");
				} catch {
					mode.value = device.automatic ? "auto" : "confirm";
					statusText("承認設定を変更できません。");
				} finally {
					mode.disabled = false;
				}
			};
			row.append(join, label, mode, remove);
			peers.append(row);
		}
	}
	query("#devices").onclick = async () => {
		try {
			await list();
			state.deferredCheck?.();

			if (!state.current && !state.opening) {
				statusText("登録情報を読み込みました。");
			}
		} catch {
			if (!state.current && !state.opening) {
				statusText("端末鍵か登録情報を読み込めません。");
			}
		}
	};
	const enroll = query("#enroll");
	enroll.onclick = async (event) => {
		if (
			!event.isTrusted ||
			enroll.hidden ||
			home.inert ||
			state.current ||
			state.opening
		) {
			return;
		}

		const role = state.enrollment;

		if (role !== "host" && role !== "viewer") {
			return;
		}

		state.enrollment = undefined;
		enroll.hidden = true;
		clearDirectory();
		revision++;
		state.cancelled = undefined;
		query("#self").textContent = "";
		try {
			const { self } = await change(role === "host" ? "enroll-host" : "enroll");
			query("#self").textContent = "この端末 " + self.id;
			statusText("この端末を登録しました。");

			if (role === "host") {
				connect("host");
			}
		} catch {
			statusText(
				"登録結果を確認できません。もう一度受信または接続を試してください。",
			);
		}
	};
	query("#logout").onclick = (event) => {
		if (
			!event.isTrusted ||
			state.opening ||
			(state.current && !state.current.waiting)
		) {
			return;
		}

		clearDirectory();
		state.listening = false;

		if (state.current) {
			finish("受信を停止しました。", { pause: true });
		}

		enroll.hidden = true;
		bridge.postMessage("sandwich:logout");
	};
	window.logoutReply = (ok, saved) => {
		if (state.current || state.opening) {
			return;
		}

		const result = ok
			? "アプリからログアウトしました。"
			: "ログイン情報を削除できません。";

		if (saved) {
			statusText(result + "受信を停止しました。");
		} else {
			statusText(
				result +
					"停止設定を保存できず、次回起動時に受信が再開する可能性があります。",
				"エラー",
			);
		}
	};
	const settings = query("#settings");
	const endpoint = query("#endpoint");
	let saving = false;
	settings.ontoggle = () => {
		if (settings.open && !saving) {
			bridge?.postMessage("sandwich:endpoint");
		}
	};
	query("#saveEndpoint").onclick = (event) => {
		if (
			!event.isTrusted ||
			state.current ||
			state.opening ||
			state.pendingRetry ||
			home.inert ||
			!bridge
		) {
			return;
		}

		saving = true;
		home.inert = true;
		bridge.postMessage("sandwich:endpoint:" + endpoint.value.trim());
	};
	window.endpointReply = (url, saved) => {
		if (saved === null) {
			if (!saving) {
				endpoint.value = url;
			}

			return;
		}

		if (!saving) {
			return;
		}

		saving = false;
		home.inert = false;

		if (!saved) {
			return statusText(
				"保存できません。通信を終了し、HTTPSのホスト名を確認してください。",
			);
		}

		clearDirectory();
		revision++;
		state.cancelled = undefined;
		enroll.hidden = true;
		query("#verifyHost").hidden = true;
		endpoint.value = url;
		query("#code").value = "";
		query("#self").textContent = "";
		query("#peers").replaceChildren();
		statusText("仲介先を保存しました。");
	};
	query("#revoke").onclick = revoke;
	query("#forget").onclick = revoke;
	async function revoke() {
		const device = state.current?.device;

		if (!device) {
			return;
		}

		state.listening = false;
		finish("登録を解除中です。");
		try {
			await change("revoke", device);

			if (!state.current) {
				statusText("登録を解除しました。");
			}
		} catch {
			if (!state.current) {
				statusText("登録を解除できません。");
			}
		}
	}
}
