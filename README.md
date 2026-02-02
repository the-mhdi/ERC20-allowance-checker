# ERC20 Allowance Checker

A Go service that checks ERC20 token allowances and balances for a list of addresses and outputs addresses with non-zero allowances.

## Features

- ✅ Reads addresses from a text file
- ✅ Configurable via YAML file
- ✅ Checks both allowance and balance for each address
- ✅ Validates addresses and configuration
- ✅ Handles errors gracefully with logging
- ✅ Saves results to a separate file
- ✅ Supports any ERC20 token on any EVM-compatible chain
- ✅ Configurable request timeouts
- ✅ Progress logging

## Prerequisites

- Go 1.21 or higher
- Access to an Ethereum RPC endpoint (Infura, Alchemy, or your own node)

## Installation

1. Clone or download this repository

2. Initialize Go modules and download dependencies:
```bash
go mod download
```

## Configuration

### config.yaml

Create a `config.yaml` file with the following structure:

```yaml
# The spender address to check allowances for
spender_address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"

# Chain ID (1 for Ethereum mainnet, 137 for Polygon, etc.)
chain_id: 1

# RPC URL for blockchain connection
rpc_url: "https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"

# ERC20 token contract address
erc20_contract: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"

# Output file path (optional)
output_file: "addresses_with_allowance.txt"

# Request timeout in seconds (optional, default: 30)
request_timeout: 30
```

### addresses.txt

Create an `addresses.txt` file with one address per line:

```
0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb
0xdAC17F958D2ee523a2206206994597C13D831ec7
0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48
```

Lines starting with `#` are treated as comments and ignored.

## Usage

### Basic usage:
```bash
go run main.go
```

### With custom file paths:
```bash
go run main.go -config my-config.yaml -addresses my-addresses.txt
```

### Build and run:
```bash
go build -o allowance-checker
./allowance-checker -config config.yaml -addresses addresses.txt
```

## Command Line Flags

- `-config`: Path to the YAML configuration file (default: `config.yaml`)
- `-addresses`: Path to the addresses text file (default: `addresses.txt`)

## Output

The service creates an output file (default: `addresses_with_allowance.txt`) containing:
- A header with generation timestamp and total count
- Each address that has a non-zero allowance
- The allowance amount and balance for each address

Example output:
```
# Addresses with ERC20 Allowance
# Generated: 2024-01-15T10:30:00Z
# Total: 2

0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb (Allowance: 1000000000, Balance: 5000000000)
0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48 (Allowance: 500000000, Balance: 2000000000)
```

## How It Works

1. **Load Configuration**: Reads and validates the YAML config file
2. **Load Addresses**: Reads addresses from the text file, skipping invalid ones
3. **Connect to RPC**: Establishes connection to the Ethereum node
4. **Process Each Address**:
   - Calls `allowance(owner, spender)` on the ERC20 contract
   - Calls `balanceOf(owner)` on the ERC20 contract
   - Logs the results
5. **Filter Results**: Keeps only addresses with allowance > 0
6. **Save Output**: Writes results to the output file

## Error Handling

The service handles various error scenarios:
- Invalid configuration
- Invalid addresses (logged and skipped)
- RPC connection failures
- Contract call failures (logged and skipped for individual addresses)
- File I/O errors

## Common Use Cases

### Check USDC allowances on Ethereum mainnet:
```yaml
spender_address: "0xYourSpenderAddress"
chain_id: 1
rpc_url: "https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"
erc20_contract: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"  # USDC
```

### Check USDT allowances on Ethereum mainnet:
```yaml
spender_address: "0xYourSpenderAddress"
chain_id: 1
rpc_url: "https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY"
erc20_contract: "0xdAC17F958D2ee523a2206206994597C13D831ec7"  # USDT
```

### Check tokens on Polygon:
```yaml
spender_address: "0xYourSpenderAddress"
chain_id: 137
rpc_url: "https://polygon-mainnet.g.alchemy.com/v2/YOUR_API_KEY"
erc20_contract: "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174"  # USDC on Polygon
```

## Dependencies

- `github.com/ethereum/go-ethereum` - Ethereum client library
- `gopkg.in/yaml.v3` - YAML parsing


MIT License

## Contributing

Feel free to submit issues and enhancement requests!
