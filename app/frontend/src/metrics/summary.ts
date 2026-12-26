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

interface Display {
	codec: string;
	lost?: number;
}

export function summary(
	sample: Record<string, number | undefined>,
	{ codec, lost }: Display,
) {
	return [
		`操作側 ${codec}`,
		format(sample.fps, " FPS"),
		`描画落ち ${format(sample.drawLossPct, "%")}`,
		`RTT ${format(sample.rttMs, " ms")}`,
		`受信 ${format(sample.rxKbps, " kbps")}`,
		`送信 ${format(sample.txKbps, " kbps")}`,
		`受信バッファ待ち ${format(sample.bufferMs, " ms")}`,
		`復号 ${format(sample.decodeMs, " ms")}`,
		...(sample.hostFrames
			? [
					`映像目標 ${format(Number(sample.targetBps) / mega, " Mbps")}`,
					`取得 ${format(Number(sample.captureUsMean) / microseconds, " ms")}`,
					"色変換 " +
						format(Number(sample.convertUsMean) / microseconds, " ms"),
					`圧縮 ${format(Number(sample.compressUsMean) / microseconds, " ms")}`,
					sending(sample.writeUsMean, sample.paceUsMean),
				]
			: [`ホスト符号化 ${format(sample.encodeMs, " ms")}`]),
		`ジッター ${format(sample.jitterMs, " ms")}`,
		`区間損失率 ${format(sample.packetLossPct, "%")}`,
		`累積パケットロス ${lost === undefined ? "未取得" : `${lost} 個`}`,
	].join(" ｜ ");
}
