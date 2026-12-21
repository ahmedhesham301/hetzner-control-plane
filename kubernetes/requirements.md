# Cluster Management Package — Requirements

## 1. Project Goal

Build a standalone, reusable Go package responsible for provisioning, initializing, managing, scaling, and monitoring Kubernetes clusters.

The package will initially support K3s on Hetzner Cloud.

It must remain independent of application-specific services so other packages can use it to provision infrastructure for managed services such as PostgreSQL, Redis, Kafka, and RabbitMQ.

The package will use Kubernetes Cluster Autoscaler for worker-node scaling while implementing independent control-plane lifecycle and scaling management.

HashiCorp Vault will be the initial secret-management provider.

## 2. Metadata Storage

1. Provide a storage interface supporting:
   - Save cluster metadata.
   - Get all clusters.
   - Get a cluster by ID.
   - Update cluster metadata.
   - Delete cluster metadata.
2. Persist cluster configuration and desired state.
3. Persist observed cluster state and lifecycle status.
4. Persist control-plane and worker-node metadata.
5. Persist node-pool metadata and relationships.
6. Store infrastructure resource IDs and their relationship to clusters.
7. Support querying clusters by status and labels.
8. Support optimistic concurrency control to prevent conflicting updates.
9. Keep the package independent of the underlying database implementation.
10. Store secret references rather than actual secret values.

## 3. Secret Management — HashiCorp Vault

1. Provide an abstraction for secret storage and retrieval.
2. Implement HashiCorp Vault as the initial secret-management provider.
3. Support AppRole authentication for external applications.
4. Support Vault Agent authentication and token renewal.
5. Support Vault policies and least-privilege access.
6. Support KV v2 for static secrets.
7. Securely store:
   - Hetzner API credentials.
   - K3s server and agent joining tokens.
   - Kubernetes API credentials.
   - Cluster administrative credentials.
   - Other infrastructure credentials.
8. Support secret versioning.
9. Support credential rotation and revocation.
10. Support secret expiration and leasing where applicable.
11. Support Vault PKI for certificate issuance and management.
12. Support dynamic database credentials through Vault's database secrets engine where supported.
13. Keep Vault-specific implementation details separate from domain logic.
14. Support secure communication with Vault using TLS.
15. Ensure secrets are never exposed through logs, errors, metadata responses, or application metrics.
16. Support Vault unavailability and recovery without corrupting cluster state.
17. Keep the implementation extensible to additional secret-management providers.

## 4. Authentication and Credential Management

1. Provide an interface for generating and retrieving credentials.
2. Support generating K3s node-joining credentials.
3. Support retrieving Kubernetes API access credentials.
4. Support retrieving cluster connection information, including:
   - Kubernetes API endpoint.
   - Cluster CA certificate.
   - Authentication configuration.
   - Kubeconfig.
5. Support credential rotation and revocation where applicable.
6. Separate cluster administration credentials from consumer access credentials.
7. Integrate credential storage and retrieval with Vault.
8. Avoid storing sensitive credentials as ordinary plaintext metadata.

## 5. Cluster Lifecycle Management

1. Create clusters.
2. Delete clusters.
3. Retrieve cluster information.
4. List available clusters.
5. Update cluster configuration.
6. Retrieve cluster health and status.
7. Support cluster initialization and bootstrapping.
8. Support retrieving cluster connection information.
9. Track cluster lifecycle transitions.
10. Support failed provisioning recovery.
11. Support graceful cluster deletion and infrastructure cleanup.
12. Support different cluster configurations, including standalone and highly available clusters.
13. Design the package to support additional Kubernetes distributions in the future.

## 6. Control-Plane Management

