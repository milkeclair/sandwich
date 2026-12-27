export function desktopImage(
	picture: { generation: number; image: string },
	generation: number,
) {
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
