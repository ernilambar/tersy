const defaults = {
	apiUrl: '',
	username: '',
	password: '',
};

export async function loadSettings() {
	try {
		const res = await fetch('/api/settings');
		if (res.ok) return { ...defaults, ...await res.json() };
	} catch {}
	return { ...defaults };
}

export async function saveSettings(settings) {
	await fetch('/api/settings', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(settings),
	});
}
