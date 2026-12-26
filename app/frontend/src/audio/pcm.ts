import { format } from "./format";
import { join } from "./join";
import { schedule } from "./schedule";
import { variation } from "./variation";

const { frames, rate, fade } = format;
const width = Int16Array.BYTES_PER_ELEMENT;
const scale = 32768;
const isLittleEndian = true;

function decode(context: AudioContext, packet: ArrayBuffer) {
	const buffer = context.createBuffer(1, frames, rate);
	const samples = buffer.getChannelData(0);
	const view = new DataView(packet);

	for (const index of samples.keys()) {
		samples[index] = view.getInt16(index * width, isLittleEndian) / scale;
	}

	return buffer;
}

type Tail = Parameters<typeof join>[1] & { next: number };
function prepare({
	buffer,
	tail,
	start,
	level,
}: {
	buffer: AudioBuffer;
	tail: Tail;
	start: number;
	level: AudioParam;
}) {
	const samples = buffer.getChannelData(0);

	// 次の音声が間に合ったときだけ、直前の末尾のフェードを取り消す。
	if (start === tail.next) {
		level.cancelScheduledValues(tail.next - fade);
		join(samples, tail);
	} else {
		level.setValueAtTime(0, start);
		level.linearRampToValueAtTime(1, start + fade);
	}

	tail.hasSkipped = false;
	tail.previous = samples[samples.length - 1];
	tail.slope = variation(samples, "end");
}

type Playback = {
	context: AudioContext;
	envelope: GainNode;
	button: HTMLButtonElement;
	label: () => void;
	volume: { isMuted: boolean };
};
export function pcm({ context, envelope, button, label, volume }: Playback) {
	const tail = { next: 0, previous: 0, slope: 0, hasSkipped: false };
	const level = envelope.gain;

	return (packet: unknown) => {
		if (
			!(packet instanceof ArrayBuffer) ||
			packet.byteLength !== frames * width
		) {
			return;
		}

		if (button.hidden) {
			label();
			button.hidden = false;
		}

		if (volume.isMuted || context.state !== "running") {
			return;
		}

		const start = schedule(tail.next, context.currentTime);

		if (start === undefined) {
			tail.hasSkipped = true;

			return;
		}

		const buffer = decode(context, packet);
		prepare({ buffer, tail, start, level });
		const source = context.createBufferSource();
		source.buffer = buffer;
		source.connect(envelope);
		source.start(start);
		tail.next = start + buffer.duration;
		level.setValueAtTime(1, tail.next - fade);
		level.linearRampToValueAtTime(0, tail.next);
	};
}
