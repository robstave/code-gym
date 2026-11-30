# Service discovery

Service discovery is how a caller finds a service without depending on the changing network address of a particular machine or container. It separates a stable service name, such as `inventory`, from the temporary addresses of the instances currently serving it.

## What developers and the platform do

Developers usually configure their application to call a logical service name and set up the platform's discovery resources. The platform or a discovery component tracks which instances are available and routes requests to them. Application code generally should not keep a list of pod or machine IP addresses.

For example, in Kubernetes, a `Deployment` manages a set of pods and a `Service` selects the pods that should receive traffic. The Service provides a stable virtual IP and DNS name while pods can be replaced and their IP addresses change. A pod in the same namespace can usually call a service as `http://inventory:8080`; from another namespace, it can use a qualified name such as `http://inventory.shop.svc.cluster.local:8080`.

Kubernetes DNS resolves the service name, and the cluster's networking data plane routes traffic to eligible service endpoints. Readiness probes help determine whether a pod is ready to receive traffic. Kubernetes does **not** make every application call automatically: developers still configure the destination name, port, protocol, and request behavior. Nor does a Kubernetes Service coordinate a multi-step business workflow such as a saga; it only provides network addressing and routing.

## Common discovery approaches

- **Platform DNS or virtual service address:** The platform exposes a stable name or address and routes requests to instances. Kubernetes Services are a common example. This keeps client code simple.
- **Client-side discovery:** The client queries a registry, gets the available instance addresses, and chooses one itself. This gives clients control over load balancing but requires client libraries to handle registry updates, health, and routing.
- **Server-side discovery:** The client calls a stable proxy or load balancer, which looks up healthy instances and forwards the request. This centralizes routing behavior but adds a network hop and an infrastructure dependency.

The registry can be maintained by a platform, a dedicated system, or service registration code. In Kubernetes, the control plane updates Service endpoints from matching pods; applications commonly consume the stable Service name rather than registering themselves directly.

## When it is useful

Discovery is useful when instances are created, removed, rescheduled, or scaled dynamically; when service addresses differ by environment; or when traffic must be routed only to healthy instances. It is less important for a small, static deployment whose addresses rarely change, though stable names are still often easier to manage than hard-coded IPs.

## Design tradeoffs and operational details

- **Stable names simplify callers**, but a name only answers where to connect; clients still need timeouts, retries where safe, and clear handling for connection failures.
- **Platform-managed discovery reduces application complexity**, but couples the deployment to platform conventions and requires the platform DNS and networking layers to be healthy.
- **Client-side discovery offers routing control**, but distributes complexity into every client and can use stale registry data.
- **Health checks help avoid unhealthy instances**, but poorly designed checks can remove too many instances during a shared dependency outage. Readiness should reflect whether an instance can serve requests, not necessarily whether every downstream dependency is perfect.
- **DNS caching can delay changes** depending on TTLs and client behavior. Do not assume every client immediately sees endpoint updates.
- **A service name is not necessarily a single fixed backend.** Requests may reach different instances, so services should generally avoid relying on in-memory session state unless routing affinity is intentionally configured.

[Back to concepts](../../readme.md)
