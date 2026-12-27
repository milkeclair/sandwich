// @vitest-environment happy-dom
import { strict as assert } from "node:assert";
import { type TestContext, test } from "vitest";
import { playback } from "./audio";
import { join } from "./audio/join";
import { schedule } from "./audio/schedule";

const first = 1.015;
const arrival = 1.01;
const late = 1.045;
const backlog = 0.04;
const overflow = 1.056;

const delay = 0.015;
const packet = 0.01;
const laterStart = 16.015;
const later = 16;
const limit = 16.055;

const rate = 48000;
const fadeStart = 1.002;
const restartTime = 1.005;
const frames = 480;
const amplitude = 0.25;

const fadeFrames = 96;
const step = 0.125;

test("最初の音は15ms後から再生する", () => {
	assert.equal(schedule(0, 1), first);
});

test("音声が間に合えば直前の末尾から連続して再生する", () => {
	assert.equal(schedule(first, arrival), first);
});

test("45msの遅れを取り戻した直後のパケットを捨てない", () => {
	const restart = schedule(first, late);
	assert.ok(restart !== undefined);
	const last = restart + backlog;
	assert.equal(schedule(last, late), last);
});

test("再生待ちが55msを超えたら音声を追加しない", () => {
	assert.equal(schedule(overflow, 1), undefined);
});

test("起動直後に10msずつ積み上げた55ms目を再生する", () => {
	const next = delay + packet + packet + packet + packet;
	assert.equal(schedule(next, 0), next);
});

test("再生が進んでも55ms目を再生する", () => {
	const next = laterStart + packet + packet + packet + packet;
	assert.equal(schedule(next, later), next);
});

test("上限を1サンプル超えたら再生を見送る", () => {
	assert.equal(schedule(limit + 1 / rate, later), undefined);
});

test("残りがちょうどフェード時間なら再開時刻を取り直す", () => {
	assert.equal(schedule(fadeStart, 1), restartTime);
});

test("フェード開始まで1サンプル残っていれば連続して再生する", () => {
	const next = fadeStart + 1 / rate;
	assert.equal(schedule(next, 1), next);
});

test("音声断片を送信元と同じ48 kHzでつなぐ", (suite) => {
	const { output } = setup(suite);
	assert.equal(output.sampleRate, rate);
});

test("届かなかった音声の前後で波形が飛ぶときは直前の値からつなぐ", () => {
	const samples = new Float32Array(frames).fill(-amplitude);
	join(samples, { previous: amplitude, slope: 0, hasSkipped: false });
	assert.equal(samples[0], amplitude);
	assert.equal(samples[fadeFrames], -amplitude);
});

test("音楽の連続した上り坂は加工しない", () => {
	const samples = Float32Array.from(new Float32Array(frames).keys(), (index) =>
		Math.min(index * step, 1),
	);
	const original = samples.slice();
	join(samples, { previous: -step, slope: step, hasSkipped: false });
	assert.deepEqual(samples, original);
});

function install(
	suite: TestContext,
	{ name, value }: { name: string; value: unknown },
) {
	const original = Object.getOwnPropertyDescriptor(globalThis, name);
	Object.defineProperty(globalThis, name, { configurable: true, value });
	suite.onTestFinished(() => {
		if (original) {
			Object.defineProperty(globalThis, name, original);
		} else {
			Reflect.deleteProperty(globalThis, name);
		}
	});
}

function streamSource(stream: { isConnected: boolean }) {
	return {
		connect() {
			stream.isConnected = true;
		},
		disconnect() {
			stream.isConnected = false;
		},
	};
}

function createGain() {
	return { gain: { value: 1 }, connect() {}, disconnect() {} };
}

type PlayerState = {
	isPlaying: boolean;
	muted: boolean;
	srcObject: { isConnected: boolean };
	play: () => Promise<void>;
	pause: () => void;
};
function setup(suite: TestContext) {
	const players: PlayerState[] = [];
	const output = { sampleRate: 0 };
	function Player(this: PlayerState) {
		players.push(this);
		this.play = async () => {
			this.isPlaying = true;
		};
		this.pause = () => {
			this.isPlaying = false;
		};
	}

	function Context(this: AudioContext, options: { sampleRate: number }) {
		output.sampleRate = options.sampleRate;
		Object.defineProperty(this, "state", { value: "running" });
		Object.defineProperty(this, "createMediaStreamSource", {
			value: streamSource,
		});
		Object.assign(this, { createGain });
		this.resume = async () => {};
		this.close = async () => {};
	}

	install(suite, { name: "AudioContext", value: Context });
	install(suite, { name: "Audio", value: Player });
	install(suite, { name: "MediaStream", value: function Stream() {} });
	install(suite, { name: "MediaStreamTrack", value: function Track() {} });
	const button = document.createElement("button");
	const sound = playback(button);
	assert.ok(sound);
	suite.onTestFinished(() => sound.close());

	return { sound, players, button, output };
}

test("Chromiumの音声要素は消音してWeb Audioからだけ音を出す", (suite) => {
	const { sound, players } = setup(suite);
	sound.attach(new MediaStreamTrack());
	assert.ok(players[0].isPlaying && players[0].muted);
});

test("切断時に古い音声トラックを出力から外す", (suite) => {
	const { sound, players } = setup(suite);
	sound.attach(new MediaStreamTrack());
	const stream = players[0].srcObject;
	sound.detach();
	assert.ok(!stream.isConnected);
	assert.equal(players[0].srcObject, null);
});

test("再接続前のトラックが遅れて終了しても現在の音を止めない", (suite) => {
	const { sound, players } = setup(suite);
	const previous = new MediaStreamTrack();
	sound.attach(previous);
	sound.attach(new MediaStreamTrack());
	assert.ok(previous.onended);
	previous.onended(new Event("ended"));
	assert.ok(players[1].srcObject.isConnected);
});
