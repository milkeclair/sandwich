export type Viewer = {
	role: string;
	nonce: string;
	device: { id: string; key: string };
	matched: boolean;
	peer?: { close: () => void };
};
