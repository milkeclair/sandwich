type Controls = {
	canvas: HTMLCanvasElement;
	form: HTMLFormElement;
	"#desktopLogin": HTMLDialogElement;
	"#tools": HTMLDetailsElement;
	"#settings": HTMLDetailsElement;
};
type Select = "#fps" | "#zoom" | "#resolution";
type Text =
	| "#nickname"
	| "#code"
	| "#endpoint"
	| "#desktopDomain"
	| "#desktopPassword"
	| "#desktopUser";
type Button =
	| "#saveEndpoint"
	| "#updates"
	| "#installUpdate"
	| "#sound"
	| "#share"
	| "#host"
	| "#verifyHost"
	| "#enroll"
	| "#match"
	| "#reject"
	| "#forget";
type Elements = Controls &
	Record<Select, HTMLSelectElement> &
	Record<Text, HTMLInputElement> &
	Record<Button, HTMLButtonElement>;
export function query<K extends keyof Elements>(selector: K): Elements[K];
export function query(selector: string): HTMLElement;
export function query(selector: string) {
	const element = document.querySelector<HTMLElement>(selector);

	if (!element) {
		throw Error(`表示部品が見つかりません: ${selector}`);
	}

	return element;
}
