# BM25 keyword ranking

**Interview shortcut** — Rare words count more. Repetition helps less each time. Length matters.

BM25 ranks documents by the query terms they contain. In a RAG index, each chunk can be a document.

## How it is used

Search for `E104 worker stuck` across 10,000 runbook chunks. Suppose only 12 mention `E104` and 6,000 mention `worker`.

- **Rarity (IDF)** gives a match on `E104` more weight than a match on `worker`.
- **Term frequency** rewards repeated matches with diminishing returns. A higher `k1` lets repetition help for longer.
- **Length normalization** accounts for longer chunks having more chances to match. With equal term counts, a shorter chunk generally scores higher. Setting `b` to zero disables this adjustment.

## Design tradeoffs

Check that the tokenizer preserves the error code. A relevant passage saying only “consumer stalled” shares no terms with the query. Use [hybrid search](../hybrid-search/readme.md) to bring in paraphrases, then [rerank](../two-pass/readme.md) the combined candidates.

## Interview question

Vector search finds similar outages but misses the exact error code. How would you test whether adding BM25 helps?

Compare BM25, vector and hybrid retrieval on the same labeled queries. Track top-five hit rate separately for error codes and plain-language questions.

[Elastic’s worked examples](https://www.elastic.co/blog/practical-bm25-part-2-the-bm25-algorithm-and-its-variables) · [Back to AI engineering](../../../readme.md)
