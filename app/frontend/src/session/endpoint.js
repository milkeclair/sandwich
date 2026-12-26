import { bindNickname } from "./bindNickname";
import { query } from "./query";
import { statusText } from "./status";

function reply(connection, { home, endpoint, form, clear, reload }) {
	return (url, saved) => {
		if (saved === null) {
			if (!form.isSaving) {
				endpoint.value = url;
			}

			return;
		}

		if (!form.isSaving) {
			return;
		}

		form.isSaving = false;
		home.inert = false;

		if (!saved) {
			return statusText(
				"保存できません。通信を終了し、HTTPSのホスト名を確認してください。",
			);
		}

		clear();
		void reload();

		connection.cancelled = undefined;
		query("#enroll").hidden = true;
		query("#verifyHost").hidden = true;
		endpoint.value = url;
		query("#code").value = "";
		query("#self").textContent = "";

		statusText("仲介先を保存しました。");
	};
}

export function bindEndpoint(connection, { home, bridge, clear, request }) {
	const reload = bindNickname(request);

	if (bridge) {
		void reload();
	}

	const settings = query("#settings");
	const endpoint = query("#endpoint");
	const form = { isSaving: false };
	settings.ontoggle = () => {
		if (settings.open && !form.isSaving) {
			bridge?.postMessage("sandwich:endpoint");
		}
	};
	query("#saveEndpoint").onclick = (event) => {
		if (
			!event.isTrusted ||
			connection.current ||
			connection.opening ||
			connection.pendingRetry ||
			home.inert ||
			!bridge
		) {
			return;
		}

		form.isSaving = true;
		home.inert = true;
		bridge.postMessage(`sandwich:endpoint:${endpoint.value.trim()}`);
	};

	window.endpointReply = reply(connection, {
		home,
		endpoint,
		form,
		clear,
		reload,
	});
}
