// Opens a page in headless Chrome and throws an uncaught error in it, through the
// DevTools protocol (Node.js 24 has WebSocket built in).
// Usage: node tests/dev/throw_in_browser.mjs <url> <message>
import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const [url, message] = process.argv.slice(2);
const chrome = process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const profile = mkdtempSync(join(tmpdir(), 'ia-study-chrome-'));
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
	const send = (method, params = {}) => new Promise((r) => { pending.set(++id, r); ws.send(JSON.stringify({ id, method, params })); });
	await send('Page.enable');
	await send('Page.navigate', { url });
	await sleep(3000); // the SPA mounts and installs the capture
	await send('Runtime.evaluate', { expression: `setTimeout(() => { throw new Error(${JSON.stringify(message)}) }, 0)` });
	await sleep(2000); // the report leaves
	ws.close();
} finally {
	proc.kill();
	await sleep(300);
	rmSync(profile, { recursive: true, force: true });
}
