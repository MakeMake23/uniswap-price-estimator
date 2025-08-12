# Uniswap V2 Price Estimator

This project is a Go-based HTTP server that provides an endpoint to estimate the output amount for a token swap on a given Uniswap V2 pool. It connects to an Ethereum RPC endpoint to fetch real-time pool data.

## Features

- **Swap Estimation**: Calculates the expected output amount for a swap.
- **HTTP API**: Exposes a simple `GET /estimate` endpoint.
- **Configurable**: Set the RPC URL and server port via environment variables.
- **Testable**: The codebase is designed for testability with a full suite of unit tests.
- **High Coverage**: Includes tests for the application's entry point, server handlers, and core logic.

## Prerequisites

- [Go](https://go.dev/doc/install) (version 1.18 or later)

## Installation

**Install dependencies:**
The project uses Go modules. Dependencies are automatically downloaded when you build or run the project.

## Configuration

The application is configured using environment variables. An example configuration file, `.env.example`, is provided.

To set up your local environment, copy the example file to a new file named `.env` and edit it with your specific configuration:

```sh
cp .env.example .env
```

    # The URL of an Ethereum JSON-RPC endpoint
    RPC_URL=https://mainnet.infura.io/v3/YOUR_INFURA_PROJECT_ID

    # The port for the server to listen on (optional, defaults to 8080)
    PORT=8080

## Usage

To run the server, use the following command:

```sh
go run main.go
```

The server will start on the port specified in your configuration (default: `8080`).

### API Endpoint

**`GET /estimate`**

Calculates the estimated output amount for a given swap.

#### Query Parameters

- `pool` (required): The address of the Uniswap V2 pool.
- `src` (required): The address of the input token.
- `src_amount` (required): The amount of the input token to be swapped, in its smallest unit (e.g., wei).
- `dst` (optional): The address of the output token. If not provided, the output token is inferred from the pool.

#### Example Request

Here is an example using `curl` to estimate a swap of 1 WETH for USDC in the WETH/USDC pool:

```sh
curl "http://localhost:8080/estimate?pool=0xB4e16d0168e52d35CaCD2c6185b44281Ec28C9Dc&src=0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2&src_amount=1000000000000000000"
```

## Testing

The project includes a comprehensive test suite.

### Run All Tests

To run all unit tests, execute:

```sh
go test ./...
```

### View Test Coverage

To generate a test coverage report, run:

```sh
go test -coverprofile=coverage.out ./...
```

To view the report in your browser, use the Go cover tool:

```sh
go tool cover -html=coverage.out
```
