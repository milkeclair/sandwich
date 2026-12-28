import type { Connection, Session } from "../sessionState";
import { draw } from "./draw";
import { statusText } from "./status";

type Prelude = {
	consentResume: number;
	screen: number;
	generation: number;
	image: string;
};

const maxSnapshot = 16_000;
const monitorLimit = 64;

function check(session: Session, header: Prelude) {
	if (
		!session.consent ||
		!session.consentView ||
		header.consentResume !== 1 ||
		!Number.isSafeInteger(header.generation) ||
		header.generation <= (session.generation ?? 0) ||
		!Number.isInteger(header.screen) ||
		header.screen < 0 ||
		header.screen >= monitorLimit ||
		typeof header.image !== "string" ||
		header.image.length < 1 ||
		header.image.length > maxSnapshot
	) {
		throw Error();
	}
}

export async function restoreConsent(
	connection: Pick<Connection, "current">,
	{
		session,
		video,
		header,
	}: { session: Session; video: HTMLCanvasElement; header: Prelude },
) {
	check(session, header);
	session.stopConsent?.();
	session.stopConsent = undefined;
	session.consentView = undefined;
	session.header = undefined;
	session.generation = header.generation;
	session.screen = header.screen;
	session.enabled = false;

	const bytes = Uint8Array.from(atob(header.image), (byte) =>
		byte.charCodeAt(0),
	);
	const snapshot = await createImageBitmap(
		new Blob([bytes], { type: "image/jpeg" }),
	);

	try {
		if (
			connection.current !== session ||
			!session.consent ||
			session.generation !== header.generation ||
			session.channel?.readyState !== "open"
		) {
			return;
		}

		draw(video, {
			image: snapshot,
			width: snapshot.width,
			height: snapshot.height,
		});
		statusText("通常共有に戻しています…");
		session.channel.send(
			JSON.stringify({
				kind: "consent-resumed",
				screen: header.screen,
				generation: header.generation,
			}),
		);
		session.consent = false;
	} finally {
		snapshot.close();
	}
}
