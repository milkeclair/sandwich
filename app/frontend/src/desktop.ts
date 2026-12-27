import { video } from "./viewerVideo";

type Picture = { generation: number; image: string; codec?: string };

type Display = {
	protocol?: string;
	next: () => void;
	shown: (generation: number) => void;
	failed: () => void;
};

function draw(
	canvas: HTMLCanvasElement,
	image: CanvasImageSource,
	width: number,
	height: number,
) {
	const context = canvas.getContext("2d");

	if (!context || !width || !height) {
		throw Error();
	}

	if (canvas.width !== width) {
		canvas.width = width;
	}

	if (canvas.height !== height) {
		canvas.height = height;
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
	if (display.protocol === "physical-signin") {
		return signInDesktop(canvas, display);
	}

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

			draw(canvas, image, image.naturalWidth, image.naturalHeight);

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

function signInDesktop(canvas: HTMLCanvasElement, display: Display) {
	const { frame, close: cancel, request } = frames(display);
	const generation = 1;
	const output = video(
		{
			draw(image) {
				if (frame.isClosed) {
					return;
				}
				try {
					draw(canvas, image, image.displayWidth, image.displayHeight);
					if (!frame.generation) {
						frame.generation = generation;
						display.shown(generation);
					}
				} catch {
					failed();
				}
			},
			decoded() {},
			notify() {},
			painted() {
				if (!frame.isClosed) {
					frame.animation = requestAnimationFrame(request);
				}
			},
			failed,
		},
		() => {},
	);
	output.header(
		JSON.stringify({ video: 1, generation, screen: 0, count: 1, codec: "VP9" }),
	);

	function close() {
		cancel();
		output.reset();
	}

	function failed() {
		if (!frame.isClosed) {
			close();
			display.failed();
		}
	}

	function receive(picture: Picture) {
		if (!frame.isWaiting || frame.isClosed) {
			return;
		}
		frame.isWaiting = false;
		try {
			if (picture.generation !== generation || picture.codec !== "VP9") {
				throw Error();
			}
			output.receive({ screen: 0, codec: "video/VP9", value: picture.image });
		} catch {
			failed();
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
