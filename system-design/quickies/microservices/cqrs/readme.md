# CQRS

CQRS stands for **Command Query Responsibility Segregation**. It separates operations that change state (commands) from operations that read state (queries). A command expresses an intent, such as `PlaceOrder`; a query asks for information, such as `GetOrderSummary`.

CQRS is an architectural pattern, not a requirement for microservices. It can be used inside a single application or across services. It also does **not** require event sourcing: commands can update a conventional database, and queries can read from that same database.

## How it is used

At its simplest, a codebase has separate command and query handlers while both use the same database. This keeps read behavior from accidentally changing state and lets each side have clear responsibilities.

In a more distributed design, commands update a write model, and changes are published to build one or more read models shaped for specific queries. For example:

1. A `PlaceOrder` command is validated and handled by the order service.
2. The service commits the order and records an `OrderPlaced` event, often using an [outbox pattern](../../messaging-and-data-integration/outbox-pattern/readme.md) to avoid losing the event.
3. A consumer processes the event and updates a read model optimized for order history or customer support.
4. A query reads that model without performing work against the command-side data model.

## When it is applicable

Consider CQRS when reads and writes have substantially different needs: for example, complex read views over data with many write rules, read-heavy workloads that need independent scaling, or query models that combine information for a particular user experience.

It is often unnecessary when an application has straightforward CRUD behavior and one data model serves both reads and writes well.

## Design tradeoffs

- **Independent models can fit their workloads.** The write model can enforce business rules while read models can be denormalized and optimized for queries.
- **Read models can lag.** If updates are asynchronous, a successful command may not appear in query results immediately. The application must tolerate or communicate this eventual consistency.
- **There is more infrastructure and code.** Projections, event delivery, retries, rebuilding read models, and monitoring all need to be designed and operated.
- **Commands need reliable event publication.** Persisting a business update and publishing its event are separate failure points unless coordinated, for example with an outbox.
- **CQRS does not mean every service needs two databases.** Start by separating responsibilities in code; introduce separate models or stores only when the requirements justify their cost.

## CQRS and related patterns

- **Event sourcing** stores a sequence of events as the authoritative history from which state can be rebuilt. CQRS may use event sourcing, but neither pattern requires the other.
- **Sagas** coordinate multi-step business workflows across services. A saga may issue commands and react to events, but it solves workflow coordination rather than read/write separation.
- **Microservices** organize independently deployable services around capabilities. CQRS can complement that architecture, but it is not inherently a microservices pattern.

[Back to concepts](../../readme.md)
