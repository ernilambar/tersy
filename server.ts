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

const CONFIG_DIR = `${Deno.env.get("HOME")}/.config/nottify`;
const CONFIG_FILE = `${CONFIG_DIR}/settings.json`;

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

async function readSettings(): Promise<Record<string, string>> {
	try {
		return JSON.parse(await Deno.readTextFile(CONFIG_FILE));
	} catch {
		return {};
	}
}

async function writeSettings(data: Record<string, string>): Promise<void> {
	const { apiUrl = '', username = '', password = '' } = data;
	await Deno.mkdir(CONFIG_DIR, { recursive: true });
	await Deno.writeTextFile(CONFIG_FILE, JSON.stringify({ apiUrl, username, password }, null, 2));
}

Deno.serve(async (req) => {
	const { pathname } = new URL(req.url);

	if (pathname === "/api/settings") {
		if (req.method === "GET") {
			return new Response(JSON.stringify(await readSettings()), {
				headers: { "Content-Type": "application/json" },
			});
		}
		if (req.method === "POST") {
			await writeSettings(await req.json());
			return new Response(JSON.stringify({ ok: true }), {
				headers: { "Content-Type": "application/json" },
			});
		}
		return new Response("Method Not Allowed", { status: 405 });
	}

	let assetPath = pathname;
	if (assetPath === "/" || !assetPath.includes(".")) assetPath = "/index.html";

	try {
		return await serveAsset(assetPath);
	} catch {
		try {
			return await serveAsset("/index.html");
		} catch {
			return new Response("Not Found", { status: 404 });
		}
	}
});
