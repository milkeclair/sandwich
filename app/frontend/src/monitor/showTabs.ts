function navigate(event: KeyboardEvent) {
	const tab = event.currentTarget;

	if (!(tab instanceof HTMLButtonElement) || !tab.parentElement) {
		return;
	}

	const group = tab.parentElement;
	const next: Record<string, Element | null> = {
		ArrowLeft: tab.previousElementSibling ?? group.lastElementChild,
		ArrowRight: tab.nextElementSibling ?? group.firstElementChild,
		Home: group.firstElementChild,
		End: group.lastElementChild,
	};

	if (Object.hasOwn(next, event.key)) {
		event.preventDefault();
		const destination = next[event.key];

		if (destination instanceof HTMLElement) {
			destination.focus();
		}
	}
}

function createTab(index: number) {
	const tab = document.createElement("button");
	tab.type = "button";
	tab.role = "tab";
	tab.textContent = String(index + 1);
	tab.setAttribute("aria-label", `モニター ${index + 1}`);
	tab.setAttribute("aria-controls", "display");
	tab.onkeydown = navigate;
	tab.onmousedown = (event) => event.preventDefault();

	return tab;
}

export function showTabs(
	group: HTMLElement,
	{ count, screen }: { count: number; screen: number },
) {
	group.hidden = count <= 1;

	if (group.hidden) {
		group.replaceChildren();

		return;
	}

	if (group.childElementCount !== count) {
		group.replaceChildren(
			...Array.from({ length: count }, (_screen, index) => createTab(index)),
		);
	}

	for (const [index, tab] of Array.from(group.children).entries()) {
		if (!(tab instanceof HTMLButtonElement)) {
			continue;
		}

		const active = index === screen;
		tab.setAttribute("aria-selected", String(active));
		tab.tabIndex = active ? 0 : -1;
		tab.disabled = false;

		if (active) {
			tab.scrollIntoView?.({ block: "nearest", inline: "nearest" });
		}
	}
}
