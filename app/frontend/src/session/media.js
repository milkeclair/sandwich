import { channel } from "./channel";
import { bindControls } from "./controls";
import { bindDesktop } from "./desktop";
import { display } from "./display";
import { bindInput } from "./input";
import { peer } from "./peer";

function answer(connection, request) {
	return async function describe(session, sdp) {
		const type = "answer";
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
			session.ws.send(JSON.stringify({ type, sdp, signature }));
		}
	};
}

function screens(
	connection,
	{ view, request, finish, tray, bridge, platform },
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
			platform === "darwin" || platform === "windows" ? bridge : undefined,
		...view,
		tray,
		request,
		finish,
		updateStats,
		restore,
	});

	return { transmit, scale, adapt, output };
}

function media(
	connection,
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
	},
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

export function bindMedia(connection, options) {
	const { transmit, scale, adapt, output } = screens(connection, options);
	const viewer = media(connection, { ...options, output, adapt });

	return { transmit, scale, viewer };
}
