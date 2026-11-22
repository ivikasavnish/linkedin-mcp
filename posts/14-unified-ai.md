Four pieces I built separately this month just clicked into one system.

Today I asked my coding agent: "find the qpipe working dir". It answered in two lookups, with no filesystem scan:
→ memory said ~/qpipe
→ the workflow log confirmed it, with the session cwd, the times and the exact last commands, ready to resume

That small moment is the whole idea. Enterprise AI doesn't need a bigger model. It needs the right context, at the right time, from sources you own.

The stack, all local and all mine:

1️⃣ qpipe: a from-scratch C + CUDA inference engine. OpenAI-compatible API, tool calls, speculative decoding, KV prefix reuse. 4 concurrent slots at ~150 tok/s on one RTX 3060.

2️⃣ Fact store: Wikipedia + Wikidata + RefinedWeb facts in SQLite with a taxonomy, derivation rules ("born in X, which is now in Y") and per-key access scopes. qpipe retrieves the top facts per question.

3️⃣ Context injection: retrieved facts go in as a system turn after the user's message, so the chat history stays a cached KV prefix. Logit bias nudges the model toward the exact entities: names, numbers, dates.

4️⃣ Workflow recorder: every agent session is logged as replayable commands with a cwd, times and the goal. Memory says *what and where*. Workflow says *what was actually done*.

Together:
• the model knows facts it was never trained on
• the agent knows your projects without re-scanning
• every answer traces back to a fact ID or a logged command
• nothing leaves the box

This is the direction: one unified layer where memory, facts, workflow history and inference share the same context pipe. That's what "enterprise AI" should mean: grounded, auditable, owned.

More soon. Next is wiring the workflow logs into the fact store, so past work becomes queryable knowledge.

#AI #LLM #EnterpriseAI #RAG #CUDA #BuildInPublic
