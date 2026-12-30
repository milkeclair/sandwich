// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { linuxViewer } from "./viewer";

function start(support: () => Promise<VideoDecoderSupport>) {
	vi.stubGlobal("VideoDecoder", { isConfigSupported: support });
	const post = vi.fn();
	const viewer = linuxViewer("a=rtpmap:45 AV1/90000", {
		post,
		sign: vi.fn(),
		media: { audio: vi.fn(), draw: vi.fn(), decoded: vi.fn() },
		open: vi.fn(),
		end: vi.fn(),
	});

	return { post, viewer };
}

afterEach(() => {
	vi.unstubAllGlobals();
});

it("受信側のAV1対応を確認してから回答する", async () => {
	const { post, viewer } = start(async () => ({ supported: true }));
	await vi.waitFor(() =>
		expect(post).toHaveBeenCalledWith(
			expect.stringContaining('"codec":"video/AV1"'),
		),
	);
	viewer.close();
});

it("復号能力の照会失敗時はAV1を通知しない", async () => {
	const { post, viewer } = start(() => Promise.reject(Error()));
	await vi.waitFor(() => expect(post).toHaveBeenCalledOnce());
	expect(post.mock.calls[0][0]).not.toContain('"codec"');
	viewer.close();
});

it("接続を閉じた後は遅れて返った対応情報で交渉を始めない", async () => {
	const pending = Promise.resolve({ supported: true });
	const { post, viewer } = start(() => pending);
	viewer.close();
	await pending;
	await Promise.resolve();
	expect(post).not.toHaveBeenCalledWith(
		expect.stringContaining('"kind":"offer"'),
	);
});
