# GATOR (Go version)
CLI-based RSS feed scraper, written in Go

## Overview
The application is meant to run as a background RSS scraper, with a configurable interval, while users query it via CLI to subscribe, unsubscribe, or view their feeds.
It has a basic CLI interface and supports multiple users registering and following feeds.
Database back-end is PostgreSQL.
RSS Channel Items are stored in the database (fetched once) so that multiple requets for the same feed don't result in multiple http requests. 

## Motivation
This was written as an educational project, based on [boot.dev blog aggregator guided project](www.boot.dev) (I've done a similar one in Typescript)
I did this as a go refresher project.


## Installation and Usage
Build the project:
`go build -o gator`

(optionally) Install:
`go install -o gator`

Config file:
`$HOME/.gatorconfig.json`

It is a JSON file containing the DB URL and the current user name. The current user name is set upon registering a user or logging in. The DB_URL must point to a valid PostgreSQL instance. If the project DB doesn't exist, you can use `goose` to run the DB migrations in `sql/schema` in order to create it. 

You will need uuid installed in your system for PostgreSQL to be able to generate uuid's.
Example config:
```json
{
  "db_url":"postgres://<postgres>:<pwd>@<host>:5432/gator?sslmode=disable",
  "current_user_name":"elchanio-76"
  }
```


## CLI Commands

### User Management
- `register <username>` - Register a new user and set as active
- `login <username>` - Log in as an existing user
- `users` - List all registered users (shows current user with asterisk)
- `reset` - Delete all users from the database

### Feed Management
- `addfeed <name> <url>` - Add a new RSS feed (requires login)
- `feeds` - List all available feeds with their owners
- `follow <url>` - Follow an existing feed (requires login)
- `following` - List feeds followed by the current user (requires login)
- `unfollow <url>` - Unfollow a feed (requires login)

### Content Browsing
- `browse [num]` - View posts from followed feeds (default: 2 posts, requires login)

### Feed Scraping
- `agg [interval]` - Start background RSS scraper (default: 10m)
  - Runs continuously, fetching and storing new posts at the specified interval
  - Example: `agg 30m` to scrape every 30 minutes

## Usage Examples

```bash
# Register and set up
./gator register alice
./gator register bob

# View users
./gator users

# Add a feed
./gator addfeed "Hacker News" "https://news.ycombinator.com/rss"

# View all feeds
./gator feeds

# Follow a feed
./gator follow "https://news.ycombinator.com/rss"

# View your followed feeds
./gator following

# Browse posts from your feeds
./gator browse 5

# Start the scraper (runs in background)
./gator agg 15m

# Switch users
./gator login bob
./gator following
```

## License
MIT