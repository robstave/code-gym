# AI engineering

Use these quickies for interview practice. Try answering each question aloud, then explain how you would test your design.

## Retrieval-augmented generation (RAG)

- [RAG from ingestion to answer](quickies/rag/pipeline/readme.md)
- [Chunking strategies](quickies/rag/chunking/readme.md)
- [BM25 keyword ranking](quickies/rag/bm25/readme.md)
- [Hybrid search](quickies/rag/hybrid-search/readme.md)
- [Two-pass retrieval and reranking](quickies/rag/two-pass/readme.md)
- [Evaluating RAG](quickies/rag/evaluation/readme.md)

## Model inference

- [Key-value (KV) caching](quickies/inference/kv-cache/readme.md)

## Watch and read

- [Study video on YouTube](https://www.youtube.com/watch?v=U4MLQw0UEvA)
- [Elastic · Practical BM25](https://www.elastic.co/blog/practical-bm25-part-2-the-bm25-algorithm-and-its-variables) explains how repetition and document length affect scores.
- [Sentence Transformers · Retrieve and re-rank](https://www.sbert.net/examples/sentence_transformer/applications/retrieve_rerank/README.html) walks through a two-pass search pipeline.
- [Hugging Face · Cache strategies](https://huggingface.co/docs/transformers/en/kv_cache) compares memory and latency tradeoffs for KV caches.
