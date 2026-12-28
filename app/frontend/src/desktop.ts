import { desktopImage } from "./desktopImage";
import { draw as drawFrame } from "./session/draw";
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
	options: Parameters<typeof drawFrame>[1],
) {
	if (!options.width || !options.height) {
		throw Error();
	}

	drawFrame(canvas, options);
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
			const image = desktopImage(picture, frame.generation);
			await image.decode();

			if (frame.isClosed) {
				return;
			}

			draw(canvas, {
				image,
				width: image.naturalWidth,
				height: image.naturalHeight,
			});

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

const signInHeader = {
	video: 1,
	generation: 1,
	screen: 0,
	count: 1,
	codec: "VP9",
};

function signInDesktop(canvas: HTMLCanvasElement, display: Display) {
	const { frame, close: cancel, request } = frames(display);
	const { generation } = signInHeader;
	const output = video(
		{
			draw(image) {
				if (frame.isClosed) {
					return;
				}

				try {
					draw(canvas, {
						image,
						width: image.displayWidth,
						height: image.displayHeight,
					});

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
	output.header(JSON.stringify(signInHeader));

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

	const receive = signInReceiver(frame, { output, failed });

	return { receive, close };
}

function signInReceiver(
	frame: ReturnType<typeof frames>["frame"],
	{ output, failed }: { output: ReturnType<typeof video>; failed: () => void },
) {
	return (picture: Picture) => {
		if (!frame.isWaiting || frame.isClosed) {
			return;
		}

		frame.isWaiting = false;

		try {
			if (
				picture.generation !== signInHeader.generation ||
				picture.codec !== signInHeader.codec
			) {
				throw Error();
			}

			output.receive({
				screen: signInHeader.screen,
				codec: "video/VP9",
				value: picture.image,
			});
		} catch {
			failed();
		}
	};
}
