# Search Service

Search Service is a Go search engine project designed around configurable index schemas. The repository currently pins the development environment and provides CI. Service implementation is planned.

## Quick start

Clone the repository with its pinned development environment. Your GitHub account needs access to both repositories.

```bash
git clone --recurse-submodules https://github.com/simple-seacher/service.git
cd service
```

Follow the quick start in `.devcontainer/README.md` to configure and open the workspace.

## Intended data flow

Indexing and search are separate flows. Index definitions describe the data the search engine works with.

```mermaid
flowchart LR
    Source[Data source] --> Ingestion
    Ingestion --> Indexing
    Indexing --> Index[(Search index)]
    Query[Search request] --> Retrieval
    Index --> Retrieval
    Retrieval --> Results[Search results]
```

## CI

The `quality` job checks the `.devcontainer` Git submodule configuration on pull requests and pushes to `main`.

## Documentation

- [Search Service documentation](https://github.com/simple-seacher/documentation)
- [Development environment](https://github.com/simple-seacher/devcontainer)
