**I turned every weight in an AI model upside down. It spoke gibberish. Then I read it in a mirror, and it was whole again.**

I took a small open model (Qwen2.5-Coder-0.5B, 494 million weights) and asked: what is left if you keep every number but destroy the arrangement?

**Experiment 1: random shuffle, seeded by π**
Prompt: "The universe began"

• 0% moved: "as a single, isolated galaxy. As time passed, the universe expanded…"
• 0.5% moved: still fluent, but 2 + 2 became 5
• 5% moved: "by the term by the first term… at at at at"
• 10% moved: language gone

Same numbers. No world. The knowledge was in the arrangement.

**Experiment 2: Euler's identity, e^(iπ) + 1 = 0**
Treat each weight matrix as a plane with zero at its center. Multiplying by e^(iπ) = −1 sends each weight to the exact opposite point. I turned the rings one by one, from the center outward.

Partway: chaos. Fully turned: still gibberish.

But then I read token IDs from the other end and ran the position rotation backwards, without touching a weight. The original sentence came back. Loss 3.49 vs 3.48 for the original.

Half-turned was chaos. Fully turned was order, seen from the wrong side.

The math is not new: neural networks have known permutation symmetries. And this is one small model, with loss measured on one short text. But watching it happen is something else.

Noise and order can look identical. Sometimes the difference is where you stand.

#AI #LLM #MachineLearning #Mathematics #Qwen
