import { hostFields } from "../hostFields";
import { available } from "./available";
import { history } from "./history";

const precision = 3;
const maxRows = 900;
const maxBytes = 1_048_576;
const duration = 900_000;

const fields = [
	...hostFields,
	"moveWindow",
	"moveSeen",
	"moveDragDrop",
	"moveSent",
	"moveStale",
	"moveNoFocus",
	"moveOutside",
	"moveMerged",
	"moveNoChannel",

	"width",
	"height",
	"targetFps",
	"previewRequests",
	"previewHits",
	"previewBytes",
	"previewMs",
	"switchMs",
	"intervalMs",
	"fps",
	"drawn",
	"efficientDecoder",
	"framesReceived",
	"framesDropped",
	"decoded",
	"drawLossPct",
	"decodeMs",
	"decodeMsP95",
	"decodeMsMax",
	"drawMs",
	"drawMsP95",
	"drawMsMax",
	"encodeMs",
	"rttMs",
	"rxKbps",
	"txKbps",
	"jitterMs",
	"bufferMs",
	"received",
	"missing",
	"retransmitted",
	"videoBytes",
	"refreshes",
	"nackCount",
	"pliCount",
	"firCount",
	"keyFramesDecoded",
	"freezeCount",
	"packetLossPct",
];

export function append(
	sample: Record<string, number | undefined>,
	timeMs = Date.now(),
) {
	const isFirst = !available();
	const time = performance.now();
	const row: Record<string, number> = { timeMs };
	// WebRTCの統計には通信先やトラックの識別子も含まれる。

	for (const key of fields) {
		const value = sample[key];

		if (typeof value === "number" && Number.isFinite(value)) {
			row[key] = Number(value.toFixed(precision));
		}
	}
	// 数値と固定のASCIIキーだけなので、改行を含めても文字数とUTF-8のバイト数が一致する。

	const line = JSON.stringify(row);
	history.rows.push({ time, line });
	history.bytes += line.length + 1;

	while (
		history.rows.length > maxRows ||
		history.bytes > maxBytes ||
		time - history.rows[0].time >= duration
	) {
		history.bytes -= history.rows[0].line.length + 1;
		history.rows.shift();
	}

	if (isFirst) {
		for (const listener of history.listeners) {
			listener();
		}
	}
}
