export function draw(video, { image, width, height, options }) {
	if (video.width !== width || video.height !== height) {
		video.width = width;
		video.height = height;
	}

	video.getContext("2d", options).drawImage(image, 0, 0);
}
