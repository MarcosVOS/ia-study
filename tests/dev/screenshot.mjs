// Opens a page in headless Chrome at 1440 x 900, the size of the Figma frames, optionally
// runs a script in it, and saves a PNG of the viewport, through the DevTools protocol. The
// preload script runs before the page's own, e.g. to hold fetch and show a loading state.
// Usage: node tests/dev/screenshot.mjs <out.png> <url> [<script run after load>] [<preload script>]
// CHROME_PROFILE: a profile directory to reuse and keep, so several runs share a login
// session. Without it each run gets its own throwaway profile, with no cookies.
import { spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const [out, url, script, preload] = process.argv.slice(2);
const chrome = process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const shared = process.env.CHROME_PROFILE;
const profile = shared ?? mkdtempSync(join(tmpdir(), 'ia-study-chrome-'));
if (shared) mkdirSync(shared, { recursive: true });
const port = 9300 + Math.floor(Math.random() * 500);
const proc = spawn(chrome, ['--headless=new', `--remote-debugging-port=${port}`, `--user-data-dir=${profile}`, 'about:blank'], { stdio: 'ignore' });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

try {
	let page;
	for (let i = 0; i < 50 && !page; i++) {
		await sleep(200);
		page = await fetch(`http://127.0.0.1:${port}/json/list`).then((r) => r.json()).then((l) => l.find((t) => t.type === 'page')).catch(() => undefined);
	}
	if (!page) throw new Error('Chrome did not start');
	const ws = new WebSocket(page.webSocketDebuggerUrl);
	await new Promise((r) => ws.addEventListener('open', r, { once: true }));
	let id = 0;
	const pending = new Map();
	ws.addEventListener('message', (e) => {
		const msg = JSON.parse(e.data);
		if (msg.id && pending.has(msg.id)) pending.get(msg.id)(msg);
	});
	const send = (method, params = {}) =>
		new Promise((resolve, reject) => {
			const n = ++id;
			pending.set(n, (msg) => (msg.error ? reject(new Error(`${method}: ${msg.error.message}`)) : resolve(msg.result)));
			ws.send(JSON.stringify({ id: n, method, params }));
		});

	await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
	await send('Page.enable');
	if (preload) await send('Page.addScriptToEvaluateOnNewDocument', { source: preload });
	await send('Page.navigate', { url });
	await sleep(1500);
	if (script) {
		const { exceptionDetails } = await send('Runtime.evaluate', { expression: script, awaitPromise: true });
		if (exceptionDetails) {
			const e = exceptionDetails.exception ?? {};
			throw new Error(`the script threw: ${e.description ?? e.value ?? exceptionDetails.text}`);
		}
		await sleep(1500);
	}
	const { data } = await send('Page.captureScreenshot', { format: 'png' });
	writeFileSync(out, Buffer.from(data, 'base64'));
	ws.close();
} finally {
	// Chrome writes to its profile until it exits; remove the profile only after that.
	await new Promise((r) => {
		proc.once('exit', r);
		proc.kill();
	});
	if (!shared) rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
}
