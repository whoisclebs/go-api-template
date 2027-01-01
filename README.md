<p align="center">
  <a href="https://whoisclebs.com/en/"><picture>
    <source media="(prefers-color-scheme: dark)" srcset=".template/logo-dark.svg">
    <img src=".template/logo-light.svg" width="260" alt="whoisclebs">
  </picture></a>
</p>

<h1 align="center">Go REST API template</h1>

<p align="center"><strong>Start an HTTP API in Go with Golpher, structured logs, graceful shutdown and a small container.</strong></p>

<p align="center">
  <a href="https://github.com/whoisclebs/go-api-template/actions/workflows/ci.yml"><img src="https://github.com/whoisclebs/go-api-template/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-2256A5" alt="MIT license"></a>
</p>

<p align="center">
  <a href="https://github.com/new?template_owner=whoisclebs&template_name=go-api-template"><strong>Use this template</strong></a> · <a href="#start">Start</a> · <a href="#what-you-get">What you get</a> · <a href=".template/GUIDE.md">Guide</a> · <a href="https://github.com/whoisclebs/open-source-templates">Other stacks</a>
</p>

## Start

You need the version of [Go](https://go.dev/dl/) in `go.mod`, or any later one. Create the repository with the button above or with the [GitHub CLI](https://cli.github.com/):

```sh
gh repo create my-app --public --clone --template whoisclebs/go-api-template
cd my-app
sh scripts/setup.sh
```

The [setup script](scripts/setup.sh) renames the example, replaces this README with one for your project and deletes itself. On Windows, run it in Git Bash. Then try the project:

```sh
go run .
curl http://localhost:8080/greetings/Ada
```

Commit, push and run `sh scripts/github-settings.sh` to turn on the GitHub settings that a template cannot copy.

## What you get

- **[Golpher](https://github.com/go-golpher/golpher) on top of `net/http`.** The API is an `http.Handler`, so any standard middleware fits. Golpher is pre-v1 and its API may still change.
- **Ready to run in production:** timeouts, JSON logs, a health check and a shutdown that finishes open requests.
- **A distroless image without root**, for x86-64 and Arm64.
- **Tests without a port**, through `httptest`.

## Ready for contributors

- **A clear way in:** [contribution guide](CONTRIBUTING.md), [development guide](docs/development.md), forms for bugs, ideas and questions, and a welcome on the first pull request.
- **Clear rules:** [governance](GOVERNANCE.md), [roadmap](ROADMAP.md), [code of conduct](CODE_OF_CONDUCT.md) and [private security reports](SECURITY.md).
- **Less work for you:** [Release Please](https://github.com/googleapis/release-please) writes the version and the changelog from the pull request titles, Dependabot groups the updates and `main` is protected.
- **Instructions for coding agents** in [AGENTS.md](AGENTS.md).

The [guide](.template/GUIDE.md) explains each workflow and the choices you may want to change.

## Layout

| Path | What it is |
| --- | --- |
| `main.go` | Configuration, server and shutdown |
| `internal/api/` | Routes and their tests |
| `Dockerfile` | Image of the service |

## Contribute

Found a better default? [Open an issue](https://github.com/whoisclebs/go-api-template/issues/new/choose) or read the [contribution guide](CONTRIBUTING.md). Files shared by every stack live in [open-source-templates](https://github.com/whoisclebs/open-source-templates).

## License

[MIT](LICENSE). Projects created from this template can use any license.
