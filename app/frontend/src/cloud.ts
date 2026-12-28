import { offerWorker } from "./offerWorker";

type Result = {
	pending: boolean;
	message: string;
	url?: string;
	client?: string;
};

declare global {
	interface Window {
		workerReply?: (offer: {
			origin: string;
			current: string;
			next: string;
			joint: boolean;
		}) => void;
		cloudReply?: (reply: Result) => void;
	}
}

function control<T extends HTMLElement>(id: string) {
	const field = document.querySelector<T>(`#${id}`);

	if (!field) {
		throw Error(id);
	}

	return field;
}

function send(action: string, fields: Record<string, string> = {}) {
	const bridge =
		window.chrome?.webview ?? window.webkit?.messageHandlers?.external;
	bridge?.postMessage(
		`sandwich:CLOUD_NONCE:cloud:${JSON.stringify({ action, ...fields })}`,
	);
}

function busy(isPending: boolean) {
	control<HTMLFieldSetElement>("cloudFields").disabled = isPending;
	control<HTMLButtonElement>("runCloud").disabled = isPending;
	control<HTMLButtonElement>("verifyCloud").disabled = isPending;
	control("closeCloud").textContent = isPending ? "中止" : "閉じる";
}

function launch(event: MouseEvent) {
	if (
		!event.isTrusted ||
		!(event.target instanceof HTMLElement) ||
		event.target.id !== "openCloud"
	) {
		return;
	}

	openDialog(control<HTMLInputElement>("endpoint").value);
}

function openDialog(url: string) {
	control("cloudTitle").textContent = "仲介サーバー";
	const action = control<HTMLSelectElement>("cloudAction");
	const domain = control<HTMLInputElement>("cloudDomain");

	domain.value = url.replace(/^https:\/\//, "").replace(/\/$/, "");
	action.value = domain.value ? "update" : "create";
	control("cloudForm").dispatchEvent(new Event("input"));
	control("cloudRegistration").hidden = true;
	control("editClient").hidden = true;
	busy(true);
	control<HTMLDialogElement>("cloud").showModal();
	send("load");
}

function showResult(reply: Result) {
	const use = control<HTMLButtonElement>("useCloud");
	busy(reply.pending);
	control("cloudMessage").textContent = reply.message;
	use.hidden = !reply.url;
	control<HTMLButtonElement>("runCloud").hidden = !!reply.url;
	use.value = reply.url ?? "";

	if (reply.client !== undefined) {
		control<HTMLDetailsElement>("cloudGuide").open = false;
		control("cloudRegistration").hidden = !!reply.client;
		control("editClient").hidden = !reply.client;
		control<HTMLInputElement>("cloudClient").value = reply.client;
	}
}

function bindForm() {
	const form = control<HTMLFormElement>("cloudForm");
	const fields = control<HTMLFieldSetElement>("cloudFields");
	const client = control<HTMLInputElement>("cloudClient");
	const domain = control<HTMLInputElement>("cloudDomain");
	const action = control<HTMLSelectElement>("cloudAction");

	const run = control<HTMLButtonElement>("runCloud");
	const verify = control<HTMLButtonElement>("verifyCloud");
	const use = control<HTMLButtonElement>("useCloud");
	const message = control("cloudMessage");
	const emails = control<HTMLInputElement>("cloudEmails");
	form.oninput = () => {
		emails.disabled = action.value === "update";
		control("emailLabel").hidden = emails.disabled;
		use.hidden = true;
		run.hidden = false;
		message.textContent = "";
		run.textContent =
			action.value === "update" ? "認可して更新" : "認可して構築";
	};
	form.onsubmit = (event) => {
		event.preventDefault();

		if (!event.isTrusted || fields.disabled) {
			return;
		}

		busy(true);
		send(action.value, {
			domain: domain.value.trim(),
			client: client.value.trim(),
			emails: emails.disabled ? "" : emails.value,
		});
	};
	verify.onclick = (event) => {
		if (event.isTrusted && domain.reportValidity()) {
			busy(true);
			send("verify", { domain: domain.value.trim() });
		}
	};
}

const revisionIntervalMs = 21_600_000;
function scheduleWorker() {
	if (document.getElementById("workerUpdate")) {
		setInterval(() => send("revision"), revisionIntervalMs);
	}
}

export function bindCloud() {
	const dialog = control<HTMLDialogElement>("cloud");
	const use = control<HTMLButtonElement>("useCloud");
	const close = control<HTMLButtonElement>("closeCloud");
	const fields = control<HTMLFieldSetElement>("cloudFields");
	bindForm();
	window.cloudReply = showResult;
	window.workerReply = ({ origin, current, next, joint }) => {
		const button = control<HTMLButtonElement>("workerUpdate");
		button.hidden = !origin;
		button.textContent = `仲介サーバーを更新 ${current} → ${next}`;

		if (joint && origin) {
			offerWorker(dialog, {
				title: button.textContent,
				open: () => openDialog(origin),
			});
		}

		button.onclick = (event) => {
			if (event.isTrusted && origin) {
				openDialog(origin);
			}
		};
	};
	document.addEventListener("click", launch);
	window.addEventListener("load", scheduleWorker, { once: true });
	control("editClient").onclick = (event) => {
		if (!event.isTrusted) {
			return;
		}

		control("cloudRegistration").hidden = false;
		control("editClient").hidden = true;
		control<HTMLInputElement>("cloudClient").select();
	};
	control("registerCloud").onclick = (event) => {
		if (event.isTrusted) {
			send("register");
		}
	};
	use.onclick = (event) => {
		if (!event.isTrusted || use.hidden || !use.value) {
			return;
		}

		const field = control<HTMLInputElement>("endpoint");
		field.value = use.value;
		dialog.close();
		field.focus();
	};
	close.onclick = () => dialog.close();
	dialog.onclose = () => {
		if (fields.disabled) {
			send("cancel");
		}

		send("dismiss");
	};
}
