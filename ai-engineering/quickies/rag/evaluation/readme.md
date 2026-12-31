# Evaluating RAG

Evaluate retrieval and answer quality separately so you can locate failures.

## How it is used

Label test questions with supporting passages and expected facts. Include unanswerable questions. If 16 of 20 single-evidence queries retrieve the right passage in the top five, the hit rate at five is 80%. Then check factual correctness, citation support and abstention separately.

## Design tradeoffs

Use the same questions across experiments. Human review catches plausible but unsupported instructions. Rerun generation with known-good evidence to isolate retrieval failures.

## Interview question

Retrieval improves but answers get worse. How would you test for distracting context?

[Back to AI engineering](../../../readme.md)
