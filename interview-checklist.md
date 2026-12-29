# Two-minute interview checklist

**Before solving, say what you think the problem is.** Give the interviewer a chance to correct your assumptions while changing direction is still cheap.

## Walk through a technical problem

1. **Clarify.** What counts as success? Confirm input size, constraints and one example.
2. **Start simple.** Describe a straightforward solution, even a brute-force one. Where does it get expensive?
3. **Improve it.** Pick one bottleneck and explain how your change addresses it.
4. **Name the tradeoff.** “Given ___, I’d choose ___ because ___. The cost is ___. I’d reconsider if ___.”
5. **Check the edges.** Try an empty input, a duplicate or a partial failure. Pick one that could break your approach.
6. **Validate.** Walk through the original example again. Which assumption still needs a test or measurement?

If you need a moment, say what you’re weighing. “I’m checking whether we can afford to keep every key in memory.” When a constraint changes, pause and identify which assumption broke.

## Match the answer to the round

| Round | What to demonstrate | Question to answer aloud |
| --- | --- | --- |
| Coding | Structured reasoning | How do runtime and extra space grow with input size? |
| Technical deep dive | Depth | What did the component actually do, and what simpler alternative did we consider? |
| System design | Architecture and scale | Where does the first bottleneck appear as traffic grows? |
| Behavioral | Trust and ownership | What did I decide, what did I learn, and what did I change afterward? |

For a senior answer, go one step deeper. Explain how you would detect failure in production and recover safely.

## Make performance concrete

- **Backend** — Check tail latency, throughput, memory and concurrency under comparable load.
- **Frontend** — Separate network time and bundle size from rendering and repeated UI updates.
- **Impact** — Give the baseline, change and measured result. If you lack exact numbers, explain what you observed and how you verified it.

Practice example, using hypothetical numbers — “An index cut p95 query latency from 240 ms to 150 ms under the same load. I’d also measure write latency and index size.”

## Debug a production incident

**Compare → isolate → test → change → verify.**

“API p99 doubled after a deploy. I’d compare traces before and after, then separate connection-pool wait time from query execution. If waiting rose, I’d check connection usage and database capacity before enlarging the pool. I’d test one change on a canary and watch p99, errors and database load. If those worsen, I’d roll back.”

## Tell an ownership story

Choose one real mistake. Describe your decision, who it affected, how you helped recover, and the safeguard you added. Give teammates credit and make your own contribution clear.

**Final check** — Would the interviewer know what I’d do first during a 2 a.m. incident, why I’d do it, and how I’d tell whether it worked?

Adapted from [Software Engineering Interview Best Practices — What Actually Gets You Hired](https://codefarm0.medium.com/software-engineering-interview-best-practices-what-actually-gets-you-hired-ea96feb0f2a6) · Codefarm0 on Medium.

[Back to interview prep](README.md#interview-prep)
