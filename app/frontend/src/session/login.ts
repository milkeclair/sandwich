import type { Session } from "../sessionState";
import type { Bridge, DesktopEvent } from "../sessionTypes";

import { query } from "./query";

export function login(
	session: Pick<Session, "device" | "nonce" | "protocol" | "system">,
	{
		msg,
		bridge,
	}: { msg: Pick<DesktopEvent, "token" | "host">; bridge: Bridge },
) {
	const dialog = query("#desktopLogin");
	const form = query("form");
	const target = query("#desktopTarget");
	const cancel = query("#desktopCancel");
	const domain = query("#desktopDomain");

	const vnc = session.protocol === "vnc";
	query("#desktopTitle").textContent = `${session.system} にサインイン`;

	if (!domain.parentElement || !session.device) {
		throw Error();
	}

	domain.parentElement.hidden = domain.disabled = vnc;
	function close() {
		form.onsubmit = dialog.oncancel = cancel.onclick = null;
		form.reset();
		target.textContent = "";

		if (dialog.open) {
			dialog.close();
		}
	}

	function reply(fields: object) {
		if (!dialog.open) {
			return;
		}

		close();
		bridge.postMessage(
			"sandwich:desktop:login:" +
				JSON.stringify({
					id: session.nonce,
					token: msg.token,
					...fields,
				}),
		);
	}
	form.onsubmit = (event) => {
		event.preventDefault();
		reply({
			user: query("#desktopUser").value,
			domain: vnc ? "" : domain.value,
			password: query("#desktopPassword").value,
		});
	};
	dialog.oncancel = cancel.onclick = (event: Event) => {
		event.preventDefault();
		reply({ cancel: true });
	};
	target.textContent = `${msg.host} · ${session.device.id}`;
	dialog.showModal();
	query("#desktopUser").focus();

	return close;
}