1. Support provisioning one or multiple control-plane nodes during initial cluster creation.
2. Support configuring the desired number of control-plane nodes.
3. Support deploying a highly available K3s control plane.
4. Support K3s embedded etcd for highly available clusters.
5. Support an external datastore configuration as a future option.
6. Initialize the first control-plane node before joining additional control-plane nodes.
7. Support joining additional K3s server nodes to an existing cluster.
8. Support scaling control-plane nodes up and down independently of worker nodes.
9. Support adding and removing control-plane nodes from existing clusters.
10. Ensure control-plane scaling operations maintain etcd quorum.
11. Validate the desired control-plane node count against the selected datastore configuration.
12. Support safe etcd membership changes when adding or removing control-plane nodes.
13. Prevent control-plane removal when it would compromise cluster availability or etcd quorum.
14. Support graceful control-plane node removal.
15. Support health checks before and after control-plane scaling operations.
16. Support control-plane node replacement when a node becomes unhealthy.
17. Support configuring a stable Kubernetes API endpoint.
18. Support configuring a load balancer or fixed registration address for highly available clusters.
19. Ensure API endpoint certificates include the appropriate endpoint addresses.
20. Support configuring node roles and scheduling behavior.
21. Store control-plane node metadata and infrastructure resource IDs.
22. Keep control-plane scaling independent of Kubernetes Cluster Autoscaler.

### Control-plane configuration modes

- **Standalone:** One control-plane node for non-HA clusters.
- **HA embedded etcd:** Three or more control-plane nodes, using an odd number of etcd members.
- **HA external datastore:** Two or more control-plane nodes connected to an external datastore.

### Control-plane scaling requirements

- Allow creating a cluster with multiple control-plane nodes through one provisioning request.
- Allow increasing the control-plane node count of an existing HA cluster.
- Allow decreasing the control-plane node count of an existing HA cluster.
- Support explicit migration from a standalone cluster to an HA configuration where supported.
- Validate scaling operations against the datastore and quorum requirements.
- Perform membership changes in a safe sequence.
- Update the API load balancer or registration endpoint when control-plane membership changes.

## 7. Node and Node-Pool Management

1. Support creating and deleting worker nodes.
2. Support retrieving node information.
3. Support listing nodes belonging to a cluster.
4. Support multiple worker-node pools.
5. Support configuring each node pool independently.
6. Allow configuring:
   - Server type.
   - Datacenter/location.
   - Minimum node count.
   - Maximum node count.
   - Initial desired node count.
   - Node labels.
   - Node taints.
   - Network configuration.
   - Operating-system image.
7. Support multiple server types within the cluster.
8. Support configurable server-type selection and fallback policies.
9. Handle unavailable server types:
   - If only one server type is configured, log the failure and return an actionable error.
   - If multiple server types are configured, attempt an eligible alternative according to the configured selection policy.
10. Distinguish capacity-related failures from authentication, configuration, and other non-recoverable failures.
11. Record the selected server type and infrastructure resource ID for every node.
12. Support node replacement when a node becomes unhealthy.
13. Support graceful node draining before deletion.
14. Keep worker-node pools separate from control-plane node management.

## 8. Node Initialization and Kubernetes Integration

1. Generate cloud-init configurations for control-plane and worker nodes.
2. Install and configure K3s servers.
3. Install and configure K3s agents.
4. Configure worker nodes to join the existing control plane.
5. Configure additional control-plane nodes to join an existing K3s cluster.
6. Securely provide node-joining credentials through Vault.
7. Configure the required networking and firewall rules.
8. Install and configure required node components.
9. Verify that provisioned nodes successfully register with Kubernetes.
10. Verify that newly registered nodes become Ready.
11. Handle failed node initialization and joining.
12. Support retrying failed initialization operations.
13. Support removing nodes from Kubernetes before deleting their infrastructure resources.

## 9. Cluster Autoscaler Integration

The package must integrate with Kubernetes Cluster Autoscaler instead of implementing its own worker-node autoscaling algorithm.

