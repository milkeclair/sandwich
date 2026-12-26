// 切替中に到着したフレームも解放し、古い映像を次回の選択時に持ち越さない。
export async function readFrames<T extends { close(): void }>(
	reader: ReadableStreamDefaultReader<T>,
	draw: (frame: T) => void,
) {
	try {
		for (;;) {
			const { done, value } = await reader.read();

			if (done) {
				return;
			}

			try {
				draw(value);
			} finally {
				value.close();
			}
		}
	} finally {
		reader.releaseLock();
	}
}
