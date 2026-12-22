type Picture = { generation: number; image: string };

type Display = {
	next: () => void;
	shown: (generation: number) => void;
	failed: () => void;
};

export function desktop(canvas: HTMLCanvasElement, display: Display) {
	let closed = false;
	let waiting = false;
	let generation = 0;
	let animation = requestAnimationFrame(request);

	function close() {
		closed = true;
		cancelAnimationFrame(animation);
	}

	function request() {
		if (closed) {
			return;
		}

		waiting = true;
		try {
			display.next();
		} catch {
			close();
			display.failed();
		}
	}

	async function receive(picture: Picture) {
		if (!waiting || closed) {
			return;
		}

		waiting = false;
		try {
			if (
				!Number.isSafeInteger(picture.generation) ||
				picture.generation < 1 ||
				picture.generation < generation
			) {
				throw Error();
			}

			const image = new Image();
			image.src = `data:image/jpeg;base64,${picture.image}`;
			await image.decode();

			if (closed) {
				return;
			}

			const context = canvas.getContext("2d");

			if (!context || !image.naturalWidth || !image.naturalHeight) {
				throw Error();
			}

			if (canvas.width !== image.naturalWidth) {
				canvas.width = image.naturalWidth;
			}

			if (canvas.height !== image.naturalHeight) {
				canvas.height = image.naturalHeight;
			}

			context.drawImage(image, 0, 0);

			if (generation !== picture.generation) {
				generation = picture.generation;
				display.shown(generation);
			}

			if (!closed) {
				animation = requestAnimationFrame(request);
			}
		} catch {
			if (closed) {
				return;
			}

			close();
			display.failed();
		}
	}

	return { receive, close };
}
