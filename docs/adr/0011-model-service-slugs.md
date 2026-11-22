# Model services are referenced by a stable slug

Skills, Actions and settings all refer to a model as `service/model ID`. The "service" part is a slug made from the name when the service is created, and it does not change when the service is renamed. These references are written into the user's own skill files, so a rename must not break them.

## Consequences

- A slug cannot be the same as the slug, name or old name of another service. A service name also cannot be the slug or old name of another service.
- On upgrade, the name each service has at that time is recorded as an old name (alias). When resolving, if the slug is not found, we match the old name exactly. The current name does not take part in resolving. When a service is deleted, its old names become invalid and never point to another service.
- The `plugin/` prefix is reserved for plugin models (see [0020](0020-plugin-models-host-sdk.md)). No model service will be given the slug `plugin` again.
