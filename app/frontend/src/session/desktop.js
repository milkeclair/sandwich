import { desktop } from "../desktop";
import { cancelMove } from "../pointer/cancelMove.mjs";
import { enableInput } from "./enableInput";
import { login } from "./login";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

function end(session, { msg, retry, finish, video }) {
	if (session.channel?.readyState !== "open") {
		return;
	}

	if (
		msg.reason === "handoff" &&
		session.active &&
		session.protocol === "vnc"
	) {
		return retry(session);
	}

	switch (msg.reason) {
		case "switching":
			return switching(session, video);
		case "certificate_name":
			return finish(
				"接続先の名前と証明書が一致しません。Windows側のRDP証明書を確認してください。",
			);
		case "certificate_issuer":
			return finish("この端末ではWindowsのRDP証明書の発行元を確認できません。");
		case "certificate_validity":
			return finish(
				"WindowsのRDP証明書が有効期間外です。証明書の期限とこの端末の日時を確認してください。",
			);
		case "certificate":
			return finish(`${session.system}の証明書を確認できません。`);
		case "login":
			return finish(`${session.system}の本人認証を完了できませんでした。`);
		default:
			return finish(`${session.system}の復旧接続が終了しました。`);
	}
}

function transport(session, bridge) {
	const id = session.nonce;
	const sequence = { value: 0 };
	function post(event) {
		bridge.postMessage(
			`sandwich:desktop:${JSON.stringify({ ...event, id, seq: ++sequence.value })}`,
		);
	}

	const channel = {
		readyState: "open",
		bufferedAmount: 0,
		send(raw) {
			const event = JSON.parse(raw);

			if (channel.readyState !== "open" || event.kind === "stop") {
				return;
			}

			post(event);
		},
	};

	return { channel, post };
}

function attach(session, { connection, options }) {
	const { bridge, video, tray, finish } = options;
	const { channel, post } = transport(session, bridge);
	session.channel = channel;
	session.desktop = desktop(video, {
		next() {
			if (session === connection.current) {
				post({ kind: "next" });
			}
		},
		shown(generation) {
			if (session !== connection.current) {
				return;
			}

			cancelMove(session);
			session.keys?.clear();
			session.drag = session.wheel = undefined;
			session.generation = generation;
			post({ kind: "shown", generation });
			session.active = true;
			enableInput(session);
			clearTimeout(session.timer);
			query("#monitor").hidden = query("#stats").hidden = true;
			query("#size").textContent = `${video.width} × ${video.height}`;
			video.hidden = query("#tools").hidden = false;
			showPartner(session);
			tray("viewing");
			statusText(`${session.system}を操作中`);
			video.focus();
		},
		failed() {
			if (session === connection.current) {
				finish(`${session.system}の復旧画面を表示できません。`);
			}
		},
	});

	session.peer = {
		close() {
			close(session, { channel, post });
		},
	};
}

function close(session, { channel, post }) {
	if (channel.readyState === "closed") {
		return;
	}

	channel.readyState = "closed";
	session.enabled = false;
	session.closeLogin?.();
	session.desktop.close();
	cancelMove(session);
	query("#stats").hidden = false;
	post({ kind: "stop" });
}

function accepts(session, msg) {
	return (
		session?.role === "viewer" &&
		session.matched &&
		session.device &&
		session.nonce &&
		msg.id === session.nonce
	);
}

export function bindDesktop(connection, options) {
	const { bridge, finish, retry } = options;

	return (msg) => {
		const session = connection.current;

		if (!accepts(session, msg)) {
			return;
		}

		if (canStart(session, msg)) {
			session.protocol = msg.protocol;
			session.fineWheel = msg.protocol === "rdp";
			session.system = msg.protocol === "vnc" ? "WayVNC" : "Windows";
			attach(session, { connection, options });
		} else if (msg.kind === "login" && canLogin(session)) {
			session.closeLogin = login(session, { msg, bridge });
		} else if (msg.kind === "picture") {
			void session.desktop?.receive(msg.picture);
		} else if (msg.kind === "end" && session.desktop) {
			return end(session, { msg, retry, finish, video: options.video });
		}
	};
}

function switching(session, video) {
	session.enabled = false;
	session.desktop.close();
	cancelMove(session);
	session.keys?.clear();
	session.drag = session.wheel = undefined;
	video.hidden = query("#tools").hidden = true;
	statusText("通常の画面共有に切り替えています…");
}

function canLogin(session) {
	return (
		session.desktop &&
		!session.active &&
		!session.closeLogin &&
		session.channel?.readyState === "open"
	);
}

function canStart(session, msg) {
	return msg.kind === "start" && !session.peer && !session.channel;
}
