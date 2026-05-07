# Production Launch Checklist

## Pre-launch (Infrastructure) 🏗️
- [ ] VPC + Subnets correctly provisioned across 3 AZs.
- [ ] EKS cluster running (`exchange-prod`), node groups healthy.
- [ ] RDS PostgreSQL Multi-AZ deployed with appropriate instance size (`db.r6g.large`).
- [ ] Redis ElastiCache cluster deployed (1 primary, 2 replicas).
- [ ] MSK Kafka cluster running (3 brokers).
- [ ] ECR repositories created with image mutability set to IMMUTABLE.
- [ ] Secrets injected into AWS Secrets Manager.
- [ ] Valid SSL certificates provisioned via ACM.
- [ ] CloudFront CDN configured with proper origins and cache policies.
- [ ] AWS WAF rules updated (rate limiting, managed rule sets).
- [ ] DNS A/CNAME records mapped correctly to ALB endpoints.
- [ ] Database automatic backups enabled and backup retention configured (7 days).

## Pre-launch (Application Configuration) ⚙️
- [ ] Database schema deployed to latest version and migrations passing.
- [ ] Ledger bootstrap accounts created: `HOUSE_HOT`, `HOUSE_COLD`, `FEES_ACCOUNT`, `INSURANCE_FUND`.
- [ ] Risk parameters set up per market symbol (e.g., Maker/Taker limits).
- [ ] Admin dashboard initial credentials safely injected; no default admin/admin exists.
- [ ] Binance API credentials valid for both Spot and USD-M Futures environments.
- [ ] Hedging rules activated and thresholds set appropriately.
- [ ] Health endpoints for all 11 microservices return `200 OK`.
- [ ] 2FA strictly enforced for all backend operations mapped via `admin-service`.

## Pre-launch (Security Validation) 🔒
- [ ] Subcontractor penetration testing cycle complete / all HIGH and CRITICAL vulnerabilities patched.
- [ ] Active NetworkPolicies properly drop default ingress/egress. Cross-service traffic is strictly limited.
- [ ] IRSA fully configured—no hardcoded long-lived IAM keys found in any `.env` files.
- [ ] WAF rate limiting confirmed dropping excess requests.
- [ ] Dockerfiles validated to ensure no images run as `root`.
- [ ] Security scanners (Trivy overlay) report 0 known CRITICAL CVEs on ECR containers.

## Pre-launch (Observability & Monitoring) 📊
- [ ] All Grafana endpoints loading; PromQL queries fetch viable telemetry.
- [ ] Dashboards confirmed: Service Health, Order Flow, WebSockets/Risk.
- [ ] PagerDuty integrations verified. Incident alarms trigger via Alertmanager routing on simulated failure.
- [ ] Slack `#monitoring` logs normal lifecycle hooks and `#alerts` responds accurately.
- [ ] FluentBit DaemonSets proven to successfully push parseable JSON logs into CloudWatch Logs.
- [ ] Exception trackers/tracing spans correctly report stack traces.

## Pre-launch (Operations & Resiliency) 🚁
- [ ] Validated Runbooks drafted for every single defined Alert rule.
- [ ] On-call rotation established in PagerDuty schedule.
- [ ] Restore pipeline validated (Spin up staging DB snapshot into production-like environment).
- [ ] Load Test parameters met: Tested handling of ~50,000 concurrent sockets on `websocket-service`.
- [ ] Chaos Test performed: Simulating RDS primary failover completes successfully under 60 seconds without massive ledger skew.
- [ ] Rollback pipeline functioning: Can revert arbitrary microservice deployment to `TAG=-1`.

## Go-Live Sequence 🚀
- [ ] Initiate the blue-green environment rollout.
- [ ] Point load balancers at the main cluster.
- [ ] Run production smoke tests directly hitting endpoints: Account registration + KYC mock + mock Deposit + mock Trading matching.
- [ ] Final sign-offs from Ops team reviewing telemetry data over the next trailing hour.
