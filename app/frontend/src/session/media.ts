import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

import { channel } from "./channel";
import { bindControls } from "./controls";
import { bindDesktop } from "./desktop";
import { display } from "./display";
import { bindInput } from "./input";
import { peer } from "./peer";

type ScreensOptions = Readonly<
	Pick<
		Services,
		"bridge" | "finish" | "platform" | "request" | "tray" | "handoff"
	> & {
		view: Services["view"];
	}
>;

function answer(
	connection: Pick<Connection, "current">,
	request: Services["request"],
) {
	return async function describe(
		session: Pick<Session, "device" | "nonce" | "remote" | "ws">,
		sdp: string,
	) {
		const type = "answer";

		if (!session.nonce || !session.remote) {
			throw Error();
		}

		const { signature } = await request("seal", {
			device: session.device,
			description: {
				type,
				sdp,
				local: session.nonce,
				remote: session.remote,
			},
		});

		if (connection.current === session) {
			session.ws?.send(JSON.stringify({ type, sdp, signature }));
		}
	};
}

function screens(
	connection: Pick<Connection, "current" | "sound">,
	{ view, request, finish, tray, bridge, platform, handoff }: ScreensOptions,
) {
	const { video } = view;
	const transmit = bindInput(connection, { video, finish, platform });
	const { scale, updateStats, adapt, restore } = bindControls(connection, {
		...view,
		macCursor: platform === "darwin" ? bridge : undefined,
		transmit,
		finish,
		request,
	});

	const output = display(connection, {
		bridge:
			platform === "darwin" || platform === "windows" || platform === "linux"
				? bridge
				: undefined,
		...view,
		tray,
		request,
		finish,
		updateStats,
		restore,
		handoff,
	});

	return { transmit, scale, adapt, output };
}

function media(
	connection: Pick<Connection, "current" | "sound">,
	{
		view,
		token,
		platform,
		bridge,
		request,
		finish,
		tray,
		retry,
		output,
		adapt,
	}: Readonly<
		Pick<
			Services,
			| "view"
			| "token"
			| "platform"
			| "bridge"
			| "request"
			| "finish"
			| "tray"
			| "retry"
			| "adapt"
		> & { output: ReturnType<typeof display> }
	>,
) {
	const { video, fps } = view;
	window.desktopReply = bindDesktop(connection, {
		video,
		bridge,
		tray,
		finish,
		retry,
	});
	const receive = channel(connection, {
		token,
		platform,
		video,
		fps,
		adapt,
		...output,
		retry,
		finish,
	});

	return peer(connection, {
		video,
		bridge,
		...output,
		receive,
		retry,
		finish,
		describe: answer(connection, request),
	});
}

export function bindMedia(
	connection: Pick<Connection, "current" | "sound">,
	options: Pick<
		Services,
		| "view"
		| "token"
		| "platform"
		| "bridge"
		| "request"
		| "finish"
		| "tray"
		| "retry"
		| "handoff"
	>,
) {
	const { transmit, scale, adapt, output } = screens(connection, options);
	const viewer = media(connection, { ...options, output, adapt });

	return { transmit, scale, viewer };
}
