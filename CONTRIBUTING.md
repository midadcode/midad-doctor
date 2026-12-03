# Contributing

Thanks for helping. Small, focused changes are easiest to review.

## Ground rules

- Open a pull request. The `main` branch does not take direct pushes.
- One change per pull request, with tests.
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).
- Be kind. See the [Code of Conduct](CODE_OF_CONDUCT.md).

## Adding a rule

1. Pick the next free ID (`MD-0NN`) and agree on it in an issue first, so the handbook and the tool stay in sync.
2. Add the rule in `internal/rules/rules.go`: ID, title, severity and a `Check` function that only reads files.
3. Add `testdata/MD-0NN/bad` (must give a finding) and `testdata/MD-0NN/good` (must give none). `go test ./...` fails without them.
4. Write the matching page in [laravel-handbook](https://github.com/midadcode/laravel-handbook), in English and Arabic.
5. Add the rule to the table in the README.

A rule must have a low false-positive rate. If a check can only guess, make it a low-severity finding and say so in the message.

## Development

```sh
go vet ./...
go test -race ./...
```

Go 1.22 or newer. The only dependency is `gopkg.in/yaml.v3`. Please do not add another without a good reason.
