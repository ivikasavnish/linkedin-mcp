// Runs in the page's own JS world: reports the CreateTweet response so the
// extension learns the new post's ID (or X's error message).
(() => {
  const report = j => {
    const id = j && j.data && j.data.create_tweet && j.data.create_tweet.tweet_results &&
      j.data.create_tweet.tweet_results.result && j.data.create_tweet.tweet_results.result.rest_id;
    const error = id ? '' : ((j && j.errors && j.errors[0] && j.errors[0].message) || 'CreateTweet returned no id');
    window.postMessage({ __xposter: 1, id: id || '', error }, location.origin);
  };
  const of = window.fetch;
  window.fetch = async function (input, init) {
    const r = await of.apply(this, arguments);
    const u = typeof input === 'string' ? input : (input && input.url) || '';
    if (u.includes('/CreateTweet')) r.clone().json().then(report, () => {});
    return r;
  };
  const open = XMLHttpRequest.prototype.open;
  XMLHttpRequest.prototype.open = function (m, u) {
    if (String(u).includes('/CreateTweet')) {
      this.addEventListener('load', () => { try { report(JSON.parse(this.responseText)); } catch (e) {} });
    }
    return open.apply(this, arguments);
  };
})();
