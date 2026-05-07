# Scaling Strategy

## Tier 1: 0 - 10k Users
**Focus:** Stability and Cost Efficiency
* **Infrastructure**: 
  * AWS Region: us-east-1 (Single Region).
  * EKS: 3 worker nodes on `t3.medium`.
  * RDS: Single-AZ `db.r6g.large` Postgres 15 backend.
  * Cache: `cache.r6g.medium` single-node Redis structure.
  * Queue: Amazon MSK cluster with 3 brokers on `kafka.m5.large`.
  * Traffic Control: HPA rules relaxed to target modest CPU spikes, mostly fixed pod counts (2 pods per stateless microservice).
  * WebSockets: `websocket-service` relies on 2-3 standard instances. Capacity supports ~20,000 active concurrents natively given Go's goroutine scheduling.
* **Cost Estimate**: ~$2,500/mo.

## Tier 2: 10k - 100k Users
**Focus:** Eliminating single points of failure
* **Infrastructure**: 
  * EKS: Scale to 6 mixed `t3.large`/`t3.medium` worker nodes. Introduce node-group isolations (e.g. Risk nodes separated from UI-facing nodes).
  * RDS: Activate **Multi-AZ enabled** on Primary `db.r6g.large` instance. Insert read replicas to isolate `admin-service` analytical query contention. Add `PgBouncer` to multiplex connections.
  * Cache: Introduce a proper 3-Node Redis cluster setup (`cache.r6g.large`). Fan-out pub/sub is strictly mandated.
  * Traffic Control: Tighten HPA constraints (`targetCPUUtilizationPercentage: 70`). Rate-limiting scaled natively in WAF logic and EKS Ingress properties.
* **Cost Estimate**: ~$6,000/mo.

## Tier 3: 100k - 500k Users
**Focus:** Data Partitioning and Regional Resiliency
* **Infrastructure**: 
  * EKS: Advanced node groups explicitly for memory-heavy (Ledger) vs memory-light (Gateway) elements. Scaling policies aggressive, spanning dozens of pods. 
  * RDS: Vertically scale primary to `db.r6g.2xlarge`. Introduce sharding boundaries/partitioning strategies explicitly on the `transactions` table.
  * Queue: Double Kafka capacity (6 brokers, heavy partitions). Example topics `orders.*` expanded to 12 distinct topic partitions keyed carefully by `UserID` to guarantee ordering without hot-spotting one broker.
  * WebSockets: 10+ identical pods connected to Redis cluster for state. Ingress configuration changed to rely on `ip-hash` / SSL sticky sessions to optimize client disconnect/reconnect jitter.
  * DR / Multi-Region Option: Active-Passive cross-region configuration with Aurora Global replication parameters.
* **Cost Estimate**: ~$20,000+/mo.

---

### Core System Bottlenecks
* **Tier 1 Threats**: Database node failures trigger heavy unhandled downtime because Multi-AZ isn't checked; WebSocket pods disconnected cause mass thundering herd reconnections.
* **Tier 2 Threats**: DB Connection Pooling Exhaustion via thousands of short-lived queries.
* **Tier 3 Threats**: Inability for global ledger state arrays to handle single-threaded inserts. Requires advanced CQRS architectures or batch insertions separated off Kafka ingestion.

### WebSocket Node Mechanics
Goroutines efficiently pack WebSocket bindings. However, pure memory usage on keeping TCP sessions alive caps a single pod context heavily eventually.
Redis Pub/Sub maintains global fanout. If Pod A receives message to user XYZ, but user XYZ is mapped to Pod B, Redis broadcasts ensure the packet lands securely. 
Scaling horizontally avoids fd starvation under sudden heavy load spikes.
