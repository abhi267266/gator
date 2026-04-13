# Gator CLI

Gator is a command-line RSS feed aggregator. 

## Commands

### Authentication & Users
- `register <name>`: Create a new user account.
- `login <name>`: Log in as an existing user.
- `users`: List all registered users (highlights the currently logged-in user).

### Feeds
- `addfeed <name> <url>`: Add a new generic RSS feed to the database and automatically follow it. 
- `feeds`: List all generic RSS feeds currently tracked by the system.
- `follow <url>`: Subscribe/follow an existing RSS feed by its URL.
- `unfollow <url>`: Unsubscribe/unfollow an RSS feed.
- `following`: List all the feeds your user is currently following.

### Feed Aggregation & Posts
- `agg <time_between_reqs>`: Starts a long-running background worker that fetches and stores new posts from feeds. Accepts a duration string (e.g. `1s`, `1m`, `1h`).
- `browse [limit]`: View your aggregated feed! Lists out the most recent posts from the feeds you follow. `limit` is optional and defaults to 2.

### Maintenance
- `reset`: Danger! Wipes the database clean.
