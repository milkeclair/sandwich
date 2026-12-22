type Picture = { generation: number; image: string };

type Display = {
	next: () => void;
	shown: (generation: number) => void;
	failed: () => void;
};

function draw(canvas: HTMLCanvasElement, image: HTMLImageElement) {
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
}

function frames(display: Display) {
	const frame = {
		isClosed: false,
		isWaiting: false,
		generation: 0,
		animation: requestAnimationFrame(request),
	};
	function close() {
		frame.isClosed = true;
		cancelAnimationFrame(frame.animation);
	}

	function request() {
		if (frame.isClosed) {
			return;
		}

		frame.isWaiting = true;
		try {
			display.next();
		} catch {
			close();
			display.failed();
		}
	}

	return { frame, close, request };
}

export function desktop(canvas: HTMLCanvasElement, display: Display) {
	const { frame, close, request } = frames(display);
	async function receive(picture: Picture) {
		if (!frame.isWaiting || frame.isClosed) {
			return;
		}

		frame.isWaiting = false;
		try {
			const image = createImage(picture, frame.generation);
			await image.decode();

			if (frame.isClosed) {
				return;
			}

			draw(canvas, image);

			if (frame.generation !== picture.generation) {
				frame.generation = picture.generation;
				display.shown(frame.generation);
			}

			if (!frame.isClosed) {
				frame.animation = requestAnimationFrame(request);
			}
		} catch {
			if (frame.isClosed) {
				return;
			}

			close();
			display.failed();
		}
	}

	return { receive, close };
}

function createImage(picture: Picture, generation: number) {
	if (
		!Number.isSafeInteger(picture.generation) ||
		picture.generation < 1 ||
		picture.generation < generation
	) {
		throw Error();
	}

	const image = new Image();
	image.src = `data:image/jpeg;base64,${picture.image}`;

	return image;
}
