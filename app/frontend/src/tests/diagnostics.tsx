import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, vi } from "vitest";
import { clipboard } from "../clipboard";
import { Diagnostics } from "../Diagnostics";
import { logExport } from "../logExport";
export function diagnostics() {
	beforeEach(() => {
		render(<Diagnostics className="test" />);
		fireEvent.click(screen.getByText("診断ログ"));
		fireEvent.click(screen.getByRole("checkbox"));
	});
	afterEach(() => {
		fireEvent.click(screen.getByRole("button", { name: "クリア" }));
		fireEvent.click(screen.getByRole("checkbox"));
		clipboard();
		logExport();
		cleanup();
		vi.useRealTimers();
		vi.restoreAllMocks();
		vi.unstubAllGlobals();
	});

	return log;
}

function log() {
	return document.querySelector("pre")?.textContent;
}
