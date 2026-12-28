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
	devices: (Device & {
		name?: string;
		automatic: boolean;
		recovery?: boolean;
		administrative?: boolean;
	})[];
};
type Directory = {
	owned?: (Device & {
		name?: string;
		seen: number;
		generation?: string;
		receiver?: boolean;
	})[];
};
type DeviceName = { nickname: string };
type Trust = { automatic: boolean; known: boolean };
type Recovery = { notice?: string };
export type DeviceReply = Readonly<
	Envelope & Partial<Proof & Retry & Directory & Trust & Recovery & DeviceName>
>;
