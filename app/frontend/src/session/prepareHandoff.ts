import type { Services } from "../sessionActions";
import type { Resume } from "../sessionTypes";

export async function prepareHandoff(
	handoff: Resume & { wait?: boolean },
	{
		bridge,
		connect,
		request,
	}: Pick<Services, "bridge" | "connect" | "request">,
) {
	const { device } = handoff;
	const start = () => connect("viewer", { id: device.id, resume: handoff });

	if (!handoff.wait) {
		return start();
	}

	try {
		const { known } = await request("known", { device });

		if (known) {
			window.startSandwichHandoff = () => {
				delete window.startSandwichHandoff;
				void start();
			};
			bridge?.postMessage("sandwich:handoff:prepared");

			return;
		}
	} catch {
		// 既存の復旧画面は、準備用ウィンドウだけが失敗しても継続する。
	}

	bridge?.postMessage("sandwich:handoff:ended");
}
