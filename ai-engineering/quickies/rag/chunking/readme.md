# Chunking strategies

A chunk is the unit you index and retrieve. Its boundaries determine which facts travel together.

## How it is used

Start with headings and keep numbered procedures with their warnings. Split oversized sections into token windows, for example 400 tokens with 50 tokens of overlap. For parent-child retrieval, search small chunks and return their enclosing section.

## Design tradeoffs

Fixed windows are simple but may split a procedure. Overlap duplicates text. Semantic splitting uses topic changes to choose boundaries and costs more at ingestion. Compare evidence recall at a fixed context budget.

## Interview question

A warning appears just before the retrieved steps. How would you keep it visible without sending the entire manual?

[Back to AI engineering](../../../readme.md)
