import { format } from "./audio/format.mjs";
import { pcm } from "./audio/pcm.mjs";
import { trackOutput } from "./audio/track.mjs";

function openContext() {
	try {
		// 出力が44.1 kHzのとき、10msごとに変換すると音の境目で波形が飛ぶ。
		return new AudioContext({
			latencyHint: "interactive",
			sampleRate: format.rate,
		});
	} catch {
		return;
	}
}

function controls({ context, button, gain }) {
	const volume = { isMuted: false };
	function label() {
		button.textContent =
			volume.isMuted || context.state !== "running" ? "音声を再生" : "消音";
	}
	context.onstatechange = label;
	function resume() {
		context.resume().catch(label);
	}
	button.onclick = () => {
		volume.isMuted = !volume.isMuted && context.state === "running";
		gain.gain.value = volume.isMuted ? 0 : 1;

		if (!volume.isMuted) {
			resume();
		}

		label();
		document.querySelector("canvas")?.focus({ preventScroll: true });
	};
	// 接続ボタンの操作中に開始し、承認待ちでWebViewの再生許可が失われるのを防ぐ。
	resume();

	return { label, volume };
}

export function playback(button) {
	const context = openContext();

	if (!context) {
		return;
	}

	const gain = context.createGain();
	gain.connect(context.destination);
	const envelope = context.createGain();
	envelope.connect(gain);
	const { label, volume } = controls({ context, button, gain });
	const track = trackOutput({ button, context, gain, label });

	return {
		...track,
		// LinuxではGo側で復号したPCMを受け取る。
		play: pcm({ context, envelope, button, label, volume }),
		close() {
			track.detach();
			button.onclick = null;
			context.onstatechange = null;
			envelope.disconnect();
			gain.disconnect();
			context.close().catch(() => {});
		},
	};
}
