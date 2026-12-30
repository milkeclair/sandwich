import type { playback } from "./audio";
import type { desktop } from "./desktop";
import type {
	Attempt,
	Channel,
	Device,
	Edge,
	Header,
	Landing,
	Metrics,
	Pending,
	Point,
	Preview,
	Previous,
	Resume,
	Side,
	Timer,
	Totals,
	Video,
	Wheel,
	Wire,
} from "./sessionTypes";

type Sound = ReturnType<typeof playback>;
type Input = {
	keys?: Set<string>;
	enabled?: boolean;
	drag?: { id: number; code: string };
	inputSince?: number;
	wheel?: Wheel;
	position?: Point;
	fineWheel?: boolean;
};
type Cursor = {
	embeddedCursor?: boolean;
	touchOnly?: boolean;
	relativeMouse?: boolean;
	fraction?: Point;
	cursorSync?: boolean;
	moveId?: number;
};
type Motion = {
	frame?: number;
	motion?: PointerEvent;
	edges?: Edge[];
	inside?: Point;
	landing?: Landing;
	returnEdge?: { side: Side; until: number; moved: boolean };
};
type Drawing = {
	stall?: Timer;
	rendering?: {
		screen: number;
		generation: number;
		start: number;
		count: number;
	};
	lastDrawn?: number;
	lastRefresh?: number;
};
type Playback = {
	players?: Map<number, HTMLVideoElement>;
	readers?: Map<number, ReadableStreamDefaultReader<VideoFrame>>;
	playing?: HTMLVideoElement;
	metrics?: Metrics;
	settings?: Video;
};
type Preload = {
	preview?: Preview;
	previewSequence?: number;
	preloads?: Totals;
	switchStart?: number;
	route?: { revision: number; name: string };
};
type Identity = {
	token?: string;
	nonce?: string;
	device?: Device;
	email?: string;
	name?: string;
	remote?: string;
	blockReason?: string;
};
type Registration = {
	pending?: boolean;
	exchanging?: boolean;
	registered?: boolean;
	registering?: boolean;
	matched?: boolean;
	sent?: boolean;
};
type Protocol = {
	system?: string;
	protocol?: string;
	desktop?: ReturnType<typeof desktop>;
	closeLogin?: () => void;
	ws?: Wire;
	channel?: Channel | RTCDataChannel;
	peer?:
		| RTCPeerConnection
		| { close: () => void; getStats?: () => Promise<RTCStatsReport> };
};
type Consent = {
	consent?: boolean;
	consentView?: { id: string; shown: number };
	stopConsent?: () => void;
};
type Background = { keeping?: boolean; suspended?: boolean };
type Activity = {
	active?: boolean;
	waiting?: boolean;
	sharing?: boolean;
	login?: boolean;
	challenge?: string;
	stop?: string;
};
type Clipboard = {
	sendOnly?: boolean;
	stopText?: () => void;
};
type Lifecycle = {
	pulse?: Timer;
	stats?: Timer;
	timer?: Timer;
	wait?: Timer;
	halt?: (reason: string) => void;
	viewerRevoked?: () => void;
};
export type Session = Partial<
	Input &
		Cursor &
		Motion &
		Drawing &
		Playback &
		Preload &
		Identity &
		Registration &
		Protocol &
		Activity &
		Background &
		Consent &
		Clipboard &
		Lifecycle &
		Progress
>;
type Progress = {
	screen?: number;
	generation?: number;
	count?: number;
	role?: string;
	header?: Partial<Header>;
	resume?: Resume;
};
type ConnectionState = {
	sound: Sound;
	current?: Session | null;
	deferredCheck?: () => void;
	platform?: string;
	administrative?: boolean;
};
type Reception = {
	pendingRetry?: Pending;
	opening?: Attempt;
	cancelled?: Previous;
	enrollment?: string;
	listening?: boolean;
};
export type Connection = Partial<ConnectionState & Reception>;
