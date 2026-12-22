import { journal } from "./journal";
import { updateLog } from "./updateLog";

const entryLimit = 200;
const messageLimit = 160;
export function record(
	message: string,
	severity?: (typeof journal.entries)[number]["level"],
) {
	if (!journal.isEnabled) {
		return;
	}

	const level =
		severity ??
		(/失敗|できません|タイムアウト|権限|途切れ|拒否/.test(message)
			? "エラー"
			: "情報");
	const text =
		new Date().toLocaleTimeString() + " " + message.slice(0, messageLimit);
	updateLog([...journal.entries.slice(1 - entryLimit), { level, text }]);
}
