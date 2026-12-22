type Device = { id: string; key: string; binding?: string };
type Video = { resolution: string; fps: number };
type Proof = {
	video?: Video;
	commitment?: string;
	signature: string;
};
type Retry = {
	retry?: { attempt: number; limit: number; seconds: number };
	ready?: boolean;
};
type Envelope = {
	seq: number;
	failed: boolean;
	self: Device;
	devices: (Device & { automatic: boolean; recovery?: boolean })[];
};
type Directory = {
	owned?: (Device & {
		name: string;
		seen: number;
		generation?: string;
		receiver?: boolean;
	})[];
};
type Trust = { automatic: boolean; known: boolean };
export type DeviceReply = Envelope & (Proof | Retry | Directory | Trust);
