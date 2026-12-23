const ok = 200;

const file =
	/^\/updates\/((?:windows-(?:amd64|arm64)|darwin-(?:amd64|arm64)|linux-amd64|android-arm64)\.(?:bin|txt))$/;

export async function download(
	request: Request,
	service?: Pick<Fetcher, "fetch">,
) {
	const url = new URL(request.url);
	const name = file.exec(url.pathname)?.[1];

	if (!service || !name || url.search || request.method !== "GET") {
		return new Response(null, { status: 404 });
	}
	// 配信側にはファイル名だけを渡す。Access の Cookie やメールアドレスは仲介側で止める。

	const result = await service.fetch(
		new Request(`https://updates.invalid/${name}`, { redirect: "manual" }),
	);

	if (result.status !== ok) {
		return new Response(null, { status: 404 });
	}

	return new Response(result.body, {
		headers: {
			"Cache-Control": "private, no-store",
			"Content-Type": "application/octet-stream",
			"X-Content-Type-Options": "nosniff",
		},
	});
}
