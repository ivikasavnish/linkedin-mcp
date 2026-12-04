const $ = id => document.getElementById(id);
const compose = () => [$('text').value.trim(), $('link').value.trim()].filter(Boolean).join('\n\n');
const status = s => ($('last').textContent = s);

chrome.storage.local.get(['key', 'last'], r => {
  if (r.key) $('key').value = r.key;
  status(r.last || (r.key ? '' : 'Set the API key under Settings.'));
});
chrome.action.setBadgeText({ text: '' });

$('text').oninput = $('link').oninput = () => ($('count').textContent = [...compose()].length + ' chars');
$('save').onclick = () => chrome.storage.local.set({ key: $('key').value.trim() }, () => status('key saved'));
$('poll').onclick = () => chrome.runtime.sendMessage({ t: 'pollNow' }, () => status('checked queue'));
$('post').onclick = () => {
  const text = compose();
  if (!text) return status('nothing to post');
  chrome.runtime.sendMessage({ t: 'postNow', text }, r => status(r && r.error ? r.error : 'posting…'));
};
