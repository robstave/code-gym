# Transactional outbox pattern

The transactional outbox pattern stores a business change and an event describing it in the **same database transaction**. A separate relay publishes the event to a message broker. This avoids the "dual write" problem: a database update might succeed while a separate event publish fails, or an event might be published for a transaction that later rolls back.

## How it is used

For example, when a customer places an order:

1. The application starts a SQL transaction.
2. It inserts the order and an outbox row containing an event ID, event type, order ID, and payload.
3. It commits the transaction. Both rows are saved together, or neither is saved.
4. A relay finds pending outbox rows and publishes their events to the broker.
5. After the broker acknowledges a publish, the relay marks the row as published or records its progress. Failed publishes remain eligible for retry.

The outbox table lives in the same database as the business data; writing to two separate databases would not normally give the same atomicity. A relay can poll the table or use [change data capture](../change-data-capture/readme.md) to read committed changes. With CDC, progress is often tracked using a log position rather than marking each row as published.

### Example transaction

The following is illustrative SQL; parameter syntax and transaction commands depend on the database and driver.

```sql
BEGIN;

INSERT INTO orders (id, status)
VALUES (123, 'placed');

INSERT INTO outbox (event_id, event_type, aggregate_id, payload, status)
VALUES ('event-123', 'OrderPlaced', 123, '{"order_id":123}', 'pending');

COMMIT;
```

The transaction does **not** publish the event itself. It makes the order and the intent to publish durable together. The relay publishes later, so consumers may see the event after a delay.

### What happens on failure?

- **Transaction rolls back:** Neither the order nor its outbox event is committed, so the relay has nothing to publish.
- **Relay fails before publishing:** The pending event can be picked up and retried.
- **Relay publishes but fails before recording progress:** The event can be published again. Use a stable event ID and make consumers idempotent or deduplicate their business updates.
- **Broker or consumer is unavailable:** Events can accumulate or be retried. Monitor the backlog and age of pending events, and provide an operational recovery process.

Marking an event as published before the broker acknowledges it can lose the event if publishing fails. Even after an acknowledgment, the relay's progress update is separate, so the pattern normally provides **at-least-once publication**, not automatic exactly-once processing.

## When applicable

Use it when a committed database change must reliably lead to an event, such as notifying other services that an order was placed. Consumers must be able to tolerate asynchronous delivery and possible duplicates.

## Design tradeoffs

The relay adds infrastructure, storage, and delivery delay. Multiple relay workers need a safe claiming or coordination strategy. If event order matters, define the required ordering scope and preserve it in both publishing and consumption; an outbox alone does not guarantee it. Retention and cleanup must not remove events before they are safely processed, and the system needs monitoring for stalled relays and growing backlogs.

[Back to concepts](../../readme.md)
