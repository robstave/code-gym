# Hybrid search

Lexical search rewards matching terms. Vector search uses embeddings to find similar meanings.

## How it is used

Run both searches for “E104 worker stuck”. [BM25](../bm25/readme.md) keyword search can preserve the error code while vector search finds “consumer stalled”. Merge by chunk ID using reciprocal rank fusion, summing 1 / (60 + rank) across lists where each chunk appears.

## Design tradeoffs

Useful for mixed prose and identifiers. Two indexes add maintenance. Check tokenization of error codes and apply permission filters to both searches.

## Interview question

Why combine ranks when the two engines already return scores?

[Back to AI engineering](../../../readme.md)
