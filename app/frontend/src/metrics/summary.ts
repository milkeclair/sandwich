const encoders = ["VP9 (libvpx)", "AV1 (NVENC)", "AV1 (MediaCodec)"];
const mega = 1_000_000;
const microseconds = 1000;

function format(value: number | undefined, unit: string) {
	return value === undefined || !Number.isFinite(value)
		? "未取得"
		: value.toFixed(1) + unit;
}

function sending(total?: number, wait?: number) {
	const label = `送出 ${format(Number(total) / microseconds, " ms")}`;

	if (total === undefined || wait === undefined || wait > total) {
		return label;
	}

	return `${label}（うち待機 ${format(wait / microseconds, " ms")}）`;
}

function details(sample: Record<string, number | undefined>) {
	const result = [
		`取得 p95 ${format(Number(sample.captureUsP95) / microseconds, " ms")}`,
		`圧縮 p95 ${format(Number(sample.compressUsP95) / microseconds, " ms")}`,
		`先行取得 ${format(sample.hostOverlaps, " 枚")}`,
		`取得見送り ${format(sample.hostBuffered, " 回")}`,
		`帯域推定 ${format(Number(sample.estimatedBps) / mega, " Mbps")}`,
	];

	if (sample.av1Encoder !== undefined) {
		result.push(encoders[sample.av1Encoder] ?? "未取得");
	}

	return result;
}

interface Display {
	codec: string;
	lost?: number;
}

function decoder(value: number | undefined) {
	if (value === undefined) {
		return "未取得";
	}

	return value === 1 ? "はい" : "いいえ";
}

function movement(sample: Record<string, number | undefined>) {
	const counts = [
		sample.moveWindow,
		sample.moveSeen,
		sample.moveSent,
		sample.moveReceived,
		sample.moveGate,
	]
		.map((value) => value ?? "—")
		.join("/");
	const matched = sample.moveMatched ?? 0;
	const failed = sample.moveFailed ?? 0;
	const checked =
		matched + (sample.moveMismatch ?? 0) + (sample.moveUnreadable ?? 0);
	const verdict =
		checked || failed
			? ` ｜ 位置一致 ${matched}/${checked}・移動失敗 ${failed}`
			: "";

	return `マウス累計 窓/映像/送信/受信/入力 ${counts}${verdict}`;
}

function pipeline(sample: Record<string, number | undefined>) {
	const frames = [sample.framesReceived, sample.decoded, sample.drawn]
		.map((count) => count ?? "—")
		.join("/");
	const requests = [sample.nackCount, sample.pliCount, sample.firCount]
		.map((count) => count ?? "—")
		.join("/");

	return [
		`映像 受信/復号/描画 ${frames} 枚`,
		`復旧要求 ${sample.refreshes ?? "—"} 回`,
		`再送受信 ${sample.retransmitted ?? "—"} 個`,
		`NACK/PLI/FIR ${requests} 回`,
		`キーフレーム復号 ${sample.keyFramesDecoded ?? "—"} 枚`,
	];
}

export function summary(
	sample: Record<string, number | undefined>,
	{ codec, lost }: Display,
) {
	return [
		`操作側 ${codec}`,
		format(sample.fps, " FPS"),
		...pipeline(sample),
		movement(sample),
		`描画落ち ${format(sample.drawLossPct, "%")}`,
		`RTT ${format(sample.rttMs, " ms")}`,
		`受信 ${format(sample.rxKbps, " kbps")}`,
		`送信 ${format(sample.txKbps, " kbps")}`,
		`受信バッファ待ち ${format(sample.bufferMs, " ms")}`,
		`復号 ${format(sample.decodeMs, " ms")}`,
		`省電力復号 ${decoder(sample.efficientDecoder)}`,
		...(sample.hostFrames
			? [
					`映像目標 ${format(Number(sample.targetBps) / mega, " Mbps")}`,
					`取得 ${format(Number(sample.captureUsMean) / microseconds, " ms")}`,
					"色変換 " +
						format(Number(sample.convertUsMean) / microseconds, " ms"),
					`圧縮 ${format(Number(sample.compressUsMean) / microseconds, " ms")}`,
					sending(sample.writeUsMean, sample.paceUsMean),
					...details(sample),
				]
			: [`ホスト符号化 ${format(sample.encodeMs, " ms")}`]),
		`ジッター ${format(sample.jitterMs, " ms")}`,
		`区間損失率 ${format(sample.packetLossPct, "%")}`,
		`累積パケットロス ${lost === undefined ? "未取得" : `${lost} 個`}`,
	].join(" ｜ ");
}
