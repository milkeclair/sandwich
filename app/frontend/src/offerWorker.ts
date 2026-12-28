export function offerWorker(
	dialog: HTMLDialogElement,
	{ title, open }: { title: string; open: () => void },
) {
	if (dialog.open) {
		return;
	}

	open();
	const heading = dialog.querySelector("#cloudTitle");

	if (heading) {
		heading.textContent = title;
	}

	const timeoutMs = 60_000;
	const timer = setTimeout(() => {
		dialog.close();
	}, timeoutMs);
	const stop = () => clearTimeout(timer);
	dialog.addEventListener("close", stop, { once: true });
	dialog.addEventListener("submit", stop, { once: true });
}
