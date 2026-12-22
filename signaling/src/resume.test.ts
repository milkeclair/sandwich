const forbidden = 403;

/// <reference types="@cloudflare/vitest-plugin/types" />
import { runDurableObjectAlarm, runInDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";
import { receiver } from "./resume.test-helper";

function closed(ws: WebSocket) {
	return new Promise<string>((resolve) => {
		ws.addEventListener("close", (event) => resolve(event.reason), {
			once: true,
		});
	});
}

it("未登録の端末は自分を登録できない", async () => {
	const host = await receiver("");
	expect((await host.connect(await host.proof())).status).toBe(forbidden);
});

it("操作専用の端末には受付枠を渡さない", async () => {
	const host = await receiver("enroll");
	expect((await host.connect(await host.proof())).status).toBe(forbidden);
});

it("許可対象から外れた所有者には受付枠を渡さない", async () => {
	const host = await receiver("enroll-host", "removed@example.com");
	expect((await host.connect(await host.proof())).status).toBe(forbidden);
});

it("別の端末IDを署名した要求は正規の受付を妨げない", async () => {
	const host = await receiver();
	const denied = await host.connect(await host.proof("ABCD-EFGH-JKMN"));

	if (denied.status !== forbidden) {
		throw Error("不正な要求を拒否できない");
	}

	const { webSocket: ws } = await host.connect(await host.proof());

	if (!ws) {
		throw Error("再開できない");
	}

	try {
		const { ready } = await host.confirm(ws);
		expect(JSON.parse(await ready).type).toBe("ready");
	} finally {
		ws.close();
	}
});

it("使用済みの署名は受付枠の確認前に拒否する", async () => {
	const host = await receiver();
	const headers = await host.proof();
	const { webSocket: ws } = await host.connect(headers);

	if (!ws) {
		throw Error();
	}

	ws.accept();
	try {
		expect((await host.connect(headers)).status).toBe(forbidden);
	} finally {
		ws.close();
	}
});

it("期限を過ぎた要求は未使用でも拒否する", async () => {
	const host = await receiver();
	const headers = await host.proof();
	await runInDurableObject(host.registry, (_room, ctx) => {
		ctx.storage.sql.exec("UPDATE challenges SET issued=issued-30000");
	});
	expect((await host.connect(headers)).status).toBe(forbidden);
});

it("受信登録を解除し再登録しても変更前の署名は無効", async () => {
	const host = await receiver();
	const headers = await host.proof();
	await host.change("viewer");
	await host.change("host");
	expect((await host.connect(headers)).status).toBe(forbidden);
});

it("再開の認証後でも受付確定前に解除されれば拒否する", async () => {
	const host = await receiver();
	const { webSocket: ws } = await host.connect(await host.proof());

	if (!ws) {
		throw Error();
	}

	const reason = closed(ws);
	await host.change("viewer");
	await host.confirm(ws);
	expect(await reason).toBe("revoked");
});

it("受信登録を解除すると待機中の受付も終了する", async () => {
	const host = await receiver();
	const { webSocket: ws } = await host.connect(await host.proof());

	if (!ws) {
		throw Error();
	}

	const { ready } = await host.confirm(ws);
	await ready;
	const reason = closed(ws);
	await host.change("viewer");
	await runDurableObjectAlarm(host.room);
	expect(await reason).toBe("revoked");
});

it("再開用の証明だけで操作側の接続は開始できない", async () => {
	const host = await receiver();
	const response = await exports.default.fetch(
		host.origin + "/v2/viewer/" + host.id,
		{
			headers: await host.proof(),
		},
	);
	expect(response.status).toBe(forbidden);
});

it("端末登録を削除した後は発行済みの要求でも再開できない", async () => {
	const host = await receiver();
	const headers = await host.proof();
	const admin = await receiver("enroll");
	const entry = (await admin.manage("list")).find(
		(device) => device.key === host.key,
	);

	if (!entry) {
		throw Error();
	}

	await admin.manage(entry.key + "." + entry.generation);
	expect((await host.connect(headers)).status).toBe(forbidden);
});

it("別の仲介先に対する署名を拒否する", async () => {
	const host = await receiver();
	const origin = "https://other.example";
	const response = await exports.default.fetch(origin + "/v2/resume", {
		headers: { ...(await host.proof()), Origin: origin },
	});
	expect(response.status).toBe(forbidden);
});

it("未認証の要求は上限に達すると新たに記録しない", async () => {
	const host = await receiver();
	const isolated = exports.Room.getByName(crypto.randomUUID());
	await isolated.active(host.key, "missing");
	await runInDurableObject(isolated, (_room, ctx) => {
		ctx.storage.sql.exec(
			`WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<256)
       INSERT INTO challenges SELECT n,'',? FROM seq`,
			Date.now(),
		);
	});
	expect(await isolated.issue(host.key)).toBeNull();
});

it("再開の署名では端末一覧を取得できない", async () => {
	const host = await receiver();
	const response = await exports.default.fetch(
		host.origin + "/v2/devices/challenge",
		{
			method: "POST",
			headers: await host.proof(),
		},
	);
	expect(response.status).toBe(forbidden);
});

it("配備後の確認は受付枠を作らず入口の識別情報だけを返す", async () => {
	const response = await exports.default.fetch(
		"https://sandwich.example/v2/resume",
	);
	expect(response.headers.get("Sandwich-Resume")).toBe("v1");
});

it("末尾にスラッシュを追加した経路は本人確認の対象に残す", async () => {
	const response = await exports.default.fetch(
		"https://sandwich.example/v2/resume/",
	);
	expect(response.status).toBe(forbidden);
});
