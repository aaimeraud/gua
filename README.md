# gua

`gua` (GitHub User Activity) is a small CLI that shows the recent public activity of a GitHub user, using the [GitHub Events API](https://docs.github.com/en/rest/activity/events).

Built with the Go standard library only. Project idea from [roadmap.sh](https://roadmap.sh/projects/github-user-activity).

> Work in progress: the tool currently prints the number of recent events.

## Install

```bash
go install github.com/aaimeraud/gua/cmd/gua@latest
```

Or build from source:

```bash
git clone https://github.com/aaimeraud/gua.git
cd gua
go build ./cmd/gua
```

## Usage

```bash
gua <username>
```

## Tests

```bash
go test ./...
```

## Limitations

- Unauthenticated requests are rate-limited by GitHub (60 per hour).
- The Events API only returns recent public activity.
- Push events no longer include commit counts since GitHub trimmed the Events API payloads in 2025.