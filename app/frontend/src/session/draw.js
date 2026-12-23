export function draw(video, { image, width, height, options, timing }) {
	const start = timing ? performance.now() : 0;

	if (video.width !== width || video.height !== height) {
		video.width = width;
		video.height = height;
	}

	video.getContext("2d", options).drawImage(image, 0, 0);
	timing?.add(performance.now() - start);
}
