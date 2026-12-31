# System Design Concepts

> **Every system design choice has a tradeoff.** State the constraint, explain what you gain and what you give up, then say what would change your mind.

“I’d cache the catalog because reads repeat and a minute of staleness is acceptable. That reduces database load at the cost of freshness. At checkout, I’d verify the price against the source of truth.”

## Quick interview hints

| Symptom | Option to consider | Ask next |
| --- | --- | --- |
| Slow reads | Add a [cache](caching/caching-strategies/readme.md). | Do reads repeat? How stale can the data be? |
| Slow writes | Queue work that can wait. | Can we acknowledge receipt before completion? A queue absorbs bursts, but workers still need to keep up. |
| High traffic | Put a [load balancer](performance-and-latency/load-balancing/readme.md) in front of multiple instances. | Is the bottleneck in the app or a shared dependency? |
| Database overloaded by reads | Add a read replica. | Can these reads tolerate [replication lag](databases-and-storage/replication-lag/readme.md)? |
| Large or popular files | Store files in object storage and serve them through a CDN. | Who can access them? How long can edge copies stay cached? |
| Requests fail or hang | Set [timeouts](resilience-and-traffic-management/timeouts/readme.md), limit [retries](resilience-and-traffic-management/retry-backoff-jitter/readme.md) and log request IDs. | Is the failure transient and the operation safe to repeat? |
| Clicked twice, charged twice | [Idempotency keys](messaging-and-data-integration/idempotency-keys/readme.md) | Do retries reuse the same key for the same purchase? |
| Everyone retries at once | [Retry with backoff and jitter](resilience-and-traffic-management/retry-backoff-jitter/readme.md) | How many attempts fit the deadline? |
| One bad message keeps coming back | [Dead-letter queues](messaging-and-data-integration/dead-letter-queues/readme.md) | Who fixes and replays it safely? |
| The order saved, but the event vanished | [Transactional outbox pattern](messaging-and-data-integration/outbox-pattern/readme.md) | Can we save the order and pending event in one transaction? |
| Producers sprint, consumers crawl | [Backpressure](resilience-and-traffic-management/backpressure/readme.md) | Can producers slow down when the queue fills? |
| One client eats all the capacity | [Rate limiting](resilience-and-traffic-management/rate-limiting/readme.md) | Should the quota apply per user or per tenant? |
| One flaky dependency takes down checkout | [Circuit breakers](resilience-and-traffic-management/circuit-breakers/readme.md) | What can checkout safely do while the circuit is open? |
| One cache miss triggers a thousand queries | [Cache stampede protection](caching/cache-stampede-protection/readme.md) | Can concurrent callers share one refresh per key? |
| Two editors, one lost update | [Optimistic locking](databases-and-storage/optimistic-locking/readme.md) | What happens when the version check fails? |
| One shard is melting, the others are bored | [Hot partitions](databases-and-storage/hot-partitions/readme.md) | Which key gets most of the traffic? |
| Fast on average, slow for real users | [p95 and p99 latency](performance-and-latency/percentile-latency/readme.md) | Which endpoint has the longest tail? |
| One request, twelve services, no clue | [Correlation IDs and tracing](observability-and-reliability/correlation-ids-and-tracing/readme.md) | Does the trace survive the queue hop? |

## Authentication and authorization

- [OAuth, OpenID Connect and JWT from login to logout](security/oauth-oidc-jwt/readme.md)

## Performance and latency

- [p95 and p99 latency](performance-and-latency/percentile-latency/readme.md)
- [Tail latency amplification](performance-and-latency/tail-latency-amplification/readme.md)
- [Connection pooling](performance-and-latency/connection-pooling/readme.md)
- [Load balancing](performance-and-latency/load-balancing/readme.md)
- [Write amplification](performance-and-latency/write-amplification/readme.md)
- [Read amplification](performance-and-latency/read-amplification/readme.md)

## Resilience and traffic management

- [Backpressure](resilience-and-traffic-management/backpressure/readme.md)
- [Rate limiting](resilience-and-traffic-management/rate-limiting/readme.md)
- [Load shedding](resilience-and-traffic-management/load-shedding/readme.md)
- [Health checks](resilience-and-traffic-management/health-checks/readme.md)
- [Retry with backoff and jitter](resilience-and-traffic-management/retry-backoff-jitter/readme.md)
- [Circuit breakers](resilience-and-traffic-management/circuit-breakers/readme.md)
- [Bulkheads](resilience-and-traffic-management/bulkheads/readme.md)
- [Timeouts](resilience-and-traffic-management/timeouts/readme.md)
- [Graceful degradation](resilience-and-traffic-management/graceful-degradation/readme.md)

## Databases and storage

- [Reading query plans](databases-and-storage/query-plans/readme.md)
- [Index selectivity](databases-and-storage/index-selectivity/readme.md)
- [Consistent hashing](databases-and-storage/consistent-hashing/readme.md)
- [Sharding keys](databases-and-storage/sharding-keys/readme.md)
- [Hot partitions](databases-and-storage/hot-partitions/readme.md)
- [Replication lag](databases-and-storage/replication-lag/readme.md)
- [Strong vs. eventual consistency](databases-and-storage/consistency/readme.md)
- [Optimistic locking](databases-and-storage/optimistic-locking/readme.md)
- [Pessimistic locking](databases-and-storage/pessimistic-locking/readme.md)
- [Database migrations](databases-and-storage/database-migrations/readme.md)
- [Transactional outbox pattern](messaging-and-data-integration/outbox-pattern/readme.md)

## Messaging and data integration

- [Idempotency keys](messaging-and-data-integration/idempotency-keys/readme.md)
- [Change Data Capture](messaging-and-data-integration/change-data-capture/readme.md)
- [Outbox pattern](messaging-and-data-integration/outbox-pattern/readme.md)
- [Dead-letter queues](messaging-and-data-integration/dead-letter-queues/readme.md)
- [At-least-once delivery](messaging-and-data-integration/at-least-once-delivery/readme.md)
- [Message ordering](messaging-and-data-integration/message-ordering/readme.md)
- [Delivery semantics](messaging-and-data-integration/delivery-semantics/readme.md)

## Caching

- [Caching strategies](caching/caching-strategies/readme.md)
- [Cache eviction policies](caching/cache-eviction-policies/readme.md)
- [Cache invalidation](caching/cache-invalidation/readme.md)
- [Cache stampede protection](caching/cache-stampede-protection/readme.md)

## Observability and reliability

- [SLOs and error budgets](observability-and-reliability/slos-and-error-budgets/readme.md)
- [Correlation IDs and tracing](observability-and-reliability/correlation-ids-and-tracing/readme.md)

## Microservices

- [Service boundaries](microservices/service-boundaries/readme.md)
- [Service discovery](microservices/service-discovery/readme.md)
- [API gateways](microservices/api-gateways/readme.md)
- [Service communication](microservices/service-communication/readme.md)
- [Sagas](microservices/sagas/readme.md)
- [CQRS](microservices/cqrs/readme.md)
