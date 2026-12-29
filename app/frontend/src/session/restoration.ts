import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Video } from "../sessionTypes";

type RestorationOptions = {
	fps: Services["fps"];
	transmit: Services["transmit"];
	resolution: HTMLSelectElement;
	select: (index: number, limit: number) => void;
};

export function restoration({
	fps,
	transmit,
	resolution,
	select,
}: RestorationOptions) {
	return function restore(
		session: Pick<Session, "header" | "screen">,
		settings: Video,
	) {
		if (session.header?.limit === undefined) {
			return;
		}

		resolution.value = settings.resolution;
		fps.value = String(settings.fps);

		if (settings.fps !== session.header.fps) {
			transmit("rate", { fps: settings.fps });
		}

		if (settings.resolution === "auto" || session.screen === undefined) {
			return;
		}

		const limit = Number(settings.resolution);

		if (limit === session.header.limit) {
			transmit("quality", { fixed: true });
		} else {
			select(session.screen, limit);
		}
	};
}
