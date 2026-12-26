import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Resume, Signal } from "../sessionTypes";

import { query } from "./query";
import { statusText } from "./status";

type ReadyOptions = Readonly<
	Pick<Services, "finish" | "tray"> & {
		msg: Pick<Signal, "nonce">;
		id: string;
		connection: Pick<Connection, "current" | "deferredCheck">;
		resume?: Resume | undefined;
	}
>;

const resumeTimeoutMs = 15000;

export function ready(
	session: Pick<
		Session,
		| "device"
		| "login"
		| "matched"
		| "nonce"
		| "peer"
		| "role"
		| "wait"
		| "waiting"
	>,
	{ msg, id, connection, tray, finish, resume }: ReadyOptions,
) {
	const { role } = session;

	if (role !== "host" || typeof msg.nonce !== "string" || !msg.nonce) {
		throw Error();
	}

	session.nonce = msg.nonce;
	session.login = false;
	tray(resume ? "resuming" : "listening");
	query("#waiting").hidden = false;
	query("#number").textContent = id;

	if (resume) {
		statusText("直前の端末からの再接続を待っています。");
		session.wait = setTimeout(() => {
			if (connection.current === session) {
				finish("再接続の待機時間を過ぎました。");
			}
		}, resumeTimeoutMs);
	} else {
		session.waiting = true;
		query("#home").hidden = false;
		query("#receive").hidden = true;
		query("#saveEndpoint").disabled = true;
		statusText("受付中 · まだ画面は送信していません");
		connection.deferredCheck?.();
	}
}
