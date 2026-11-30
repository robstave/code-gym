# Sagas

A saga is a way to coordinate a business operation that spans multiple services, each with its own database. Instead of one distributed transaction, the workflow is a sequence of local transactions. Each service commits its own change and communicates the outcome to the next step.

If a later step cannot complete, the workflow may run compensating transactions to counteract earlier steps. A compensation is a new business action, not a database rollback: it may not perfectly reverse the original action.

## The two coordination styles

Orchestration and choreography are the two common ways to coordinate a saga. They use the same basic idea of local transactions and failure handling, but differ in where the workflow logic lives.

### Orchestration

A central orchestrator keeps track of the workflow and tells each service which action to perform next. Services report success or failure to it.

**Example — order workflow:**

1. The orchestrator asks Inventory to reserve the items.
2. On success, it asks Payments to charge the customer.
3. On success, it asks Orders to confirm the order.
4. If payment fails, it asks Inventory to release the reservation.

**Advantages:** The workflow is explicit, easier to inspect in one place, and can manage timeouts, retries, and compensations consistently.

**Tradeoffs:** The orchestrator adds a component and centralizes workflow logic. It must persist progress and safely resume after failures; it should not be an in-memory coordinator that loses the workflow when it restarts.

### Choreography

There is no central coordinator. Each service performs its local transaction and publishes an event; other services subscribe and decide what to do next.

**Example — the same order workflow:**

1. Orders publishes `OrderPlaced`.
2. Inventory handles it, reserves the items, and publishes `InventoryReserved`.
3. Payments handles that event and publishes `PaymentCharged` or `PaymentFailed`.
4. Orders confirms the order after `PaymentCharged`. On `PaymentFailed`, Inventory handles the failure event and releases the reservation.

**Advantages:** Services are less dependent on a central workflow service, and event-driven steps can be independently deployed.

**Tradeoffs:** The workflow is spread across services and events, making the full flow harder to discover, monitor, and change. Long event chains can create hidden coupling, loops, or difficult failure handling.

## What saga state is

Saga state is the durable record of one workflow instance: which step it has reached, what has succeeded or failed, and enough context to decide what to do next. For an order saga, it might include the saga ID, order ID, current status (`AwaitingPayment`), reserved inventory, retry count, and whether compensation is needed. It is workflow progress, not a copy of every service's business data.

State matters because each step can take place at a different time and a process can restart between steps. When an event arrives or a worker resumes, the system reads the recorded progress and determines whether to continue, retry, compensate, or wait. For example, after a restart the order saga can see that inventory was reserved but payment has not completed, rather than reserving inventory a second time blindly.

In **orchestration**, the orchestrator commonly persists state in its own database, keyed by saga ID. It updates the state as steps complete and uses it to issue the next command. In **choreography**, there may be no single state record: progress is represented by durable events and local service records. For complex flows, a separate process may track or project those events so the overall status can be inspected.

State transitions and messages need careful coordination. If a service updates its local database and then crashes before publishing the next event, progress can stall; an outbox can persist the change and outgoing event together. If a message is delivered again, the handler should use the saga ID and step or message ID to recognize duplicate work. A timeout is also a state transition decision—not proof that the remote action failed—so late responses must be handled safely.

### State-management tradeoffs

- **Centralized orchestration state** makes current progress easy to query and simplifies decisions, but creates a component and database that must be highly available, backed up, and scaled. It also concentrates workflow knowledge.
- **Event-based choreography state** avoids a central coordinator and provides a history of what happened, but reconstructing current status can require consuming or querying events across services. Debugging and changing flows can be harder.
- **Persisting more context** makes recovery and compensation decisions easier, but duplicates data and requires careful schema evolution, privacy controls, and retention.
- **Persisting less context** reduces duplication, but recovery may depend on querying services that are unavailable or whose data has changed.
- **Keeping state only in memory** is simple for a prototype, but loses progress on process restart and is unsuitable for durable workflows.

## Failure handling

- Make each step safe to retry. A message may be delivered more than once, so handlers should be idempotent or deduplicate by operation ID.
- Persist workflow state and the messages needed to continue. An [outbox pattern](../../messaging-and-data-integration/outbox-pattern/readme.md) can help atomically save a local change and its outgoing event.
- Define timeouts and bounded retries for transient failures. Decide what happens when retries are exhausted, including how operators can inspect and resume a workflow.
- Define compensations for business actions that can be counteracted, such as releasing inventory or issuing a refund. Compensation can also fail and must be retried or escalated.
- Track a stable saga or correlation ID across logs, messages, and services so a single workflow can be followed.

## When applicable

Use a saga when a business workflow spans service-owned databases and cannot reasonably use a single local transaction. It is most suitable when the business can tolerate intermediate states and define what to do after each failure.

Avoid introducing a saga merely to split a simple operation across services. If strong, immediate atomicity is essential and the data can live within one service boundary, a local database transaction is simpler.

## Choosing a style

Prefer **orchestration** when a workflow has many steps, branches, timeouts, or compensations and needs a clear owner. Prefer **choreography** for short, straightforward event flows where services can react independently and the overall flow remains easy to understand.

Either style needs durable state, idempotency, observability, and an operational recovery plan. They differ in coordination, not in whether partial progress and failure handling need to be designed.

[Back to concepts](../../readme.md)
