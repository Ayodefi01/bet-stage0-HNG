# HNG Stage 0 Go Project

This is a simple Go web server created for the HNG Stage 0 task.

## Description

The server exposes a single endpoint, `/me`, which returns a JSON response containing the following information:

*   **Status:** A string indicating the status of the request.
*   **User:** An object containing the user's email, name, and stack.
*   **Timestamp:** The UTC timestamp of the request.
*   **Fact:** A random cat fact fetched from the [Cat Fact Ninja API](https://catfact.ninja/).

## Getting Started

### Prerequisites

*   Go 1.22 or higher

### Installation

1.  Clone the repository:
    ```sh
    git clone https://github.com/is-adjekofori/hng_stage0.git
    ```
2.  Navigate to the project directory:
    ```sh
    cd hng_stage0
    ```

### Running the Server

1.  Run the server:
    ```sh
    go run main.go
    ```
2.  The server will start on port `8080`.

### Accessing the Endpoint

Once the server is running, you can access the `/me` endpoint by making a GET request to `http://localhost:8080/me`.

You can use a tool like `curl` to test the endpoint:

```sh
curl http://localhost:8080/me
```

## Dependencies

This project has no external Go module dependencies.
