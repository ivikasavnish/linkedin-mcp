**I never planned features for my LinkedIn tool. Each one came from something going wrong.**

Two months ago I wrote a small MCP server so Claude could post to LinkedIn from my terminal. It has grown a lot since then, and none of that growth came from a roadmap. Each tool was added the day I needed it:

**3 Oct: create_post.** LinkedIn doesn't render markdown, so the first feature turns **bold** and *italic* into Unicode text that shows up styled in the feed.
**3 Oct, an hour later: an auth key.** Before I made it public, I made sure nobody else could post as me.
**3 Oct: comment_post.** I wanted to add a repo link under an earlier post without changing the post itself.
**3 Oct: delete + repost.** A post said "a few days ago" when it should have said "earlier today", and there was no way to edit it, so I deleted it and posted again. I noted the problem and moved on.
**4 Oct: a series posted as comments.** A five-part CPU throttling write-up was too long for one post, and the API can't publish articles. Each part went in as a comment on the first post.
**4 Oct: hosted multi-user mode.** To let other people use it without running their own server, I added LinkedIn sign-in, API keys and OAuth for Claude connectors.
**8 Oct: video upload.** I had a phone-agent demo to show, and text couldn't do that.
**13 Oct: x_post.** I wanted the same post on X, and the same day it needed automatic token refresh.
**Nov: schedule_posts.** Some posts do better at 9:30 in the morning than at midnight, when I usually finish writing them.
**Nov: a Chrome extension that posts to X.** The X API charges for every post, so the extension posts from my own logged-in browser instead.

**4 Dec (today): edit_post.** I published a fund deep-dive saying a fund "hasn't recovered yet." Then I refreshed the data, and it had recovered: 241 days after its fall. The post was wrong. Deleting it would have lost every reaction, which is the same problem I hit on day one. This time the need was real, so the edit tool took about 30 lines of code. The same fix added a daily data refresh, so the next post won't go out on stale numbers.

Every feature listed above came from something that broke or slowed me down, and none of them came from a roadmap.

That's how I'd build most internal tools: ship the smallest thing that works, use it every day, and add a feature only when you actually run into the missing piece. Note the gaps you can live with, like "can't edit posts" on day one. If a gap keeps coming back, it's worth building.

Open source, MIT:
🔗 https://github.com/ivikasavnish/linkedin-mcp

#MCP #DeveloperTools #BuildInPublic #OpenSource #AI
