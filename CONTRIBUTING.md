# Contributing

Bug reports, fixes and improvements are welcome

## Reporting a bug

Check existing issues and pull requests before opening a new report
Include the server version or commit, the exact Bedrock client version and platform, steps to reproduce, and the relevant logs
For multiversion issues, mention whether the problem also happens with the current client and whether previews are enabled
Remove tokens, private keys, IP addresses you do not want to share, and other private data from logs and configuration

## Making changes

Fork the repository and create a branch from `main`
Keep each pull request focused on one problem and explain what changes for the user
Discuss larger features or API changes in an issue before implementing them
Keep the Go module path unchanged when working in your fork

Follow the surrounding code style and run `gofmt` on changed Go files
Keep comments short and useful, place brief notes beside the relevant code where practical
Use short lowercase commit subjects
Add a regression test when it helps reproduce the problem and verify the fix

Use the Go version declared in `go.mod` and run the checks used by Linux CI

```sh
go test ./... -count=1 -timeout=10m
go vet ./...
go build ./...
```

Describe which checks you ran and any that could not complete
If client behavior is involved, include the client version and what you tested in game
Do not present compilation or unit tests as a live client test

Changes to packet layouts must preserve version gates and supported older clients
Keep local worlds, configuration, logs, credentials and build output out of the pull request

Open pull requests against `main`
Include the problem, the fix and validation, and link a related issue when there is one
Prefer squash merging focused pull requests so each fix has one entry in the main history
Keep the contribution author when merging and review the final commit message before publishing

Contributions are covered by the repository's [MIT license](LICENSE)