1. Support configuring Cluster Autoscaler for the cluster.
2. Support the Hetzner Cloud provider integration.
3. Configure autoscaling for worker-node pools only.
4. Configure minimum and maximum node counts for each worker-node pool.
5. Support multiple node pools with different server types and locations.
6. Support configuring the autoscaler expansion strategy.
7. Support worker-node scale-up when Pods cannot be scheduled.
8. Support worker-node scale-down when nodes are underutilized and their workloads can be safely rescheduled.
9. Respect Kubernetes scheduling constraints and PodDisruptionBudgets through Cluster Autoscaler.
10. Support configuring scale-down behavior and applicable cooldown periods.
11. Provide the autoscaler with the required Kubernetes API credentials.
12. Provide the autoscaler with the required Hetzner API credentials through Vault.
13. Support monitoring autoscaler health and operation status.
14. Prevent multiple scaling mechanisms from independently managing the same worker-node pools.
15. Ensure control-plane nodes are not managed as worker nodes by Cluster Autoscaler.
16. Allow Cluster Autoscaler to run outside Kubernetes as an independent process or container.
17. Do not require the control plane or autoscaler to run as Kubernetes workloads.

## 10. Kubernetes API Client

1. Provide an abstraction for communicating with the Kubernetes API.
2. Use client-go for Kubernetes API communication.
3. Support connecting to clusters from outside Kubernetes.
4. Support kubeconfig-based authentication.
5. Support TLS verification using the cluster CA certificate.
6. Support configurable API endpoints.
7. Support retrieving cluster resources.
8. Support listing and watching Nodes, Pods, and other required resources.
9. Support monitoring control-plane and worker-node health.
10. Keep Kubernetes API communication independent of Hetzner-specific implementations.

## 11. Infrastructure Provider Integration

1. Provide an interface for infrastructure providers.
2. Initially implement a Hetzner Cloud provider.
3. Support creating, retrieving, updating, and deleting cloud servers.
4. Support checking server-type availability.
5. Support retrieving server and infrastructure resource information.
6. Support managing server locations and networking.
7. Support configuring firewalls.
8. Support load balancer management.
9. Support provider-specific error classification.
10. Keep provider-specific functionality separate from cluster orchestration.
11. Design the provider interface to support additional cloud providers in the future.

## 12. Reliability and Operation Management

1. Infrastructure operations must be idempotent.
2. Support asynchronous, long-running provisioning operations.
3. Track operation status and progress.
4. Support configurable retry policies.
5. Implement exponential backoff with jitter where appropriate.
6. Handle partial provisioning failures.
7. Prevent duplicate resource creation during retries.
8. Support operation timeouts and cancellation.
9. Support graceful shutdown.
10. Recover interrupted operations after application restarts.
11. Implement cleanup and compensation for failed provisioning operations.
12. Prevent conflicting operations from modifying the same cluster simultaneously.
13. Support optimistic concurrency control and appropriate locking.
14. Distinguish between transient and permanent errors.
15. Ensure failed control-plane operations can be recovered without corrupting etcd membership.
16. Support recovery from partial control-plane provisioning and removal.
17. Support safe recovery when Vault or an infrastructure provider is temporarily unavailable.

## 13. Observability

1. Provide structured logging.
2. Support configurable log levels.
3. Expose Prometheus metrics.
4. Track cluster and node lifecycle operations.
5. Track control-plane provisioning and scaling operations.
6. Track worker provisioning and deletion failures.
7. Track Cluster Autoscaler health and activity.
8. Track operation duration.
9. Expose health-check endpoints.
10. Support recording cluster lifecycle events.
11. Track etcd and control-plane health where applicable.
12. Ensure sensitive information is never included in logs or metrics.

## 14. Security and Networking

1. Support private networking between the control plane, worker nodes, Vault, and external controller.
2. Support secure access to the Kubernetes API.
3. Restrict API access through firewall rules.
4. Enforce TLS verification.
5. Follow the principle of least privilege.
6. Support separate credentials for infrastructure and Kubernetes API access.
7. Integrate with Vault for secure credential storage and retrieval.
8. Validate cluster and node configuration before provisioning.
9. Avoid exposing administrative credentials to consumers of the package.
10. Support secure communication between control-plane nodes.
11. Ensure etcd communication is restricted to authorized cluster members.
12. Protect the Kubernetes API endpoint and load balancer.

## 15. Extensibility and Reusability

