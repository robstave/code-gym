# Key-value (KV) caching

During autoregressive generation, each attention layer can reuse the keys and values computed for earlier tokens. These are model tensors, separate from a document index.

## How it is used

The prompt prefill builds the cache. Each decoding step adds new keys and values and attends to prior positions. A serving engine with prefix caching may also reuse an identical token prefix across compatible requests within an appropriate isolation boundary.

## Design tradeoffs

For standard full attention, approximate bytes per sequence as 2 × layers × tokens × KV heads × head dimension × bytes per element. With 32 layers, 4096 tokens, 8 KV heads, dimension 128 and 2-byte elements, that is 512 MiB. Longer contexts reduce concurrency under a fixed memory budget.

## Interview question

Why can doubling the retrieved context hurt throughput even with KV caching?

[Back to AI engineering](../../../readme.md)
