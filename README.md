# go-url-health-checker

A small Go tool that checks URLs concurrently and prints each one's status code and response time. Built while learning Go's goroutines, channels and `sync.WaitGroup`.

## Usage

```bash
go run main.go https://ubuntu.com https://github.com https://go.dev
```

## Result

Checking four URLs one after another took about 3.4s. Checking them concurrently took about 1.0s, roughly the time of the slowest single request.