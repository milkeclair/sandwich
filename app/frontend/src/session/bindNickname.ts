import type { Services } from "../sessionActions";

import { query } from "./query";

export function bindNickname(request: Services["request"]) {
	const input = query("#nickname");
	const notice = query("#nameError");
	const form = { revision: 0 };

	async function load() {
		const revision = ++form.revision;
		input.value = "";
		notice.hidden = true;

		try {
			const reply = await request("nickname");

			if (form.revision === revision) {
				input.value = reply.nickname ?? "";
			}
		} catch {
			if (form.revision === revision) {
				notice.textContent = "端末名を読み込めませんでした。";
				notice.hidden = false;
			}
		}
	}

	async function save() {
		const revision = ++form.revision;
		const nickname = input.value.trim();
		notice.hidden = true;

		try {
			await request("nickname", { nickname });
		} catch {
			if (form.revision === revision) {
				notice.textContent = "端末名を保存できませんでした。";
				notice.hidden = false;
			}
		}
	}

	input.oninput = (event) => {
		if (event.isComposing) {
			form.revision++;
		} else {
			void save();
		}
	};
	input.addEventListener("compositionend", save);

	return load;
}
