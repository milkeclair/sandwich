type Bridge = { postMessage: (message: string) => void };

type Entry = { level: "情報" | "エラー"; text: string };
type Log = {
	output?: Bridge;
	recordMoves?: () => void;
	motion?: string;
	viewing: () => boolean;
	isEnabled: boolean;
	entries: Entry[];
};
export const journal: Log & { observers: Set<() => void> } = {
	observers: new Set(),
	viewing: () => false,
	isEnabled: false,
	entries: [],
};
