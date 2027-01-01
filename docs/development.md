# Development guide

## Set up

You need the version of [Go](https://go.dev/dl/) in `go.mod`, or any later one.

```sh
go run .
curl http://localhost:8080/greetings/Ada
```

## Checks

| Command | What it does |
| --- | --- |
| `go test ./...` | Tests |
| `go vet ./...` | Suspicious code |
| `golangci-lint run` | Lint and format, with [golangci-lint](https://golangci-lint.run/) 2 |
| `docker build -t my-project .` | Container image |

Before opening a pull request, run them all:

```sh
go vet ./... && go test ./... && golangci-lint run
```

## Configuration

The service reads environment variables.

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Port to listen on |
| `HOST` | all interfaces | Address to listen on |

## Layout

| Path | What it is |
| --- | --- |
| `main.go` | Configuration, server and shutdown |
| `internal/api/` | Routes and their tests |
| `Dockerfile` | Image of the service |

## Releases

Maintainers do not edit versions by hand. After each merge, [Release Please](https://github.com/googleapis/release-please) updates a release pull request with the next version and the [changelog](../CHANGELOG.md), from the titles of the merged pull requests. Merging that pull request creates the tag and the GitHub release.

GitHub does not start CI by itself on a pull request opened by a workflow. When the release pull request asks for it, review the changes and choose **Approve workflows to run**.

The release builds the container image for x86-64 and Arm64 and pushes it to the GitHub Container Registry of the repository. It needs no configuration.
