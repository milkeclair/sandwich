import { bindEdges } from "../monitor/bindEdges";
import { bindPreview } from "../monitor/bindPreview";
import { cancelPreview } from "../monitor/cancelPreview";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Header } from "../sessionTypes";

import { query } from "./query";
import { restoration } from "./restoration";
import { selector } from "./selector";
import { bindStats } from "./stats";
import { statusText } from "./status";
import { bindViewport } from "./viewport";

type BindSettingsOptions = Readonly<
	Pick<
		Services,
		"fps" | "macCursor" | "monitor" | "request" | "transmit" | "video"
	> & {
		resolution: HTMLSelectElement;
		select: (index: number, limit: number) => void;
	}
>;

export function bindControls(
	connection: Pick<Connection, "current">,
	options: Pick<
		Services,
		| "monitor"
		| "video"
		| "fps"
		| "zoom"
		| "transmit"
		| "finish"
		| "request"
		| "macCursor"
	>,
) {
	const scale = bindViewport(connection, options);
	const updateStats = bindStats(connection, options);
	const resolution = query("#resolution");
	const select = selector(connection, { ...options, updateStats, resolution });
	const { fps, transmit } = options;

	bindSettings(connection, { ...options, select, resolution });
	const restore = restoration({ fps, transmit, resolution, select });

	return { scale, updateStats, adapt: adaptation(resolution, select), restore };
}

function bindSettings(
	connection: Pick<Connection, "current">,
	{
		video,
		fps,
		monitor,
		transmit,
		request,
		resolution,
		select,
		macCursor,
	}: BindSettingsOptions,
) {
	function save(session: Pick<Session, "device" | "nonce">) {
		const settings = { resolution: resolution.value, fps: Number(fps.value) };
		request("video", {
			device: session.device,
			exchange: { local: session.nonce },
			video: settings,
		}).catch(() => {
			if (connection.current === session) {
				statusText("映像設定を保存できませんでした。");
			}
		});
	}
	fps.onchange = () => {
		if (!connection.current?.enabled) {
			return;
		}

		save(connection.current);
		cancelPreview(connection.current);
		transmit("rate", { fps: Number(fps.value) });
		video.focus({ preventScroll: true });
	};

	function choose(index: number) {
		select(index, resolution.value === "auto" ? 0 : Number(resolution.value));
	}
	bindEdges(connection, { video, choose, macCursor });
	bindPreview(connection, { monitor, video, choose });
	resolution.onchange = () => {
		const session = connection.current;

		if (!session?.enabled) {
			return;
		}

		save(session);
		const limit =
			resolution.value === "auto"
				? session.header?.limit
				: Number(resolution.value);

		if (limit === session.header?.limit) {
			transmit("quality", { fixed: resolution.value !== "auto" });

			return video.focus();
		}

		if (session.screen === undefined) {
			return;
		}

		if (limit !== undefined) {
			select(session.screen, limit);
		}
	};
}

function adaptation(
	resolution: HTMLSelectElement,
	select: (index: number, limit: number) => void,
) {
	return function adapt(
		session: Pick<Session, "drag" | "enabled" | "keys" | "screen">,
		header: Pick<Header, "limit" | "suggested">,
	) {
		if (
			session.drag ||
			session.keys?.size ||
			!session.enabled ||
			resolution.value !== "auto" ||
			header.suggested === header.limit
		) {
			return;
		}

		if (
			!Number.isInteger(header.suggested) ||
			!Array.from(resolution.options).some(
				(option) => option.value === String(header.suggested),
			)
		) {
			return;
		}

		if (session.screen === undefined) {
			return;
		}

		if (header.suggested !== undefined) {
			select(session.screen, header.suggested);
		}
	};
}
