import type { Session } from "./sessionState";
import type {
	Bridge,
	Channel,
	Header,
	Request,
	Resume,
	Switch,
	Video,
} from "./sessionTypes";

export type FinishOptions = {
	pause?: boolean;
	reconnecting?: boolean;
	level?: "情報" | "エラー";
};
export type Finish = (text: string, options?: FinishOptions) => void;
export type Target = { id?: string; resume?: Resume; shouldVerify?: boolean };
export type Connect = (role: string, target?: Target) => void;
type Start = (role: string, target: Target & { id: string }) => void;
type Transmit = (kind: string, props?: object) => void;
type Activate = (session: Session, target: Switch) => void;
type Retry = (session: Session, reason?: string) => void;
export type View = {
	video: HTMLCanvasElement;
	monitor: HTMLElement;
	zoom: HTMLSelectElement;
	fps: HTMLSelectElement;
};
export type Paint = (
	image: CanvasImageSource,
	info: { width: number; height: number; meta?: VideoFrameCallbackMetadata },
) => void;
export type Controls = {
	video: HTMLCanvasElement;
	transmit: Transmit;
	controlling: (event?: Event) => boolean;
	stale: (event: Event) => boolean;
	platform: string;
};
export type Handlers = {
	resetHome: () => void;
	startListening: (mode?: string) => void;
	waitOnline: (delayMs?: number, shouldVerify?: boolean) => void;
};
export type Host = {
	approve: (session: Session) => void;
	native: (session: Session, kind: string) => void;
};
type Signals = {
	request: Request;
	tray: (mode: string) => void;
	finish: Finish;
	connect: Connect;
	retry: Retry;
	bridge: Bridge;
	platform: string;
};
type Environment = {
	view: View;
	token: string;
	home: HTMLElement;
	updates: HTMLElement;
	actions: Handlers;
	host: Host;
	scale: () => void;
};
type Rendering = {
	activate: Activate;
	restore: (session: Session, settings: Video) => void;
	updateStats: (session: Session) => void;
	adapt: (session: Session, header: Header) => void;
	play: (session: Session) => void;
	watch: (session: Session, event: RTCTrackEvent) => void;
	transmit: Transmit;
};
type Media = {
	describe: (session: Session, sdp: string) => Promise<void>;
	receive: (session: Session, wire: Channel | RTCDataChannel) => void;
	prepare: (session: Session) => void;
	prepareLinux: (session: Session, sdp: string) => void;
	send: (session: Session) => Promise<void>;
};
type Lifecycle = {
	start: Start;
	listen: (session: Session, id: string) => void;
	reconnecting: boolean;
	macCursor?: Bridge;
	handoff?: boolean;
};
export type Services = Readonly<
	View & Signals & Environment & Rendering & Media & Host & Handlers & Lifecycle
>;
