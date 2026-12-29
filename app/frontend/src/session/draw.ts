type DrawOptions = {
	image: CanvasImageSource;
	width: number;
	height: number;
	options?: CanvasRenderingContext2DSettings | undefined;
	timing?: { add: (elapsed: number) => void } | undefined;
};
type Canvas = {
	width: number;
	height: number;
	getContext: (
		kind: "2d",
		options?: CanvasRenderingContext2DSettings,
	) => Pick<CanvasRenderingContext2D, "drawImage"> | null;
};
export function draw(
	video: Canvas,
	{ image, width, height, options, timing }: DrawOptions,
) {
	const start = timing ? performance.now() : 0;

	const context = video.getContext("2d", options);

	if (!context) {
		throw Error();
	}

	if (video.width !== width || video.height !== height) {
		video.width = width;
		video.height = height;
	}

	context.drawImage(image, 0, 0);
	timing?.add(performance.now() - start);
}
