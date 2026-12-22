type Report = Map<string, unknown>;
const timeoutMs = 1000;
export function statistics(send: (request: number) => void) {
	const pending: {
		request: number;
		finish?: (report: Report) => void;
		isClosed: boolean;
	} = { request: 0, isClosed: false };
	function close() {
		pending.isClosed = true;
		pending.finish?.(new Map());
	}

	function getStats() {
		pending.finish?.(new Map());

		if (pending.isClosed) {
			return Promise.resolve(new Map<string, unknown>());
		}

		return new Promise<Report>(measure);
	}

	function measure(resolve: (report: Report) => void) {
		const timer = setTimeout(() => pending.finish?.(new Map()), timeoutMs);
		pending.finish = (report) => {
			clearTimeout(timer);
			pending.finish = undefined;
			resolve(report);
		};
		send(++pending.request);
	}

	function receive(request: number | undefined, value: string) {
		if (request === pending.request) {
			pending.finish?.(new Map(Object.entries(JSON.parse(value))));
		}
	}

	return { getStats, close, receive };
}
