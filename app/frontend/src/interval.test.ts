import { expect, it } from "vitest";
import { createMetrics } from "./performance";

const retransmissions = 3;
const targetBps = 2500000;
const video = {
	type: "inbound-rtp",
	id: "R01",
	trackIdentifier: "screen",
	packetsReceived: 100,
	packetsLost: 25,
	retransmittedPacketsReceived: 6,
};
function reports(...entries: Record<string, unknown>[]) {
	return {
		getStats: async () =>
			new Map(entries.map((entry) => [String(entry.id), entry])),
	};
}

async function measured() {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	await metrics.read(reports(video));

	return metrics;
}

it("初回は過去の損失を区間の損失に含めない", async () => {
	expect((await measured()).sample?.packetLossPct).toBeUndefined();
});
it("前回以降に受信した98個と失った2個から損失率を計算する", async () => {
	const metrics = await measured();
	await metrics.read(
		reports({ ...video, packetsReceived: 198, packetsLost: 27 }),
	);
	expect(metrics.sample?.packetLossPct).toBe(2);
});
it("再送で受信した数は前回からの増分を記録する", async () => {
	const metrics = await measured();
	await metrics.read(reports({ ...video, retransmittedPacketsReceived: 9 }));
	expect(metrics.sample?.retransmitted).toBe(retransmissions);
});
it("遅れて届いたパケットで累積損失が減った場合は未取得にする", async () => {
	const metrics = await measured();
	await metrics.read(
		reports({ ...video, packetsLost: 24, packetsReceived: 110 }),
	);
	expect(metrics.sample?.packetLossPct).toBeUndefined();
});
it("新しい通信では以前のカウンターと比較しない", async () => {
	const metrics = await measured();
	await metrics.read(reports({ ...video, id: "R02", packetsReceived: 110 }));
	expect(metrics.sample?.packetLossPct).toBeUndefined();
});
it("欠測を挟んだ転送量を1区間の値として扱わない", async () => {
	const metrics = await measured();
	await metrics.read(reports());
	await metrics.read(reports({ ...video, packetsReceived: 110 }));
	expect(metrics.sample?.packetLossPct).toBeUndefined();
});
it("パケットが来ない区間を損失ゼロと表示しない", async () => {
	const metrics = await measured();
	await metrics.read(reports(video));
	expect(metrics.sample?.packetLossPct).toBeUndefined();
});
it("通信統計の読み取り失敗後に前のサンプルを返さない", async () => {
	const metrics = await measured();
	await metrics
		.read({
			getStats: async () => {
				throw Error();
			},
		})
		.catch(() => {});
	expect(metrics.sample).toBeUndefined();
});

it("受信側のログ項目をホスト側の送信値で上書きしない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = {
		hostFrames: 20,
		captureUsMean: 1200,
		drawn: 12,
		ip: 12345,
		writeUsMean: -1,
	};
	await metrics.read(reports());
	expect(metrics.sample).toMatchObject({
		drawn: 0,
		hostFrames: 20,
		captureUsMean: 1200,
	});
	expect(metrics.sample).not.toHaveProperty("ip");
	expect(metrics.sample).not.toHaveProperty("writeUsMean");
});
it("映像情報が届かなかった区間に前の集計を再掲しない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = { hostFrames: 30 };
	await metrics.read(reports());
	await metrics.read(reports());
	expect(metrics.sample?.hostFrames).toBeUndefined();
});
it("ホストの目標帯域を実際の受信量と分けて記録する", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = { hostFrames: 30, targetBps };
	await metrics.read(reports());
	expect(metrics.sample?.targetBps).toBe(targetBps);
});

it("統計取得を待つ間に描画したフレームを次の区間だけで数える", async () => {
	const metrics = createMetrics("VP9");
	const pending = metrics.read(reports());
	metrics.counters.frames++;
	await pending;
	expect(metrics.sample?.drawn).toBe(0);
	await metrics.read(reports());
	expect(metrics.sample?.drawn).toBe(1);
});

it("取得に失敗した区間をまたいで損失率を計算しない", async () => {
	const metrics = await measured();
	const failure = Error("統計の取得失敗");
	await expect(
		metrics.read({
			getStats: async () => {
				throw failure;
			},
		}),
	).rejects.toBe(failure);
	await metrics.read(
		reports({ ...video, packetsReceived: 198, packetsLost: 27 }),
	);
	expect(metrics.sample?.packetLossPct).toBeUndefined();
});

it("受信した映像と受信側で破棄した映像を区間ごとの枚数で記録する", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	await metrics.read(
		reports({ ...video, framesReceived: 100, framesDropped: 8 }),
	);
	await metrics.read(
		reports({ ...video, framesReceived: 127, framesDropped: 10 }),
	);
	expect(metrics.sample).toMatchObject({
		framesReceived: 27,
		framesDropped: 2,
	});
});

it("受信枚数が変わらない区間にはゼロを記録する", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	const stream = reports({ ...video, framesReceived: 100 });
	await metrics.read(stream);
	await metrics.read(stream);
	expect(metrics.sample?.framesReceived).toBe(0);
});

it("破棄枚数のカウンターが戻った区間は欠測にする", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	await metrics.read(reports({ ...video, framesDropped: 8 }));
	await metrics.read(reports({ ...video, framesDropped: 1 }));
	expect(metrics.sample?.framesDropped).toBeUndefined();
});

it("受信統計がパケットだけの場合はフレーム数を推定しない", async () => {
	const metrics = await measured();
	await metrics.read(reports({ ...video, packetsReceived: 180 }));
	expect(metrics.sample?.framesReceived).toBeUndefined();
});

it("映像の切り替え直後は直前の受信枚数との差を記録しない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	await metrics.read(reports({ ...video, framesReceived: 100 }));
	await metrics.read(reports({ ...video, id: "R02", framesReceived: 180 }));
	expect(metrics.sample?.framesReceived).toBeUndefined();
});

it("破棄枚数の欠測を挟んだ区間をまとめて数えない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";
	await metrics.read(reports({ ...video, framesDropped: 8 }));
	await metrics.read(reports(video));
	await metrics.read(reports({ ...video, framesDropped: 16 }));
	expect(metrics.sample?.framesDropped).toBeUndefined();
});
