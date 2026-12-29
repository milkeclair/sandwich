import { cancelPreview } from "../monitor/cancelPreview";
import { cancelMove } from "../pointer/cancelMove";
import type { Session } from "../sessionState";
import { consentKey, type Header } from "../sessionTypes";
import { clearCursor } from "./clearCursor";
import { query } from "./query";
import { statusText } from "./status";

const windowLimit = 8192;
const pictureLimit = 4_194_304;
const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

function validDimension(value: number) {
	return Number.isInteger(value) && value > 0 && value <= windowLimit;
}

function frameScope(header: Partial<Header>) {
	const { [consentKey]: consentId, consentFrame } = header;

	if (
		typeof consentId !== "string" ||
		!uuid.test(consentId) ||
		typeof consentFrame !== "number" ||
		!Number.isSafeInteger(consentFrame) ||
		consentFrame < 1
	) {
		throw Error();
	}

	return { [consentKey]: consentId, consentFrame };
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
	clearCursor(video);
	video.width = 0;
	video.dispatchEvent(new Event("inputchange"));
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
		header: Partial<Header>;
		video: HTMLCanvasElement;
	},
): Header {
	const { consent, width, height, size } = header;
	const scope = frameScope(header);
	const { generation, screen } = session;

	if (
		consent !== 1 ||
		!session.active ||
		generation === undefined ||
		screen === undefined ||
		typeof width !== "number" ||
		!validDimension(width) ||
		typeof height !== "number" ||
		!validDimension(height) ||
		typeof size !== "number" ||
		!Number.isInteger(size) ||
		size < 1 ||
		size > pictureLimit
	) {
		throw Error();
	}

	if (!session.consentView) {
		session.consentView = { id: scope[consentKey], shown: 0 };
		pauseDesktop(session, video);
	}

	if (session.consentView.id !== scope[consentKey]) {
		throw Error();
	}

	return {
		...scope,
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
