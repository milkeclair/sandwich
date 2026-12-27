// @vitest-environment happy-dom
import { expect, it } from "vitest";
import { open } from "./tests/panel";

const id = "11111111-2222-4333-8444-555555555555";

it("表示後のWayVNCから通常共有への移行を要求する", async () => {
	const {
		receive,
		show,
		host: { retry, current },
	} = open(id);
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	receive({ id, kind: "end", reason: "handoff" });
	expect(retry).toHaveBeenCalledWith(current);
});

it("本人確認に失敗したときは再接続しない", () => {
	const {
		receive,
		host: { retry },
	} = open(id);
	receive({ id, kind: "start", protocol: "vnc" });
	receive({ id, kind: "end", reason: "login" });
	expect(retry).not.toHaveBeenCalled();
});

it("手動で閉じた後に届いた終了通知から再接続しない", async () => {
	const {
		receive,
		show,
		host: { retry, current },
	} = open(id);
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	current.peer?.close();
	receive({ id, kind: "end", reason: "handoff" });
	expect(retry).not.toHaveBeenCalled();
});
