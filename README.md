# GoLinko

A simple, extensible web crawler written in Go, designed to map websites into a graph structure of nodes and edges.

## Features

- Crawl websites starting from a given URL.
- Control crawling depth to limit exploration scope.
- Store the discovered site map as a graph (nodes and edges).
- Extensible by design: easily replace how content is fetched or how results are stored (e.g., switch from in-memory to a database) thanks to dependency injection.

## Getting Started

### Prerequisites

- [Go](https://go.dev/doc/install) version 1.18 or higher.

### Installation & Running

1.  **Clone the repository:**
    ```sh
    git clone https://github.com/andradeatdev/golinko.git
    cd golinko
    ```

2.  **Run the application:**
    ```sh
    go run main.go
    ```
    The crawler will start running with the configuration defined in `main.go`.

## Configuration

All configuration is currently handled in the `main` function (`main.go`). Modify the `crawler.Config` struct to change the target website and crawling depth.

```go
// main.go

cr := crawler.New(crawler.Config{
    Depth: 2, // Set crawl depth
    URL: &url.URL{
        Scheme: "https",
        Host:   "gobyexample.com", // Set target host
        Path:   "/",
    },
}, httpFetcher, graphStorer)
```

## Project Structure

The project follows a clean architecture, separating concerns into distinct internal packages:

-   `internal/crawler`: Contains the core crawling orchestrator, queue management, and the abstractions for fetching (`Fetcher`) and storage (`Storer`).
-   `internal/extractor`: Responsible for parsing HTML content and extracting all hyperlink (`<a>`) references.
-   `internal/graph`: Defines the data structures for the site map (`Graph`, `Node`, `Edge`).
-   `main.go`: The application's entry point, responsible for dependency injection and starting the crawl process.
