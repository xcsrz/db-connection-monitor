# Database Connection Monitor

A real-time database connection monitoring tool that tracks database availability, response times, and connection counts for MySQL and PostgreSQL databases.

## Features

- ✅ Real-time monitoring of database connections
- ✅ Support for both MySQL and PostgreSQL
- ✅ Configurable timeout and polling intervals
- ✅ Live statistics display (requests, response times, connection counts)
- ✅ Graceful shutdown with comprehensive final summary
- ✅ Environment variable support with interactive prompts as fallback
- ✅ Downtime estimation and success rate calculation

## Installation

### Option 1: Install from source

```bash
git clone https://github.com/xcsrz/db-connection-monitor
cd db-connection-monitor
go install
```

### Option 2: Install directly (if published)

```bash
go install github.com/xcsrz/db-connection-monitor@latest
```

### Option 3: Build locally

```bash
git clone https://github.com/xcsrz/db-connection-monitor
cd db-connection-monitor
go build -o db-connection-monitor
./db-connection-monitor
```

## Usage

### Quick Start

Simply run the program and it will interactively prompt for any missing configuration:

```bash
db-connection-monitor
```

The program will prompt you for each required parameter that isn't set via environment variables or `.env` file. For sensitive information like passwords, input will be hidden.

### Environment Variables

You can set environment variables to avoid interactive prompts:

```bash
# For MySQL
export DB_DRIVER=mysql
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASS=password
export DB_TIMEOUT=5
```

```bash
# For PostgreSQL
export DB_DRIVER=postgres
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASS=password
export DB_NAME=mydb
export DB_TIMEOUT=5
```

### Using .env file

Create a `.env` file in your working directory:

```env
# MySQL example
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASS=mypassword
DB_TIMEOUT=5
```

or for Postgres
```env
# PostgreSQL example  
# DB_DRIVER=postgres
# DB_HOST=localhost
# DB_PORT=5432
# DB_USER=postgres
# DB_PASS=mypassword
# DB_NAME=mydatabase
# DB_TIMEOUT=10
```

## Configuration Options

The program uses a flexible configuration system with multiple sources:

1. **Environment variables** (highest priority)
2. **`.env` file** (medium priority) 
3. **Interactive prompts** (fallback for missing values)

If a required parameter is not found in environment variables or the `.env` file, the program will interactively prompt you for it. Passwords are entered securely with hidden input.

| Environment Variable | Description | Required | Default |
|---------------------|-------------|----------|---------|
| `DB_DRIVER` | Database driver (`mysql` or `postgres`) | Yes | - |
| `DB_HOST` | Database host address | Yes | - |
| `DB_PORT` | Database port | Yes | - |
| `DB_USER` | Database username | Yes | - |
| `DB_PASS` | Database password | Yes | - |
| `DB_NAME` | Database name (PostgreSQL only) | Yes (for PostgreSQL) | - |
| `DB_TIMEOUT` | Timeout/sleep interval in seconds | No | 5 |

## Output

### Real-time Display

The program displays real-time statistics on a single line:

```
Requests: 42 | Failed: 2 | Total runtime: 3m25s | Last resp: 12ms | Avg resp: 15ms | Open connections: 8
```

### Final Summary

When you stop the program (Ctrl+C), it displays a comprehensive summary:

```
============================================================
FINAL SUMMARY
============================================================
Total Runtime:        3m25.123s
Total Requests:       42
Successful Requests:  40
Timeouts:             1
Errors:               1
Success Rate:         95.24%
Estimated Downtime:   10s
Avg Response Time:    15ms
Requests/Second:      0.20
============================================================
```

## What It Monitors

### MySQL
- **Connection Status**: Tests database connectivity
- **Active Connections**: Shows current `Threads_connected` count
- **Query Performance**: Measures response time for connection and query execution

### PostgreSQL  
- **Connection Status**: Tests database connectivity
- **Active Sessions**: Shows count from `pg_stat_activity`
- **Query Performance**: Measures response time for connection and query execution

## How It Works

1. **Connection Test**: Opens a new database connection each cycle
2. **Query Execution**: Runs a lightweight query to count active connections
3. **Timeout Detection**: Fails requests that exceed the configured timeout
4. **Statistics Tracking**: Records response times, errors, and timeouts
5. **Real-time Display**: Updates statistics in place for easy monitoring
6. **Graceful Shutdown**: Catches interrupt signals and displays final summary

## Use Cases

- **Database Health Monitoring**: Continuous monitoring of database availability
- **Performance Testing**: Measure database response times under load
- **Outage Detection**: Track downtime and availability statistics  
- **Connection Pool Monitoring**: Watch active connection counts
- **SLA Compliance**: Generate uptime/downtime reports

## Requirements

- Go 1.23 or later
- MySQL or PostgreSQL database access
- Network connectivity to target database

## Dependencies

- `github.com/go-sql-driver/mysql` - MySQL driver
- `github.com/lib/pq` - PostgreSQL driver  
- `github.com/joho/godotenv` - Environment file loading
- `golang.org/x/term` - Terminal password input
