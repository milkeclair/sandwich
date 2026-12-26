export function released(
	drag: { id: number; code: string } | undefined,
	event: Pick<PointerEvent, "pointerId" | "buttons">,
) {
	if (!drag || drag.id !== event.pointerId) {
		return false;
	}
	// 複数ボタンを押すと最後の解放までpointerupが届かない。

	const mask = drag.code === "right" ? 2 : 1;

	return (event.buttons & mask) === 0;
}
