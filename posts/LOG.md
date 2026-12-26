# Published posts

| # | Date | Source | URN | Notes |
|---|------|--------|-----|-------|
| 1 | 2026-10-03 | [01-welcome.md](01-welcome.md) | urn:li:share:7511950344344584192 | launch post; asks "should I open-source it?" |
| 2 | 2026-10-03 | [02-security.md](02-security.md) | urn:li:share:7511950993568489472 | 3 security fixes |
| 3 | 2026-10-03 | [03-open-source.md](03-open-source.md) | urn:li:share:7511952209777975296 | open-source announcement, link card to repo. Reposted to fix "a few days ago" → "Earlier today"; first version urn:li:share:7511951705731710977 deleted |
| 2c | 2026-10-03 | [02-comment-open-source.md](02-comment-open-source.md) | urn:li:comment:(urn:li:share:7511950993568489472,7511952028202344448) | comment on post 2 → repo link |
| 4 | 2026-10-04 | [04-cpu-throttling.md](04-cpu-throttling.md) | urn:li:share:7512364073494343681 | CPU throttling series kickoff (Part 1/5); articles in [cpu-throttling/](cpu-throttling/) — paste manually, API can't create articles |
| 4c | 2026-10-04 | [04-comment-part1.md](04-comment-part1.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512364088664948736) | Part 1 condensed: vCPU classes, quick checks |
| 4c2 | 2026-10-04 | [04-comment-part2.md](04-comment-part2.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512364634528448512) | Part 2/5: compute-bound: real cores + thread sizing |
| 4c3 | 2026-10-04 | [04-comment-part3.md](04-comment-part3.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512364649615400960) | Part 3/5: IO-heavy: medium CPUs |
| 4c4 | 2026-10-04 | [04-comment-part4.md](04-comment-part4.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512364665302171648) | Part 4/5: detect throttling, 5 checks |
| 4c5 | 2026-10-04 | [04-comment-part5.md](04-comment-part5.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512364680238075904) | Part 5/5: decision matrix + cost math |
| 4c6 | 2026-10-04 | [04-comment-part6.md](04-comment-part6.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512365358830395392) | Bonus 6: pod cgroup PromQL (throttle ratio, frozen secs, usage/limit) |
| 4c7 | 2026-10-04 | [04-comment-part7.md](04-comment-part7.md) | urn:li:comment:(urn:li:share:7512364073494343681,7512365373917229056) | Bonus 7: PSI, Go sched latency histogram, eBPF runqlat |
| 5 | 2026-10-04 | [05-aoe-voice.md](05-aoe-voice.md) | urn:li:share:7512451424354512896 | AoE3 offline voice control (Vosk, en+hi), learning by doing |
| 6 | 2026-10-08 | [06-ai-phone-agent-poc.md](06-ai-phone-agent-poc.md) | urn:li:ugcPost:7514028213329793024 | bt-utils AI phone agent POC (HR screening), first post with video (new video_path) |
| 7 | 2026-10-17 | [07-findai.md](07-findai.md) | urn:li:share:7517265778287497216 | findai launch (find -ai), link card to repo; also on X: https://x.com/i/status/2111500093769875868 |
| 8 | 2026-11-08 | (inline, no file) | urn:li:share:7525057139954962432 | LLM opaque thinking cost: ~$10 Opus syllabus run (kube-learner), bigger subscription won't help, monitor internals |
| 9 | 2026-11-12 | [sci-grid-scalp/linkedin.md](sci-grid-scalp/linkedin.md) | urn:li:share:7526499328660594688 | SCI: sell green CNC lots whole, buy back lower; TradeDash chart image; also on X (browser): https://x.com/vikas_avnish/status/2120733850116792821 |
| 10 | 2026-11-14 | [10-workflow-recorder.md](10-workflow-recorder.md) | urn:li:share:7527245129070481408 | claude-workflow-recorder overview (record/extract/replay/fix memory, MCP + ACP agents), sessions.png screenshot; also on X (xtab, reported "failed" but posted): https://x.com/vikas_avnish/status/2121479741098107373; YouTube (narrated, public): https://youtu.be/ReWCtkjXuTs; silent original ELbEdYnXPSU set private |
| 11 | 2026-11-14 | [11-acp-recovery.md](11-acp-recovery.md) | urn:li:share:7527246227441287168 | follow-on to 10: step recovery over ACP (memory first, then local Claude/Codex/any ACP agent, verify, remember), image 11-acp-fix.png; also on X (xtab): https://x.com/vikas_avnish/status/2121480741825695931 |
| 12 | 2026-11-14 | (inline, no file) | urn:li:ugcPost:7527250976462974976 | narrated 2:17 self-healing replay video (~/Videos/workflow-recorder-explainer.mp4, Maya TTS voice-over), links YouTube https://youtu.be/ReWCtkjXuTs + repo; also on X (xtab) with YouTube link: https://x.com/vikas_avnish/status/2121485523705549177 |
| 13 | 2026-11-21 | [13-qpipe.md](13-qpipe.md) | urn:li:share:7529822423966392321 | qpipe from-scratch C+CUDA inference engine: CPU/GPU pipeline, speculative decoding (Qwen3-4B + 0.6B draft), OpenAI API + tool calls, KV reuse; no repo link (private); X via xtab FAILED ("Post button never became enabled"), not reposted yet: [13-qpipe-x.txt](13-qpipe-x.txt) |
| 14 | 2026-11-22 | [14-unified-ai.md](14-unified-ai.md) | urn:li:share:7530140828539895808 | unified enterprise AI direction: qpipe + fact store + context injection + workflow recorder, opener = "find qpipe dir" via memory+workflow; X via API (xtab job 99ba03fd failed "Post button never became enabled"): https://x.com/i/status/2124375674345685442, text [14-unified-ai-x.txt](14-unified-ai-x.txt) |
| 15 | 2026-12-03 | (inline, no file) | urn:li:share:7534280792521351169 | WealthPulse ITI Flexi Cap "bad days" (41% red days, -8.3% worst day, -22% drawdown, 473-day recovery, Direct vs Regular cost); link card mf.servloci.in/explore/f/151377/; repost scheduled 2026-12-10 09:30 (label wealthpulse-bad-days) |
| 16 | 2026-12-03 | (inline, no file) | urn:li:share:7534287549574393856 | tradedash US grid live via Dhan Global Stocks, $5 fractional legs; ANT (Anthropic) 3 round trips +$0.32 net, NVDA 13 legs open from $170; also on X (API): https://x.com/i/status/2128522036582756446 |
| 17 | 2026-12-04 | [17-wealthpulse-ppfas.md](17-wealthpulse-ppfas.md) | urn:li:share:7534512536042422272 | WealthPulse follow-up to 15: Parag Parikh Flexi Cap (44% red days, -4.2% worst day, -11% fall, not yet recovered, Direct gap 0.76%/yr ≈ ₹2,913/lakh) vs ITI; link card mf.servloci.in/explore/f/122640/. Data refreshed after posting (NAVs to 2026-12-03): PPFAS now recovered in 241 days; LinkedIn text edited in place same day (edit_post) with fresh numbers. X (API, fresh data): https://x.com/i/status/2128747222208762355, text [17-wealthpulse-ppfas-x.txt](17-wealthpulse-ppfas-x.txt) |
| 18 | 2026-12-04 | [18-linkedin-mcp-evolution.md](18-linkedin-mcp-evolution.md) | urn:li:share:7534514299147497472 | linkedin-mcp evolution: each tool born from a need (create_post → auth → comments → delete+repost → series-as-comments → hosted → video → x_post → schedule → X extension → edit_post); link card to repo; not on X yet |
| 23 | 2026-12-26 | [23-pi-qwen.md](23-pi-qwen.md) | urn:li:share:7542481679597363200 | Qwen2.5-Coder-0.5B weight shuffle: pi-seeded random dissolve + Euler half-turn rings, mirror reading restores it; text only; not on X |
| 24 | 2026-12-26 | [24-token-spots.md](24-token-spots.md) | urn:li:share:7542546884142350336 | token-spots: frozen Qwen 0.5B routes to functions / fact store / taxonomy, with scores vs original Qwen; link card to repo; not on X |

