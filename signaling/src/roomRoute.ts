import type { State } from "./connection";

export function roomRoute({
	target,
	handoff,
}: Pick<State["endpoint"], "target" | "handoff">) {
	return handoff ? `${target}:handoff` : target;
}
