export type Viewer = {
	role: string;
	nonce: string;
	device: { id: string };
	matched: boolean;
	peer?: { close: () => void };
};
