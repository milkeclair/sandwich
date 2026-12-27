import { cancelPreview } from "../monitor/cancelPreview";
import { cancelMove } from "../pointer/cancelMove";
import type { Session } from "../sessionState";
import type { Header } from "../sessionTypes";
import { query } from "./query";
import { statusText } from "./status";

const windowLimit = 8192;
const pictureLimit = 4_194_304;

function validDimension(value: number) {
	return Number.isInteger(value) && value > 0 && value <= windowLimit;
}

function pauseDesktop(session: Session, video: HTMLCanvasElement) {
	session.consent = true;
	session.enabled = false;
	cancelMove(session);
	cancelPreview(session, { shouldNotify: false });
	session.keys?.clear();
	session.drag = undefined;
	session.wheel = undefined;
	session.stopText?.();
	clearTimeout(session.timer);
	video.width = 0;
	video.hidden = false;
	query("#monitor").hidden = true;
	query("#fps").disabled = query("#resolution").disabled = true;
	query("#size").textContent = "";
	statusText("Windows の UAC 確認画面");
}

export function beginConsent(
	session: Session,
	{
		header,
		video,
	}: {
		header: { consent: unknown; width: number; height: number; size: number };
		video: HTMLCanvasElement;
	},
): Header {
	const { consent, width, height, size } = header;
	const { generation, screen } = session;

	if (
		consent !== 1 ||
		!session.active ||
		generation === undefined ||
		screen === undefined ||
		!validDimension(width) ||
		!validDimension(height) ||
		!Number.isInteger(size) ||
		size < 1 ||
		size > pictureLimit
	) {
		throw Error();
	}

	if (!session.consent) {
		pauseDesktop(session, video);
	}

	return {
		consent,
		width,
		height,
		size,
		generation,
		screen,
		count: 1,
		fps: 0,
		encode: 0,
	};
}
