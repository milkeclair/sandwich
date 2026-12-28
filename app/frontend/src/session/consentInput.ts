import type { Connection, Session } from "../sessionState";
import { consentKey, type Header } from "../sessionTypes";
import { signInInput } from "./signInInput";

const controlLimit = 65536;

export function confirmConsent(
	connection: Pick<Connection, "current">,
	{ session, video }: { session: Session; video: HTMLCanvasElement },
) {
	function ready() {
		return (
			connection.current === session &&
			!!session.consent &&
			session.channel?.readyState === "open" &&
			session.channel.bufferedAmount <= controlLimit
		);
	}

	const attach = () =>
		signInInput(video, {
			ready,
			send(consentAction) {
				const view = session.consentView;

				if (ready() && view?.shown) {
					session.channel?.send(
						JSON.stringify({
							kind: "consent-input",
							[consentKey]: view.id,
							consentFrame: view.shown,
							consentAction,
						}),
					);
				}
			},
		});

	return ({ [consentKey]: consentId, consentFrame }: Partial<Header>) => {
		const view = session.consentView;

		if (
			!ready() ||
			!view ||
			view.id !== consentId ||
			!consentFrame ||
			consentFrame <= view.shown
		) {
			return;
		}

		session.channel?.send(
			JSON.stringify({
				kind: "consent-shown",
				[consentKey]: consentId,
				consentFrame,
			}),
		);
		view.shown = consentFrame;

		if (!session.stopConsent) {
			session.stopConsent = attach();
			video.focus({ preventScroll: true });
		}
	};
}
