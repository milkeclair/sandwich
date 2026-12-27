import { vi } from "vitest";
import { channel } from "../session/channel";

const payload = "data" satisfies keyof MessageEvent;
function message(value: object) {
	return new MessageEvent("message", {
		[payload]: value instanceof ArrayBuffer ? value : JSON.stringify(value),
	});
}

function resetChannel() {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
	document.body.replaceChildren();
}

function incoming({
	isResuming = false,
	viewer = {},
}: {
	isResuming?: boolean;
	viewer?: object;
} = {}) {
	vi.useFakeTimers();
	const device = { id: "ABCD-EFGH-JKMN", key: "test" };
	const current = {
		role: "viewer",
		device,
		resume: isResuming ? { device } : undefined,
	};
	Object.assign(current, viewer);
	const connection: { current: typeof current | null } = { current };
	const finish = vi.fn(() => {
		connection.current = null;
	});
	const retry = vi.fn();

	const activate = vi.fn();
	const play = vi.fn();
	const video = document.createElement("canvas");
	const drawImage = vi.fn();
	Object.defineProperty(video, "getContext", {
		value: () => ({ drawImage }),
	});
	const receive = channel(connection, {
		platform: "windows",
		token: "",
		video,
		fps: document.createElement("select"),
		activate,
		adapt: vi.fn(),
		play,
		retry,
		finish,
	});
	const wire = {
		bufferedAmount: 0,
		readyState: "open",
		send: vi.fn(),
		onclose: () => {},
		onmessage: vi.fn(),
	};
	receive(current, wire);

	return {
		wire,
		retry,
		finish,
		current,
		view: { activate, play, drawImage, video },
	};
}

const metadata = {
	video: 1,
	generation: 1,
	screen: 0,
	count: 1,
	fps: 60,
	encode: 1,
};

function image() {
	return { width: 1, height: 1, close: vi.fn() };
}
const frame = { generation: 1, screen: 0, count: 1, size: 2 };

export const testChannel = {
	frame,
	image,
	incoming,
	message,
	metadata,
	resetChannel,
};
