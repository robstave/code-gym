# Latency, throughput, and threads

see
https://www.youtube.com/watch?v=f7VsHLk_Z8c


## Latency

Latency is how long one request takes from the client's perspective. If you send a request and receive the response 120 milliseconds (ms) later, its latency is 120 ms.

For the server example below, we’ll assume network travel time is negligible.

### Queueing and intrinsic latency

**Queueing latency** is the time a request spends waiting for a worker thread to start processing it. If all 10 threads are busy when a request arrives and the next thread becomes available 20 ms later, the request has 20 ms of queueing latency.

**Intrinsic latency** is the time it takes to handle the request once a worker starts processing it. In this example, the worker takes 100 ms to finish the request.

```text
Total latency = queueing latency + intrinsic latency
              = 20 ms + 100 ms
              = 120 ms
```

If requests consistently arrive faster than the server can finish them, the queue grows. Each new request waits longer even if processing still takes 100 ms.

## Throughput

Throughput is how much work a system completes per unit of time. For a web server, we usually measure it in requests per second (RPS).

```text
Throughput = completed requests / elapsed time in seconds
           = 600 requests / 10 seconds
           = 60 requests per second
```

Several requests can run at the same time. Each can take 100 ms even when the server finishes 100 requests every second.

## Estimating maximum throughput with threads

Suppose each worker thread handles one request at a time and stays occupied until that request finishes. Use the **average time a request holds a thread**. Time spent waiting for a free thread is outside that interval. Time spent blocking on a database call while holding the thread counts.

```text
Estimated max RPS = worker threads / average seconds per request on a thread
                  = worker threads × 1,000 / average milliseconds per request on a thread
```

For a pool of 10 threads and 100 ms of thread time per request:

1. Convert 100 ms to seconds. Divide by 1,000 to get 0.1 seconds.
2. One thread can finish 1 / 0.1 = 10 requests per second.
3. Ten threads can finish 10 × 10 = **100 requests per second**.

| Worker threads | Average time per request on a thread | Estimated max RPS |
| ---: | ---: | ---: |
| 1 | 100 ms | 10 |
| 10 | 100 ms | 100 |
| 20 | 100 ms | 200 |
| 10 | 50 ms | 200 |

## What limits throughput?

The estimate assumes enough incoming work to keep every thread busy and a steady average processing time. Suppose every request needs one database query and the database can handle only 80 queries per second. The server can then sustain at most **80 requests per second**. Adding more threads can leave more requests waiting for the database, increasing latency.

For CPU-heavy work, the number of CPU cores can limit how many threads execute at once. With asynchronous I/O, a thread can handle other requests while one waits for a response. In that case, several requests can be in flight per thread.

To measure sustainable throughput, gradually increase the request rate in a load test. Look for the highest completion rate that meets your latency and error targets without a growing queue.
