# domainry-delivery-sdk

Deployment-neutral contracts for the Domainry Delivery owner module.

- `contract` owns public DTOs, command keys, validation, descriptors, and the Binding interface.
- `modulehost` exposes only host runtime identity, database, dialect, and migration registration.
- `saashost` defines SaaS factory input.
- `remote` is the bounded HTTP client.
- The SDK never imports the `domainry-delivery` implementation repository.

Product, Feature and DeliveryRun instant fields use integer UTC Unix
milliseconds. `target_date` remains a date-only string. The archive Binding
methods save original Feature messages and attachment bytes in Delivery; each
write carries an operation `client_id` and a persistent installation
`device_id`. Callers format instants in the user's timezone.
