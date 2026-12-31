# RAG from ingestion to answer

RAG supplies evidence from an external source when the model answers a question.

## How it is used

For “How do I drain a worker?”, split versioned runbooks into passages. Store text, embeddings, permissions, document version and section links. At query time, search within authorized current documents, select passages and ask the model to cite the steps. If evidence is missing, say so.

## Design tradeoffs

Use it for changing or private knowledge. Track index freshness and propagate deletions. A citation still needs checking against the claim.

## Interview question

The answer cites a retired runbook. Where would you look first?

[Back to AI engineering](../../../readme.md)
