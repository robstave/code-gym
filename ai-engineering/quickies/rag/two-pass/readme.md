# Two-pass retrieval and reranking

The first pass finds plausible candidates quickly. The second spends more computation deciding which passages best answer the question.

## How it is used

Retrieve 50 candidate chunks with hybrid search. Score each query and passage together with a cross-encoder. Remove redundant passages and send up to five that fit the token budget. These counts are starting points.

## Design tradeoffs

Reranking adds latency and cannot recover a passage missing from the candidates. Measure evidence recall at 50 and at five alongside p95 latency.

## Interview question

The right chunk ranks 32nd before reranking and disappears from the final five. Which stage would you investigate?

[Back to AI engineering](../../../readme.md)