View: `https://www.linkedin.com/feed/update/<URN>/`
- 2026-12-05 20-wealthpulse-all-in-one: X https://x.com/i/status/2129103132752027718 | LinkedIn urn:li:share:7534868824911904768
- 2026-12-05 21-wealthpulse-loan-compare: X https://x.com/i/status/2129165806051451182 | LinkedIn urn:li:share:7534931498387472385

## Instagram (@bizpowersolution2021)

| Date | Reel | Link | Notes |
|---|---|---|---|
| 2026-12-18 | mf-sip-dips | https://www.instagram.com/reel/DhGEQzaBOpk/ | WealthPulse SIP lab, extra on dips 37/39; source ~/reels/specs, captions ~/reels/captions.json |
| 2026-12-18 | td-private-desk | https://www.instagram.com/reel/DhGEV8IhA-P/ | TradeDash private desk, 7 brokers, own VM |
| 2026-12-18 | mf-bad-days | https://www.instagram.com/reel/DhGEespiKrE/ | PPFAS Flexi Cap 45% red days, -11%, 241 days, Direct 0.74%/yr |
| 2026-12-18 | td-capital-pools | https://www.instagram.com/reel/DhGEju0u_GV/ | TradeDash L1/L2/L3 pools, no martingale |
| 2026-12-18 | mf-loan | https://www.instagram.com/reel/DhGEuowzKTB/ | WealthPulse loan vs funds, 909/1,012 funds |

### Instagram reels v2 (2026-12-19) — music + math-art frames
Original synthesized Indian-rock track, interference-wave/phyllotaxis/spirograph backgrounds. Media at servloci.in/reels/v2/.
- mf-sip-dips https://www.instagram.com/reel/DhH6G05x96z/
- td-private-desk https://www.instagram.com/reel/DhH6NY1h5Ap/
- mf-bad-days https://www.instagram.com/reel/DhH6SONKW4l/
- td-capital-pools https://www.instagram.com/reel/DhH6WfxBgnk/
- mf-loan https://www.instagram.com/reel/DhH6bL8SB3j/