1. The package must remain independent of managed-service implementations.
2. Expose public interfaces for cluster lifecycle management.
3. Allow other packages to retrieve cluster connection information.
4. Allow consumers to discover available clusters.
5. Support cluster labels and metadata for identifying cluster ownership and purpose.
6. Keep infrastructure providers interchangeable.
7. Keep storage implementations interchangeable.
8. Keep secret-management implementations interchangeable.
9. Keep Kubernetes distribution-specific functionality isolated.
10. Avoid exposing internal implementation details through the public API.
11. Provide stable interfaces for future managed-service integrations.
12. Support independent control-plane and worker-node configuration.
13. Allow other packages to request clusters with different control-plane and worker-node configurations.

## 16. Future Enhancements

These are not necessarily part of the initial implementation but should be considered in the architecture.

1. Additional Kubernetes distributions.
2. Additional infrastructure providers.
3. Cluster upgrades.
4. Cluster backup and recovery.
5. Automated control-plane failure recovery.
6. Advanced node-pool scheduling and selection policies.
7. Advanced control-plane scaling and replacement policies.
8. External datastore provisioning and management.
9. Integration with additional secret-management providers.
10. More advanced Vault secrets-engine integrations.
11. Cluster templates.
12. Multi-region cluster management.

---

# Initial Implementation Scope

The first version should focus on:

1. Hetzner Cloud integration.
2. Metadata storage interfaces.
3. HashiCorp Vault integration.
4. Cluster creation with configurable control-plane node counts.
5. Single-server and HA K3s cluster configurations.
6. Control-plane initialization and joining through cloud-init.
7. Control-plane scaling and safe membership management.
8. Kubernetes API connectivity from outside the cluster.
9. Worker-node pool management.
10. Worker initialization and registration.
11. Hetzner Cluster Autoscaler integration.
12. Multiple worker server types and node pools.
13. Configurable minimum and maximum worker counts.
14. Node health and lifecycle tracking.
15. Idempotent operations and failure recovery.
16. Structured logging and Prometheus metrics.
17. Cluster deletion and infrastructure cleanup.

# Initial Acceptance Criteria

The first version is considered functional when:

1. A standalone K3s cluster can be created with one control-plane node.
2. An HA K3s cluster can be created with multiple control-plane nodes in one provisioning request.
3. Additional control-plane nodes can join an existing cluster.
4. Control-plane nodes can be added and removed through controlled scaling operations.
5. Control-plane scaling operations preserve datastore quorum and validate supported configurations.
6. A stable Kubernetes API endpoint remains available during supported control-plane membership changes.
7. The cluster API can be accessed securely from an external application.
8. Worker-node pools can be configured with minimum and maximum sizes.
9. Worker nodes can be provisioned and join the cluster.
10. Cluster Autoscaler can manage the configured worker-node pools.
11. Pending workloads can trigger worker-node scale-up.
12. Eligible underutilized workers can be removed through scale-down.
13. Multiple worker-node pools can be configured.
14. Unavailable server capacity is handled and reported correctly.
15. Failed provisioning operations can be retried without creating duplicate resources.
16. Cluster and node metadata can be persisted and retrieved.
17. Sensitive credentials are managed through Vault rather than ordinary metadata storage.
18. Credentials can be retrieved securely when provisioning and management operations require them.
19. Cluster deletion cleans up associated infrastructure resources.
20. The package can provide connection information to another application or package without exposing internal implementation details.

# Initial Architecture Principles

- Use Hexagonal Architecture (Ports and Adapters).
- Keep business logic independent of infrastructure providers.
- Use interfaces for metadata storage, infrastructure providers, secret management, credential management, and Kubernetes API communication.
- Use desired-state and observed-state models.
- Design lifecycle operations around reconciliation.
- Use state machines for resource lifecycle management.
- Use idempotent operations.
- Delegate worker-node autoscaling to Kubernetes Cluster Autoscaler.
- Manage control-plane scaling independently of Cluster Autoscaler.
- Treat control-plane membership changes as coordinated operations with datastore quorum protection.
- Use HashiCorp Vault as the initial secret-management backend.
- Keep Vault independent of the clusters managed by this package.
- Keep control-plane provisioning separate from worker-node scaling.
- Keep the package independent of managed database and message-queue implementations.