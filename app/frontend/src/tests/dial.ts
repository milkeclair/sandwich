import { fireEvent, screen } from "@testing-library/react";
import { device } from "./device";
export async function dial() {
	const code = document.querySelector("#code");
	const join = document.querySelector("#join");

	if (!(code instanceof HTMLInputElement) || !join) {
		throw Error("発信欄がありません");
	}

	fireEvent.change(code, { target: { value: device.id } });
	fireEvent.click(join);
	await screen.findByText("接続中…");
}
