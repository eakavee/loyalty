# cmd

Cli entrypoints to the Go application. Uses [ffcli](https://github.com/peterbourgon/ff) for argument, flag, and config parsing.
FF provides a flag-first approach to configuration, and command run.

## Usage

```sh
# View command help
go run .

COMMAND
  loyalty

USAGE
  loyalty [FLAGS] <SUBCOMMAND>

SUBCOMMANDS
  migrate    Run DB Migration
  orgscan    Add all organization tasks
  taskscan   Scan all tasks and publish messages to NATS

FLAGS
  -v, --verbose   increase log verbosity
```

```sh
go run . orgscan
go run . taskscan
```

### Run migration

```
COMMAND
  migrate -- Run DB Migration

USAGE
  loyalty migrate [FLAGS]

FLAGS (migrate)
      --database STRING        one of [oolio-loyalty-dev oolio-loyalty-pre-prod oolio-loyalty-prod]
      --organizations STRING

FLAGS (loyalty)
  -v, --verbose                increase log verbosity
```

Examples with flags

**Flags**

```sh
go run . migrate --database oolio-loyalty-dev --organizations 919599ae-2ff5-4ba8-9f02-da2878ed9597,156586fb-d039-473e-a305-3d78a9090e3c
```
