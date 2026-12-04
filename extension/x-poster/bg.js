// Polls linkedin-mcp for due xtab jobs and posts each in a small x.com window.
const API = 'http://127.0.0.1:8766';
const TIMEOUT_MIN = 2;

const get = async k => (await chrome.storage.local.get(k))[k];
const sget = async k => (await chrome.storage.session.get(k))[k];

chrome.runtime.onInstalled.addListener(() => chrome.alarms.create('poll', { periodInMinutes: 1 }));
chrome.runtime.onStartup.addListener(() => chrome.alarms.create('poll', { periodInMinutes: 1 }));

chrome.alarms.onAlarm.addListener(a => {
  if (a.name === 'poll') poll();
  if (a.name === 'timeout') finish('', 'timed out after ' + TIMEOUT_MIN + ' min');
});

// Key from Chrome policy (all profiles) wins over one typed in the popup.
const apiKey = async () => (await chrome.storage.managed.get('key').catch(() => ({}))).key || get('key');

async function api(path, body) {
  const key = await apiKey();
  if (!key) throw new Error('no API key set (open the x-poster popup)');
  return fetch(API + path, {
    method: 'POST',
    headers: { Authorization: 'Bearer ' + key, 'Content-Type': 'application/json' },
    body: JSON.stringify(body || {}),
  });
}

async function poll() {
  if (await sget('active')) return; // one post at a time
  try {
    const r = await api('/xtab/next');
    if (r.status === 204) return;
    if (!r.ok) throw new Error('server ' + r.status + ': ' + (await r.text()));
    const job = await r.json();
    await start(job.id, job.text);
  } catch (e) {
    setLast('poll failed: ' + e.message, true);
  }
}

async function start(id, text) {
  const url = 'https://x.com/intent/post?text=' + encodeURIComponent(text);
  // A visible unfocused window, not a background tab: hidden tabs pause rendering.
  const w = await chrome.windows.create({ url, type: 'popup', focused: false, width: 640, height: 720 });
  await chrome.storage.session.set({ active: { id, tabId: w.tabs[0].id, windowId: w.id } });
  chrome.alarms.create('timeout', { delayInMinutes: TIMEOUT_MIN });
}

async function finish(url, error) {
  const job = await sget('active');
  if (!job) return;
  await chrome.storage.session.remove('active');
  chrome.alarms.clear('timeout');
  if (!job.id.startsWith('local-')) {
    try { await api('/xtab/done', { id: job.id, url, error }); }
    catch (e) { error = (error || 'posted') + '; report to server failed: ' + e.message; }
  }
  chrome.windows.remove(job.windowId).catch(() => {});
  setLast(error ? 'failed: ' + error : 'posted ' + (url || '(url unknown)'), !!error);
}

function setLast(msg, bad) {
  chrome.storage.local.set({ last: new Date().toLocaleString() + ' ' + msg });
  chrome.action.setBadgeText({ text: bad ? '!' : '' });
}

chrome.runtime.onMessage.addListener((m, sender, reply) => {
  (async () => {
    const job = await sget('active');
    const mine = job && sender.tab && sender.tab.id === job.tabId;
    if (m.t === 'job?') return reply({ job: !!mine });
    if (m.t === 'result' && mine) await finish(m.url || '', m.error || '');
    if (m.t === 'postNow') {
      if (job) return reply({ error: 'a post is already in progress' });
      await start('local-' + Date.now(), m.text);
    }
    if (m.t === 'pollNow') await poll();
    reply({});
  })();
  return true;
});

chrome.tabs.onRemoved.addListener(async tabId => {
  const job = await sget('active');
  if (job && job.tabId === tabId) finish('', 'post window closed before posting');
});
