const MIME: Record<string, string> = {
	".html": "text/html; charset=utf-8",
	".js": "application/javascript",
	".css": "text/css",
	".json": "application/json",
	".png": "image/png",
	".svg": "image/svg+xml",
	".ico": "image/x-icon",
	".woff2": "font/woff2",
	".woff": "font/woff",
};

function mimeType(path: string): string {
	const ext = path.match(/\.[^.]+$/)?.[0] ?? "";
	return MIME[ext] ?? "application/octet-stream";
}

async function serveAsset(pathname: string): Promise<Response> {
	const url = new URL("./dist" + pathname, import.meta.url);
	const data = await Deno.readFile(url);
	return new Response(data, {
		headers: { "Content-Type": mimeType(pathname) },
	});
}

Deno.serve(async (req) => {
	let pathname = new URL(req.url).pathname;
	if (pathname === "/" || !pathname.includes(".")) pathname = "/index.html";

	try {
		return await serveAsset(pathname);
	} catch {
		// SPA fallback
		try {
			return await serveAsset("/index.html");
		} catch {
			return new Response("Not Found", { status: 404 });
		}
	}
});
