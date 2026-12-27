// ブラウザーがRTPの再生遅延拡張を採用しない場合にも、映像の待ち時間を最小にするよう要求する。
export function lowDelay(receiver: object | undefined) {
	if (!receiver || !("jitterBufferTarget" in receiver)) {
		return;
	}

	try {
		receiver.jitterBufferTarget = 0;
	} catch {
		// 読み取り専用のWebViewでも映像の再生を続ける。
		return;
	}
}
