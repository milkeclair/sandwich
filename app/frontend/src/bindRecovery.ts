import type { DeviceReply } from "./deviceReply";
import type { devices } from "./devices";

type Request = ReturnType<typeof devices>;
function controls() {
	const open = document.querySelector<HTMLButtonElement>("#grants");
	const dialog = document.querySelector<HTMLDialogElement>("#recovery");
	const scope = document.querySelector("#recoveryScope");
	const notice = document.querySelector<HTMLElement>("#recoveryNotice");

	const list = document.querySelector("#candidates");
	const status = document.querySelector("#grantStatus");

	const cancel = document.querySelector<HTMLButtonElement>("#dismiss");
	const save = document.querySelector<HTMLButtonElement>("#saveGrants");

	if (
		!open ||
		!scope ||
		!notice ||
		!dialog ||
		!list ||
		!status ||
		!cancel ||
		!save
	) {
		return;
	}

	return {
		details: { scope, notice },
		dialog,
		list,
		status,
		buttons: { open, cancel, save },
	};
}
type Controls = NonNullable<ReturnType<typeof controls>>;
type Selection = {
	request: Request;
	reply: Pick<DeviceReply, "self" | "devices">;
	isCurrent: () => boolean;
};
function select(
	{ list, status, buttons: { save, cancel }, dialog }: Controls,
	{ request, reply, isCurrent }: Selection,
) {
	const choices = reply.devices.map(({ id, key, binding, recovery, name }) => {
		const label = document.createElement("label");
		const box = document.createElement("input");
		box.type = "checkbox";
		box.checked = Boolean(recovery);
		label.append(box, name ? `${name} · ${id}` : id);
		list.append(label);

		return { box, device: { id, key, binding } };
	});
	status.textContent =
		"すべて外して保存すると、復旧の許可をすべて取り消します。";
	save.disabled = false;
	save.onclick = async (click) => {
		if (!click.isTrusted || save.disabled || !isCurrent()) {
			return;
		}

		const selected = choices
			.filter(({ box }) => box.checked)
			.map(({ device }) => device);
		save.disabled = true;
		cancel.disabled = true;
		try {
			await request("recovery-save", {
				device: { self: reply.self, selected },
			});
			dialog.close();
		} catch {
			status.textContent =
				"保存結果を確認できません。閉じてからもう一度開いてください。";
		} finally {
			cancel.disabled = false;
		}
	};
}

function prepare({
	details: { notice },
	list,
	buttons: { save },
	status,
	dialog,
}: Controls) {
	notice.hidden = true;
	notice.textContent = "";
	list.replaceChildren();
	save.disabled = true;
	save.onclick = null;
	status.textContent = "登録を確認しています…";
	dialog.open = true;
	dialog.scrollIntoView?.({ block: "nearest" });
	dialog.querySelector("button")?.focus();
}

function bindList(form: Controls, request: Request) {
	const {
		buttons: { open },
		dialog,
		details: { notice },
		status,
	} = form;
	const revision = { current: 0 };
	open.onclick = async () => {
		if (dialog.open) {
			dialog.scrollIntoView?.({ block: "nearest" });

			return;
		}

		const current = ++revision.current;
		const isCurrent = () => dialog.open && revision.current === current;
		prepare(form);
		try {
			const reply = await request("recovery-list");

			if (!isCurrent()) {
				return;
			}

			if ("notice" in reply && reply.notice) {
				notice.textContent = reply.notice;
				notice.hidden = false;
			}

			if (!reply.devices?.length) {
				status.textContent =
					"登録済み端末で自動許可にした端末が候補になります。";

				return;
			}

			select(form, { request, reply, isCurrent });
		} catch {
			if (isCurrent()) {
				status.textContent =
					"このPCで端末登録を済ませ、受信を停止してから開いてください。";
			}
		}
	};
}

export function bindRecovery(
	request: ReturnType<typeof devices>,
	platform: "windows" | "linux",
) {
	const form = controls();

	if (!form) {
		return;
	}

	const {
		details: { scope },
		buttons: { open, cancel },
		dialog,
	} = form;
	scope.textContent =
		platform === "linux"
			? "ログイン画面と端末登録の所有者が異なる場合は復旧できません。対応する構成では接続時にWayVNCで認証します。"
			: "復旧にはWindows起動時の受付設定が別途必要です。接続時にWindowsで認証します。";

	open.hidden = false;
	cancel.onclick = () => {
		dialog.close();
		open.focus();
	};
	dialog.onkeydown = (event) => {
		if (event.key === "Escape" && !cancel.disabled) {
			dialog.close();
			open.focus();
		}
	};
	dialog.oncancel = (event) => {
		if (cancel.disabled) {
			event.preventDefault();
		}
	};

	bindList(form, request);
}
