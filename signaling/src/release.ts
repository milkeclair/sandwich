declare const SANDWICH_VERSION: string;
export const version =
	typeof SANDWICH_VERSION === "undefined" ? "v0.0.0" : SANDWICH_VERSION;
