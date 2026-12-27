export function trackOutput({
	button,
	context,
	gain,
	label,
}: {
	button: HTMLButtonElement;
	context: AudioContext;
	gain: GainNode;
	label: () => void;
}) {
	const active: {
		player?: HTMLAudioElement;
		source?: MediaStreamAudioSourceNode;
	} = {};

	function detach() {
		if (active.player) {
			active.player.pause();
			active.player.srcObject = null;
			active.player = undefined;
		}

		active.source?.disconnect();
		active.source = undefined;
		button.hidden = true;
	}

	function attach(track: MediaStreamTrack) {
		detach();
		// Chromium は受信トラックを音声要素で再生するまで Web Audio に無音を渡す。
		// 音量を制御する経路は gain に限定する。
		const player = new Audio();
		active.player = player;
		player.muted = true;
		const stream = new MediaStream([track]);
		player.srcObject = stream;
		player.play().catch(label);
		active.source = context.createMediaStreamSource(stream);
		active.source.connect(gain);
		track.onended = () => {
			if (active.player?.srcObject === stream) {
				detach();
			}
		};
		label();
		button.hidden = false;
	}

	return { attach, detach };
}
