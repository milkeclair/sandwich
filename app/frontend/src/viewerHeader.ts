const maxScreens = 64;
type Display = { screen: number; generation: number; codec?: string };
export function headers(
	current: Display,
	{ notify, reset }: { notify: (raw: string) => void; reset: () => void },
) {
	return function header(raw: string) {
		const meta = JSON.parse(raw);

		if (
			meta.previewId !== undefined ||
			meta.cursor !== undefined ||
			meta.clipboard !== undefined ||
			(meta.stop === true && meta.expired === true)
		) {
			return notify(raw);
		}

		if (!valid(meta)) {
			throw Error();
		}

		if (meta.generation < current.generation) {
			return;
		}

		update(current, { meta, reset });

		notify(raw);
	};
}

type Metadata = {
	video: number;
	generation: number;
	count: number;
	screen: number;
	codec: string;
};

function valid(meta: Metadata) {
	return (
		meta.video === 1 &&
		Number.isSafeInteger(meta.generation) &&
		meta.generation >= 1 &&
		Number.isInteger(meta.count) &&
		meta.count <= maxScreens &&
		Number.isInteger(meta.screen) &&
		meta.screen >= 0 &&
		meta.screen < meta.count &&
		(meta.codec === "VP9" || meta.codec === "AV1")
	);
}

function update(
	current: Display,
	{ meta, reset }: { meta: Metadata; reset: () => void },
) {
	if (current.generation === meta.generation) {
		if (
			current.screen !== meta.screen ||
			(current.codec && current.codec !== meta.codec)
		) {
			throw Error();
		}
	} else {
		reset();
		current.generation = meta.generation;
		current.screen = meta.screen;
		current.codec = meta.codec;
	}
}
