**A small AI model gave wrong answers to 72% of my questions about famous names. I got that down to 3%, without changing its original weights.**

Last time I scrambled an AI model's weights to see where its knowledge lives. This time I asked the opposite: what if the model does not need to hold the knowledge at all?

I took the same small open model (Qwen2.5-Coder-0.5B), froze it, and trained 3.6 million extra parameters on top. Its new job is to read the question and pick a tool:

• "12 + 7 + 30 - 11" → sum, then subtract → 38
• "Who directed Titanic?" → director(Titanic) → James Cameron
• "Is a whale a mammal?" → whale > cetacean > aquatic mammal > placental > mammal → yes
• A founder I made up → "don't know"

Facts come from a store of 706,276 facts (Wikidata, World Bank, GeoNames, WordNet). A tiny scorer with 409 parameters decides whether a match is good enough to answer.

**Scores, on wordings and names not used in training**

Famous facts (right / wrong / don't know)
• Original Qwen: 7 / 72 / 21%
• With lookup: 86 / 3 / 12%

Made-up names, wrong answers
• Original Qwen: 71%
• With lookup: 0%

Lists of 13 to 16 numbers, right
• Original Qwen: 10%
• With lookup and functions: 100%

**What this does not show**
• It is not a smarter model. Qwen answered from memory, mine had a database. That is the point, but it is not a like-for-like contest.
• It covers 29 kinds of fact. On unfamiliar wording it often says "don't know". 3 of the 29 test wordings failed every time.
• My favourite idea, adding typed "spots" (number, date, place…) to each token, is not proven. A twin without them won some of the tests.

Small models do not have to know everything. They have to know where to look, and when to say "I don't know".

Code, weights, fact store and all scores are open. Link below.

#AI #LLM #MachineLearning #OpenSource #Qwen
