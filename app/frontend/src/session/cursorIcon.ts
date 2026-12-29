const side = 32;
const channels = 4;
const header = 2;
const bytes = side * side * channels + header;
const group = 3;

const encodedGroup = 4;
const length = Math.ceil(bytes / group) * encodedGroup;

function bitmap(raw: string) {
	const image = document.createElement("canvas");
	image.width = side;
	image.height = side;
	const context = image.getContext("2d");

	if (!context) {
		return;
	}

	const pixels = context.createImageData(side, side);

	pixels.data.set(
		Uint8Array.from(raw.slice(header), (byte) => byte.charCodeAt(0)),
	);

	context.putImageData(pixels, 0, 0);

	return image;
}

export function cursorIcon(cursor: HTMLElement, icon: unknown) {
	if (icon === "-") {
		cursor.replaceChildren();
		cursor.style.removeProperty("background");

		return;
	}

	if (typeof icon !== "string" || icon.length !== length) {
		return;
	}

	try {
		const raw = atob(icon);
		const left = raw.charCodeAt(0);
		const top = raw.charCodeAt(1);

		if (raw.length !== bytes || left >= side || top >= side) {
			return;
		}

		const image = bitmap(raw);

		if (image) {
			image.style.transform = `translate(${-left}px,${-top}px)`;
			cursor.style.background = "none";
			cursor.replaceChildren(image);
		}
	} catch {
		// 不正な画像だけを破棄して操作を継続する。
	}
}
