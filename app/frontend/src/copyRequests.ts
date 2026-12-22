export type Bridge = { postMessage: (message: string) => void };
type Requests = {
	desktop?: Bridge;
	sequence: number;
	pending: Map<number, (isSuccessful: boolean) => void>;
};
export const requests: Requests = { sequence: 0, pending: new Map() };
