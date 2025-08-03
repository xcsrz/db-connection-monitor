package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/term"
)

func getenvOrPrompt(envkey, prompt string, isSecret bool) string {
	val := os.Getenv(envkey)
	if val != "" {
		return val
	}
	fmt.Print(prompt)
	if isSecret {
		b, _ := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		return strings.TrimSpace(string(b))
	}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func main() {
	_ = godotenv.Load()

	driver := getenvOrPrompt("DB_DRIVER", "DB driver (mysql or postgres): ", false)
	for driver != "mysql" && driver != "postgres" {
		driver = getenvOrPrompt("DB_DRIVER", "Enter 'mysql' or 'postgres': ", false)
	}
	host := getenvOrPrompt("DB_HOST", "Database host: ", false)
	port := getenvOrPrompt("DB_PORT", "Database port: ", false)
	user := getenvOrPrompt("DB_USER", "Database user: ", false)
	pass := getenvOrPrompt("DB_PASS", "Database password: ", true)
	var dbname string
	if driver == "postgres" {
		dbname = getenvOrPrompt("DB_NAME", "Database name (Postgres): ", false)
	}

	var timeoutSec int
	timeoutVal := getenvOrPrompt("DB_TIMEOUT", "Timeout/Sleep in seconds (default 5): ", false)
	if timeoutVal == "" {
		timeoutSec = 5
	} else {
		timeoutSec, _ = strconv.Atoi(timeoutVal)
		if timeoutSec <= 0 {
			timeoutSec = 5
		}
	}

	fmt.Println("Configuration:")
	fmt.Printf("  Driver:   %s\n  Host:     %s\n  Port:     %s\n  User:     %s\n", driver, host, port, user)
	if driver == "postgres" {
		fmt.Printf("  DB name:  %s\n", dbname)
	}
	fmt.Printf("  Timeout:  %ds (used for connect/query timeout and sleep)\n\n", timeoutSec)

	var dsn string
	if driver == "mysql" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/", user, pass, host, port)
	} else {
		dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, dbname)
	}

	requests := 0
	var totalDuration, lastRespTime time.Duration
	var timeouts, errors int
	var totalResponseTime time.Duration
	start := time.Now()

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Channel to coordinate between main loop and signal handler
	done := make(chan bool)

	// Handle signals in a goroutine
	go func() {
		<-sigChan
		fmt.Println("\n\nReceived interrupt signal, shutting down gracefully...")
		done <- true
	}()

	fmt.Println("Starting database connection monitoring... (Press Ctrl+C to stop)")

	for {
		select {
		case <-done:
			// Print final summary
			fmt.Println("\n" + strings.Repeat("=", 60))
			fmt.Println("FINAL SUMMARY")
			fmt.Println(strings.Repeat("=", 60))

			totalDuration = time.Since(start)
			successfulRequests := requests - timeouts - errors
			successRate := float64(successfulRequests) / float64(requests) * 100

			// Calculate estimated downtime as actual time duration
			// Each failed request (timeout or error) represents timeoutSec seconds of downtime
			estimatedDowntime := time.Duration(timeouts+errors) * time.Duration(timeoutSec) * time.Second

			fmt.Printf("Total Runtime:        %v\n", totalDuration.Truncate(time.Millisecond))
			fmt.Printf("Total Requests:       %d\n", requests)
			fmt.Printf("Successful Requests:  %d\n", successfulRequests)
			fmt.Printf("Timeouts:             %d\n", timeouts)
			fmt.Printf("Errors:               %d\n", errors)
			fmt.Printf("Success Rate:         %.2f%%\n", successRate)
			fmt.Printf("Estimated Downtime:   %v\n", estimatedDowntime.Truncate(time.Millisecond))

			if successfulRequests > 0 {
				avgResponseTime := totalResponseTime / time.Duration(successfulRequests)
				fmt.Printf("Avg Response Time:    %v\n", avgResponseTime.Truncate(time.Millisecond))
			}

			if requests > 0 {
				requestsPerSecond := float64(requests) / totalDuration.Seconds()
				fmt.Printf("Requests/Second:      %.2f\n", requestsPerSecond)
			}

			fmt.Println(strings.Repeat("=", 60))
			os.Exit(0)
		default:
			// Continue with normal monitoring loop
		}

		requests++
		reqStart := time.Now()
		reqDone := make(chan struct{})
		var respErr error
		var connCount int

		go func() {
			db, err := sql.Open(driver, dsn)
			if err != nil {
				respErr = err
				close(reqDone)
				return
			}
			defer db.Close()
			db.SetConnMaxLifetime(time.Second * time.Duration(timeoutSec))

			var row *sql.Row
			if driver == "mysql" {
				row = db.QueryRow("SHOW STATUS LIKE 'Threads_connected'")
				var key string
				respErr = row.Scan(&key, &connCount)
			} else {
				row = db.QueryRow("SELECT count(*) FROM pg_stat_activity")
				respErr = row.Scan(&connCount)
			}
			close(reqDone)
		}()

		select {
		case <-reqDone:
			lastRespTime = time.Since(reqStart)
			if respErr != nil {
				errors++
				fmt.Printf("\nRequest %d  ERROR after %v: %v\n", requests, lastRespTime, respErr)
			} else {
				totalResponseTime += lastRespTime
				totalDuration = time.Since(start)
				avgRespTime := totalDuration / time.Duration(requests)
				failedRequests := timeouts + errors
				fmt.Printf(
					"\rRequests: %d | Failed: %d | Total runtime: %v | Last resp: %v | Avg resp: %v | Open connections: %d      ",
					requests, failedRequests, totalDuration.Truncate(time.Millisecond), lastRespTime.Truncate(time.Millisecond), avgRespTime.Truncate(time.Millisecond), connCount,
				)
			}
		case <-time.After(time.Duration(timeoutSec) * time.Second):
			timeouts++
			fmt.Printf("\nRequest %d  TIMED OUT after %ds\n", requests, timeoutSec)
			lastRespTime = time.Duration(timeoutSec) * time.Second
		}
		time.Sleep(time.Duration(timeoutSec) * time.Second)
	}
}
