# midad-doctor

A small command-line tool that scans a Laravel project for common production and security mistakes. One binary, no PHP or Composer needed. It reads files on your machine and sends nothing anywhere.

Each check has a stable ID (`MD-001` and so on) explained, in English and Arabic, in the [laravel-handbook](https://github.com/midadcode/laravel-handbook).

> Status: early (v0.x). It looks for patterns in files. It is not a full static analyzer and it will sometimes be wrong. See [Limits](#limits).

## Install

With Go 1.22 or newer:

```sh
go install github.com/midadcode/midad-doctor/cmd/midad-doctor@latest
```

Prebuilt binaries will be attached to each GitHub release once the release workflow lands.

## Use

```sh
midad-doctor                 # scan the current directory
midad-doctor ./my-app        # scan another directory
midad-doctor --format json   # machine-readable output
midad-doctor --fail-on medium
midad-doctor --list-rules
```

Example output:

```text
HIGH   MD-004  docker-compose.yml:2
       phpMyAdmin (pma) publishes port 8080:80 on every interface. Bind it to 127.0.0.1 or remove it from production.
       https://github.com/midadcode/laravel-handbook/blob/main/rules/en/MD-004.md

LOW    MD-010  composer.json
       No CI configuration found, so nothing runs composer audit.
       https://github.com/midadcode/laravel-handbook/blob/main/rules/en/MD-010.md

2 findings (1 high, 0 medium, 1 low)
```

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | No finding at or above `--fail-on` (default `high`) |
| 1 | At least one finding at or above `--fail-on` |
| 2 | Bad flags, or the path cannot be read |

## Rules

| ID | Severity | Checks |
| --- | --- | --- |
| MD-001 | high | `APP_DEBUG` is true in a production env file or Compose service |
| MD-002 | high | `.env` is tracked by git, or exists without a `.gitignore` entry |
| MD-003 | medium | `APP_KEY` has a value in `.env.example`, a production env file or Compose |
| MD-004 | high | phpMyAdmin publishes a port on every interface |
| MD-005 | high | Redis publishes a port on every interface, or `REDIS_PASSWORD` is empty in a production env file |
| MD-006 | medium | The MySQL root and application passwords are the same literal value, or the root password is empty |
| MD-007 | medium | `config/cors.php` allows `*` as an origin (high with credentials) |
| MD-008 | high | The CSRF `except` list contains `*` |
| MD-009 | medium | A `require` entry points at a development branch |
| MD-010 | low | No CI file runs `composer audit` |

Run `midad-doctor --list-rules` for the list from the version you installed.

## Limits

- It matches patterns in `.env*`, Docker Compose files, `config/cors.php`, the CSRF middleware, `bootstrap/app.php`, `composer.json` and CI files. It does not run your application and does not understand PHP.
- A Compose file can hide a risk behind a reverse proxy or a firewall that the tool cannot see. Treat findings as prompts to look, not verdicts.
- It does not replace a security review or `composer audit`.

## Develop

```sh
go test -race ./...
```

Every rule has `testdata/<ID>/bad` and `testdata/<ID>/good` fixtures. A new rule needs both, plus a page in the handbook. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
