# gator

A command-line RSS feed aggregator. Register users, add and follow RSS feeds, scrape them on an interval, and browse the latest posts in your terminal.

## Requirements

- [Go](https://go.dev/doc/install) 1.27 or newer
- [PostgreSQL](https://www.postgresql.org/download/) running locally (or reachable over the network)

## Installation

```sh
go install github.com/vcprx/go-blog-aggregator@latest
```

This builds the binary into `$(go env GOPATH)/bin` (make sure that directory is on your `PATH`). The binary is named after the module: `go-blog-aggregator`.

## Setup

### 1. Create the database

```sh
psql postgres -c "CREATE DATABASE gator;"
```

### 2. Run the migrations

The schema is managed with [goose](https://github.com/pressly/goose). Clone this repo to get the migration files, then run them:

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest

git clone https://github.com/vcprx/go-blog-aggregator.git
cd go-blog-aggregator
goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/gator" up
```

### 3. Create the config file

Create `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable"
}
```

`current_user_name` is added to this file automatically when you `register` or `login`.

## Usage

```sh
go-blog-aggregator <command> [args...]
```

### Users

| Command | Description |
| --- | --- |
| `register <name>` | Create a user and log in as them |
| `login <name>` | Switch to an existing user |
| `users` | List all users, marking the current one |
| `reset` | **Delete all users** (and, by cascade, their feeds, follows and posts) |

### Feeds

| Command | Description |
| --- | --- |
| `addfeed <name> <url>` | Add a feed and follow it as the current user |
| `feeds` | List all feeds and who added them |
| `follow <url>` | Follow an existing feed |
| `following` | List feeds the current user follows |
| `unfollow <url>` | Unfollow a feed |

### Aggregating and browsing

| Command | Description |
| --- | --- |
| `agg <interval>` | Fetch feeds continuously, one feed per tick (e.g. `30s`, `1m`, `1h`). Stop with `Ctrl+C`. |
| `browse [limit]` | Show the latest posts from feeds you follow (default limit: 2) |

### Example

```sh
go-blog-aggregator register alice
go-blog-aggregator addfeed "Hacker News" https://news.ycombinator.com/rss
go-blog-aggregator agg 1m        # leave running in another terminal
go-blog-aggregator browse 10
```
