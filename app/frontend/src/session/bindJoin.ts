import { copyText } from "../copyText";
import type { Connect } from "../sessionActions";

import { parseId } from "./parseId";
import { query } from "./query";
import { statusText } from "./status";
export function bindJoin(connect: Connect) {
	query("#join").onclick = () => {
		const id = parseId(query("#code").value);

		if (!id) {
			return statusText("端末 ID を ABCD-EFGH-JKMN の形式で入力してください。");
		}

		connect("viewer", { id });
	};
	query("#copy").onclick = async () => {
		try {
			await copyText(query("#number").textContent);
			query("#copy").textContent = "コピー済み";
		} catch {
			statusText("表示された端末IDを手動でコピーしてください。");
		}
	};
}
