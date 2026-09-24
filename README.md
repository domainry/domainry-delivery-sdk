# domainry-delivery-sdk

Deployment-neutral contracts for the Domainry Delivery owner module.

- `contract` owns public DTOs, command keys, validation, descriptors, and the Binding interface.
- `modulehost` exposes only host runtime identity, database, dialect, and migration registration.
- `saashost` defines SaaS factory input.
- `remote` is the bounded HTTP client.
- The SDK never imports the `domainry-delivery` implementation repository.
