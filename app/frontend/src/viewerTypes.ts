export type Reply = {
	request?: number;
	id: string;
	kind: string;
	screen: number;
	codec: string;
	value: string;
};
export type Receiver = {
	post: (message: string) => void;
	sign: (sdp: string) => Promise<void>;
	media: Media;
	open: (channel: Channel) => void;
	end: (message: string, kind?: "lost" | "end") => void;
};
export type Media = {
	audio: (packet: ArrayBuffer) => void;
	draw: (
		frame: VideoFrame,
		timing: {
			screen: number;
			generation: number;
			elapsed: number;
			received: number;
		},
	) => void;
};
export type Channel = {
	readyState: string;
	bufferedAmount: number;
	send: (raw: string) => void;
	onmessage?: (event: Record<"data", string>) => void;
};
