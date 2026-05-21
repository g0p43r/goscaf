# goscaf

`goscaf` is a CLI tool for generating Go service scaffolds.

It creates a clean service layout with Fiber, Uber Fx modules, Docker, Taskfile, and optional GitHub Actions CI. It can also add handlers, services, and repositories to an existing generated project.

## Features

- Generate a new Go REST service.
- Use a clean layout: handler -> service -> repository.
- Generate package-level Uber Fx modules.
- Generate Fiber application bootstrap code.
- Add new handlers, services, and repositories.
- Automatically register added components in the package `fx.go`.
- Avoid overwriting files unless `--force` is provided.

## Installation

Build the binary:

```bash
task build
```

The binary will be created at:

```text
bin/goscaf
```

You can also build it directly:

```bash
go build -o bin/goscaf ./cmd/goscaf
```

## Usage

Create a new service:

```bash
goscaf new auth-service --template rest --layout clean
```

Create a service with selected features:

```bash
goscaf new auth-service --template rest --layout clean --with docker,taskfile,ci
```

The default features are:

```text
docker,taskfile
```

Supported features:

```text
docker
taskfile
makefile
ci
```

## Generated Structure

```text
auth-service/
├── cmd/
│   └── auth-service/
│       └── main.go
├── config/
│   ├── config.go
│   └── fx.go
├── internal/
│   ├── handler/
│   │   └── fx.go
│   ├── service/
│   │   └── fx.go
│   └── repository/
│       └── fx.go
├── pkg/
├── .gitignore
├── Dockerfile
├── Taskfile.yml
├── README.md
└── go.mod
```

If `ci` is enabled, the project also includes:

```text
.github/workflows/ci.yml
```

## Add Components

Run `add` commands from the root of a generated Go project.

Add a handler:

```bash
goscaf add handler user
```

Creates:

```text
internal/handler/user_handler.go
```

And registers it in:

```text
internal/handler/fx.go
```

Add a service:

```bash
goscaf add service user
```

Creates:

```text
internal/service/user_service.go
```

And registers it in:

```text
internal/service/fx.go
```

Add a repository:

```bash
goscaf add repository user
```

Creates:

```text
internal/repository/user_repository.go
```

And registers it in:

```text
internal/repository/fx.go
```

## Uber Fx Modules

Each generated package has a package-level `fx.go` file with a `NewModule` function.

Example:

```go
package config

import "go.uber.org/fx"

func NewModule() fx.Option {
	return fx.Module(
		"config",
		fx.Provide(NewConfig),
	)
}
```

When a component is added, `goscaf` inserts the constructor into the matching module:

```go
func NewModule() fx.Option {
	return fx.Module(
		"handler",
		fx.Provide(NewUserHandler),
		// goscaf:provide
	)
}
```

## Safety

`goscaf` does not overwrite existing files by default.

Use `--force` to allow overwrites:

```bash
goscaf new auth-service --force
goscaf add handler user --force
```

Rules:

- Project names must use lowercase letters, digits, and hyphens.
- Entity names must use lowercase letters, digits, and underscores.
- `add` must be run from a Go project root containing `go.mod`.
- Existing files are not overwritten without `--force`.
- Existing non-empty project directories are not used without `--force`.

## Generated Project Commands

When `taskfile` is enabled, generated projects include:

```bash
task run
task test
task build
```

## Current Support

Supported template:

```text
rest
```

Supported layout:

```text
clean
```
