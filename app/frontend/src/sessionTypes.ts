import type { devices } from "./devices";
import type { createMetrics } from "./performance";
import type { Session } from "./sessionState";
import type { connect } from "./signaling";
import type { Channel as LinuxChannel } from "./viewerTypes";
export type Channel = Pick<LinuxChannel, "readyState" | "send"> & {
	bufferedAmount: number;
	onclose?: RTCDataChannel["onclose"];
	onmessage?: RTCDataChannel["onmessage"] | LinuxChannel["onmessage"];
	binaryType?: string;
};
export type Bridge = { postMessage: (raw: string) => void };
export type Switch = { screen: number; count: number };
export type Display = { screen: number; generation: number };
export type Point = { x: number; y: number };
export type Side = "top" | "bottom" | "left" | "right";
export type Edge = {
	side: Side;
	screen: number;
	span: number;
	offset: number;
	length: number;
};
export type Landing = {
	side: Side;
	screen: number;
	trusted?: boolean;
	placed?: Point;
};
export type Wheel = Point & {
	generation: number;
	time?: number;
	remainder?: number;
	direction?: number;
};
export type Preview = {
	screen: number;
	generation: number;
	id: number;
	started: number;
	timer?: Timer;
	received?: boolean;
	bitmap?: ImageBitmap;
};
export type Totals = {
	requests: number;
	hits: number;
	bytes: number;
	previewMs?: number;
	inputMs?: number;
};
export type Box = { left: number; top: number; width: number; height: number };
export type Wait = {
	session: Session;
	event: PointerEvent;
	target: Landing;
	generation: number;
};
export type Timer = ReturnType<typeof setTimeout>;
export type Device = {
	id: string;
	key: string;
	binding?: string;
	automatic?: boolean;
	recovery?: boolean;
};
export type Owned = Readonly<
	Pick<Device, "id" | "key" | "binding"> & {
		generation?: string;
		name?: string;
		seen: number;
		receiver?: boolean;
	}
>;
export type Resume = { device: Device; local?: string };
export type Previous = Pick<Device, "id" | "key" | "binding"> & {
	until: number;
};
export type Attempt = { role: string; resume?: Resume; cancel?: () => void };
export type Pending = { role: string; timer?: Timer };
export type Plan = {
	attempt: number;
	seconds: number;
	limit: number;
	desktopOnly?: boolean;
};
export type Video = { resolution: string; fps: number };
export type Update = {
	phase: string;
	shouldResume: boolean;
	enabled: boolean;
	requested?: boolean;
	queued?: boolean;
};
export type Wire = ReturnType<typeof connect>;
export type Metrics = ReturnType<typeof createMetrics>;
export type Request = ReturnType<typeof devices>;
export type Change = (
	action: Parameters<Request>[0],
	device?: Device,
) => ReturnType<Request>;
export type Directory = {
	home: HTMLElement;
	request: Request;
	valid: () => boolean;
	reload: () => Promise<void>;
};
type Introduction = {
	type: string;
	nonce: string;
	binding: string;
	device: Device;
	email: string;
	name?: string;
};
type Verification = {
	code: string;
	compare: boolean;
	ready: boolean;
	known: boolean;
	automatic: boolean;
};
type Description = {
	version: string;
	lease: boolean;
	sdp: string;
	signature: string;
};
export type Signal = Readonly<Introduction & Verification & Description>;
type DesktopMessage = {
	id: string;
	kind: string;
	reason?: string;
	host?: string;
	token?: string;
	protocol?: string;
	picture?: { generation: number; image: string; codec?: string };
};
export type DesktopEvent = Readonly<DesktopMessage>;
type VideoHeader = {
	screen: number;
	generation: number;
	video?: number;
	encode: number;
	count: number;
	size: number;
	fps: number;
};
type Format = {
	fineWheel?: boolean;
	edges?: Edge[];
	limit?: number;
	suggested?: number;
	width?: number;
	height?: number;
	codec?: string;
};
export const consentKey = "consentID";

type ConsentHeader = {
	consent?: number;
	[consentKey]?: string;
	consentFrame?: number;
};
type InputHeader = {
	keyPlatform?: string;
	embeddedCursor?: boolean;
	touchOnly?: boolean;
	cursorSync?: boolean;
	relativeMouse?: boolean;
};
type StatusHeader = {
	canPause?: boolean;
	metrics?: unknown;
	stop?: boolean;
	expired?: boolean;
	lost?: boolean;
	preview?: boolean;

	route?: { revision: number; kind: string };
};
export type Header = Readonly<
	VideoHeader & Partial<Format & InputHeader & StatusHeader & ConsentHeader>
>;
