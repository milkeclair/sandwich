import { av1Config } from "./av1Config";
import { identifier } from "./identifier";
import { replies } from "./replies";
import { statistics } from "./viewerStats";
import type { Channel, Receiver, Reply } from "./viewerTypes";
import { video } from "./viewerVideo";

const payload = "data" satisfies keyof MessageEvent;
const audioLength = 1280;

function dispatch(
	msg: Omit<Reply, "id">,
	{
		receiver,
		channel,
		stats,
		display,
	}: {
		receiver: Receiver;
		channel: Channel;
		stats: ReturnType<typeof statistics>;
		display: ReturnType<typeof video>;
	},
) {
	switch (msg.kind) {
		case "answer":
			receiver.sign(msg.value).catch(() => {
				if (channel.readyState !== "closed") {
					receiver.end("接続情報に署名できません。");
				}
			});
			break;
		case "open":
			channel.readyState = "open";
			receiver.open(channel);
			break;
		case "audio":
			if (msg.value.length === audioLength) {
				receiver.media.audio(
					Uint8Array.from(atob(msg.value), (byte) => byte.charCodeAt(0)).buffer,
				);
			}
			break;
		case "header":
			display.header(msg.value);
			break;
		case "frame":
			display.receive(msg);
			break;
		case "stats":
			stats.receive(msg.request, msg.value);
			break;
		case "lost":
			receiver.end("端末間の通信が途切れました。", msg.kind);
			break;
		case "end":
			receiver.end(msg.value, msg.kind);
			break;
	}
}

export function linuxViewer(sdp: string, receiver: Receiver) {
	const id = identifier();
	const post = sender(id, {
		receiver,
		closed: () => channel.readyState === "closed",
	});
	const channel: Channel = {
		readyState: "connecting",
		bufferedAmount: 0,
		send: (value) => post("input", { value }),
	};
	const stats = statistics((request) => post("stats", { request }));
	const display = video(
		{
			draw: receiver.media.draw,
			decoded: receiver.media.decoded,
			notify: (raw) => channel.onmessage?.({ [payload]: raw }),
			painted: () => post("painted"),
			failed: () =>
				receiver.end(
					"Linuxで映像を復号できません。GStreamerの映像デコーダーを確認してください。",
				),
		},
		(screen) => post("refresh", { screen }),
	);

	const receive: NonNullable<typeof replies.viewerReply> = (msg) => {
		if (msg.id !== id || channel.readyState === "closed") {
			return;
		}

		try {
			dispatch(msg, { receiver, channel, stats, display });
		} catch {
			receiver.end("Linuxの映像受信に失敗しました。");
		}
	};
	replies.viewerReply = receive;
	void negotiate(sdp, post);
	function close() {
		post("stop");
		channel.readyState = "closed";
		stats.close();

		if (replies.viewerReply === receive) {
			delete replies.viewerReply;
		}

		display.reset();
	}

	return { close, getStats: stats.getStats };
}

async function negotiate(
	value: string,
	post: (kind: string, options: { value: string; codec?: string }) => void,
) {
	if (
		!/ av1\/90000/i.test(value) ||
		typeof globalThis.VideoDecoder?.isConfigSupported !== "function"
	) {
		post("offer", { value });

		return;
	}

	const support = await VideoDecoder.isConfigSupported(av1Config).catch(
		() => undefined,
	);
	post("offer", { value, codec: support?.supported ? "video/AV1" : undefined });
}

function sender(
	id: string,
	{
		receiver,
		closed,
	}: { receiver: Pick<Receiver, "post">; closed: () => boolean },
) {
	return function post(
		kind: string,
		{
			value = "",
			request,
			codec,
			screen,
		}: {
			value?: string;
			request?: number;
			screen?: number;
			codec?: string;
		} = {},
	) {
		if (!closed()) {
			receiver.post(
				`sandwich:viewer:${JSON.stringify({ id, kind, value, request, screen, codec })}`,
			);
		}
	};
}
