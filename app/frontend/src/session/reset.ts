import type { Handlers, Services } from "../sessionActions";
import { clearCursor } from "./clearCursor";

import { query } from "./query";

export function reset({
	view,
	actions,
	scale,
}: {
	view: Services["view"];
	actions: Handlers;
	scale: Services["scale"];
}) {
	const { video, fps, zoom, monitor } = view;
	query("#rate").hidden = true;
	fps.value = "30";
	query("#quality").hidden = true;
	query("#resolution").value = "auto";
	zoom.value = "100";
	scale();
	clearCursor(video);
	video.width = 0;
	monitor.hidden = true;
	monitor.replaceChildren();
	video.hidden =
		query("#end").hidden =
		query("#waiting").hidden =
		query("#prompt").hidden =
		query("#tools").hidden =
			true;
	actions.resetHome();
}
