// Clicks Post in the intent composer, only in windows the extension opened.
const sleep = ms => new Promise(r => setTimeout(r, ms));
let sent = false;
const send = (url, error) => { if (!sent) { sent = true; chrome.runtime.sendMessage({ t: 'result', url, error }); } };

chrome.runtime.sendMessage({ t: 'job?' }, r => { if (r && r.job) run(); });

async function run() {
  window.addEventListener('message', e => {
    if (e.source !== window || !e.data || !e.data.__xposter) return;
    send(e.data.id ? 'https://x.com/i/status/' + e.data.id : '', e.data.error);
  });
  let btn = null;
  for (let i = 0; i < 60 && !btn; i++) {
    if (/\/(login|i\/flow\/login)/.test(location.pathname)) return send('', 'not logged in to x.com');
    const b = document.querySelector('[data-testid="tweetButton"]');
    if (b && !b.disabled && b.getAttribute('aria-disabled') !== 'true') btn = b;
    else await sleep(500);
  }
  if (!btn) return send('', 'Post button never became enabled');
  await sleep(1500 + Math.random() * 1500);
  btn.click();
  await sleep(30000);
  send('', 'clicked Post but saw no CreateTweet response in 30s; check your X profile before retrying');
}
