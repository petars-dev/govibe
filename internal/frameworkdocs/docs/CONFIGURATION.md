# GoVibe Configuration

## Declaring settings

Declare application settings in Go. Import `github.com/petars-dev/govibe/config` and set
the following field on `govibe.App`.

```go
Settings: config.Settings{
    config.String("shop.currency", "SHOP_CURRENCY", "EUR"),
    config.Int("shop.page_size", "SHOP_PAGE_SIZE", 20),
    config.Bool("shop.enabled", "SHOP_ENABLED", true),
    config.RequiredString("shop.api_key", "SHOP_API_KEY"),
},
```

The framework supplies its own declarations from its embedded `config/defaults.yml`. Each boot starts with defaults,
applies optional external YAML, then applies nonempty environment variables. No shell setup is required.
For example, the following file sets the currency to USD unless SHOP_CURRENCY is set to a nonempty value.

```yaml
server:
  port: "9000"
shop:
  currency: USD
  api_key: "example-only"
```

A built app reads `env.yml` beside its executable. A dev build also checks the project root if the
file is absent beside the executable. For another file, use `./shop --config /etc/shop/settings.yml serve`
or set `App.ConfigFile`. Explicit files must exist. With plain `go run .` the executable is temporary,
so use `go run . --config env.yml` or `make dev`. Restart after changing values. Rebuild after changing declarations.

YAML contains literal scalars. Quote strings like "001". Use String, Bool, Int or Float64 for typed defaults.
RequiredString rejects a missing or empty value at startup. Help and offline inspection can run without secrets.
Unknown keys, duplicate declarations and invalid types fail startup. Keep deployment files out of version control.
Read settings with `rt.Config.String("shop.currency")`, `rt.Config.Get("shop.page_size")` or
`rt.Config.Unmarshal("shop", &cfg)`. Tests can call `settings.Resolve(reader)`.

## The framework's keys
| Key | Environment | Default | Meaning |
| --- | --- | --- | --- |
| `env` | `APP_ENV` | `local` | `local`, `dev`, `staging` or `prod`/`production`; production never mounts the dev tools and serves embedded assets |
| `root` | `GOVIBE_ROOT` | (empty) | the application's root directory; empty finds the nearest directory with `govibe.yml` or `go.mod` |
| `server.port` | `PORT` | `8080` | HTTP port |
| `server.log_level` | `LOG_LEVEL` | `info` | logrus level |
| `database.type` | `DATABASE_TYPE` | `mysql` | goose dialect; always passed explicitly |
| `database.mariadb.dsn` | `MARIADB_DSN` | (empty) | the one database pool; empty means no database. Include `?parseTime=true`: goose reads the timestamps of its version table, and without it migrations fail on every boot after the first |
| `scheduler.enabled` | `SCHEDULER_ENABLED` | `true` | `serve` starts the scheduler (`false` leaves scheduled commands to the CLI) |
| `scheduler.timezone` | `SCHEDULER_TIMEZONE` | `UTC` | the IANA zone cron specs are read in; a `CRON_TZ=` prefix overrides it per command |
| `scheduler.shutdown_timeout` | `SCHEDULER_SHUTDOWN_TIMEOUT` | `30s` | how long a stopping process waits for running scheduled tasks before cancelling them: a Go duration (`30s`, `2m`) or a number of seconds; `0` does not wait. A wrong value fails the boot and names the key |
| `scheduler.lock` | `SCHEDULER_LOCK` | `none` | `none`, or `db`: one named MariaDB lock per task, so only one instance runs a task at a time. Never on by default |
| `dev.db.allow_mutations` | `DEV_DB_ALLOW_MUTATIONS` | `false` | enables the test-data mutation tools; never effective in production |
| `dev.framework_src` | `GOVIBE_FRAMEWORK_SRC` | (empty) | contributors only: a checkout of the framework, whose docs and specs the dev docs then serve |
| `dev.graph.calls` | `GRAPH_CALLS` | `true` | index which function calls which (type-checks the module) |
| `dev.graph.git` | `GRAPH_GIT` | `false` | index git history per file |

The graph knows these as the framework's settings: a read of `server.port` in your code is not "read but not declared", and you are not told
that you never read `dev.graph.calls`. They appear in scope **Framework** or **All**, labelled.

## The project profile
`govibe.yml` in the project root tells the tools where things are: the settings files, the migrations directory, the docs directories, the
directory-to-layer table, the files that are generated and absent from a clone, and per-rule switches. Every key is optional; the default is the
layout of a generated app. An unknown key is an error.
```yaml
config: [env.yml]                    # settings files, lowest first
migrations: storage/migrations/sql
docs:
  dirs: [docs/public]
  specs: docs/specs
  spec_prefix: SPEC_
  root: [README.md, SKILL.md]
graph:
  dir: docs/graph
  derived: [docs/graph/*.bolt]       # generated, git-ignored, absent from a clone
layout:                              # a layer replaces its default directories
  controllers: [internal/http]
  business: [internal/core]
rules:
  code.unreferenced: off             # or error, warning, info
managed:                             # written by govibe new, read by govibe check and upgrade: do not edit
  version: v0.1.0                    # the framework version that rendered the managed files
  files:
    Makefile: sha256:...             # the hash of what the framework wrote; SKILL.md's covers its managed block alone
```
`managed` is the manifest of the files the framework generated and may rewrite on upgrade (the Makefile, .air.toml, the workflow under
.github/workflows, and the block of SKILL.md between the `govibe:managed` markers). `govibe check` reports a managed file that was edited, is missing or is not listed;
an upgrade refuses to overwrite an edited one. A project that was not generated has no `managed` section.
Accepting a finding in the baseline (`docs/graph/baseline.json`) needs a reason: `govibe graph index --update-baseline --reason "..."`. Each entry
keeps its reason and date, and a baseline entry without a reason fails the gate.
