# Interview training specification

Goal: solve unfamiliar problems aloud, test the result and explain tradeoffs without depending on generated solutions. Use JavaScript for algorithm fluency and Go for backend interviews. Work toward three Go and two JavaScript sessions per five new drills. Reviews and explicit language requests take priority.

## Session formats

- **Daily workout (35 minutes)** — 5 minutes to clarify the contract, 20 to implement, 10 to test and explain.
- **Quick review (15 minutes)** — solve one variation from memory and name the invariant.
- **Mock interview (45 minutes)** — clarify, code and test independently, then debrief. Ask for an alternative design and a failure mode.

## Vast preparation track

These are practice targets based on previous interview recollections, not a prediction of interview content.

| Order | Language | Drill | Evidence of understanding |
| --- | --- | --- | --- |
| 1 | Go | Merge several input channels into one output | Deliver each value once, preserve per-input order, close on completion and handle zero inputs. |
| 2 | JavaScript | Count events by key with Map | Explain duplicates, empty input and runtime. |
| 3 | Go | Fan out jobs to a bounded worker pool | Respect the limit, propagate errors and exit on cancellation. |
| 4 | JavaScript | Longest substring without repeats | Explain window movement and test repeated characters. |
| 5 | Go | Fetch multiple HTTP endpoints | Use local test servers, timeouts and bounded concurrency. |
| 6 | JavaScript | Traverse a dependency graph | Handle cycles and disconnected nodes. |
| 7 | Go | Implement a concurrency-safe cache | Explain synchronization and verify with the race detector. |
| 8 | Go | Mock interview on event processing | Discuss backpressure, graceful shutdown and debugging a stalled pipeline. |

For drill 1 use Merge(inputs ...<-chan int) <-chan int. Assume non-nil inputs eventually close and the caller drains the result. Test duplicate values, empty channels and a slow producer without assuming a global order. Add cancellation as a separate variation.

## Attempt log

training/progress.json is the canonical record. Keep schemaVersion at 1 and append to attempts in session order. Keep earlier attempts when repeating a drill. Use the same exerciseId and language for review variants. A language change starts a separate history.

| Field | Format |
| --- | --- |
| date | Local YYYY-MM-DD on the practice day |
| exerciseId | Stable kebab-case drill name, e.g. go-fan-in |
| language | go or javascript |
| difficulty | easy, medium or hard |
| minutes | Actual elapsed minutes or null if unknown |
| hints | Number of coaching hints or null if unknown |
| result | independent, assisted or incomplete |
| tests | passed, failed or unrun |
| takeaway | One concrete learning point |
| reviewOn | Local YYYY-MM-DD calculated using schedule.md |

Independent requires passing tests, an explanation and no hints or solution help. Assisted means passing with help or unknown independence. Record unfinished, failing or unverified work as incomplete. Never translate a time budget into actual minutes.

## Verification

From the workout directory use `go test -timeout 10s ./...` or `node --test`. Add `go test -race -timeout 20s ./...` for concurrent code when supported. Report any skipped checks. After logging, parse the JSON and check the latest record against the field table and review rules.

A successful first session leaves a runnable exercise, a reviewed attempt and a dated revisit. A second session can choose its task from the saved log. A shared summary can report independent solves, assisted solves, incomplete attempts and due reviews by language. Pages synchronization is manual.
