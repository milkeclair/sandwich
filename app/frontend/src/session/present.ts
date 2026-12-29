import type { Session } from "../sessionState";
import { draw } from "./draw";

const haveCurrentData = 2;
type Frame = Parameters<typeof draw>[1];

function prepare({
	image,
	width,
	height,
}: Pick<Frame, "image" | "width" | "height">) {
	if (
		!width ||
		!height ||
		(image instanceof HTMLVideoElement && image.readyState < haveCurrentData)
	) {
		return;
	}

	// 表示中の canvas はリサイズすると消えるため、移動先の画像を先に別の面に描く。
	const buffer = document.createElement("canvas");
	buffer.width = width;
	buffer.height = height;
	const context = buffer.getContext("2d");

	if (!context || context.isContextLost?.()) {
		return;
	}

	try {
		context.drawImage(image, 0, 0);

		return buffer;
	} catch {
		return;
	}
}

export function present(
	{
		video,
		session,
	}: {
		video: Parameters<typeof draw>[0];
		session: Pick<Session, "switchStart">;
	},
	frame: Frame,
) {
	if (session.switchStart === undefined) {
		draw(video, frame);

		return true;
	}

	const image = prepare(frame);

	if (!image) {
		return false;
	}

	try {
		draw(video, { ...frame, image });
	} finally {
		image.width = 0;
	}

	if (video instanceof HTMLCanvasElement) {
		video.parentElement?.scrollTo(0, 0);
	}

	return true;
}
