# Repositories live in the domain

The Go code is hexagonal: business logic in `internal/domain/`, general tools in `internal/adapters/`, endpoints in `internal/web/`. Unlike textbook hexagonal, each domain package holds its own repository, including its queries, and uses the adapters as tools. Which kits to fetch and how a kit is saved is knowledge about kits, so putting it in an adapter would leak the domain. Adapters such as `database` and `disk` know nothing about kits, ingest or tags.

## Considered Options

- **Repositories in the adapters, behind interfaces in the domain** (textbook): rejected because knowledge about kits ends up outside the kits domain.
- **An interface for every outside thing**: rejected as more structure than the app needs. Interfaces are added when useful.
