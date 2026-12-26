import { format } from "./format";

const { rate, fade } = format;
const queueLimit = 0.055;
const initialDelay = 0.015;
const restartDelay = 0.005;

export function schedule(next: number, now: number) {
	// 遅れて届いた音声を再開直後に捨てると、次の到着遅れで再び再生待ちが尽きる。
	const queued = Math.round((next - now) * rate);

	if (queued > queueLimit * rate) {
		return;
	}

	if (!next) {
		return now + initialDelay;
	}

	if (queued <= fade * rate) {
		return now + restartDelay;
	}

	return next;
}
