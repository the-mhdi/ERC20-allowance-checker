package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"gopkg.in/yaml.v3"
)

// Config represents the YAML configuration structure
type Config struct {
	SpenderAddress  string `yaml:"spender_address"`
	ChainID         int64  `yaml:"chain_id"`
	RPCURL          string `yaml:"rpc_url"`
	ERC20Contract   string `yaml:"erc20_contract"`
	OutputFile      string `yaml:"output_file"`
	RequestTimeout  int    `yaml:"request_timeout"` // in seconds
}

// AddressInfo stores information about an address
type AddressInfo struct {
	Address   string
	Allowance *big.Int
	Balance   *big.Int
}

// ERC20 ABI for allowance and balanceOf functions
const erc20ABI = `[
	{
		"constant": true,
		"inputs": [
			{"name": "owner", "type": "address"},
			{"name": "spender", "type": "address"}
		],
		"name": "allowance",
		"outputs": [{"name": "", "type": "uint256"}],
		"type": "function"
	},
	{
		"constant": true,
		"inputs": [{"name": "account", "type": "address"}],
		"name": "balanceOf",
		"outputs": [{"name": "", "type": "uint256"}],
		"type": "function"
	}
]`

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config.yaml", "Path to config YAML file")
	addressesPath := flag.String("addresses", "addresses.txt", "Path to addresses text file")
	flag.Parse()

	// Load configuration
	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Load addresses
	addresses, err := loadAddresses(*addressesPath)
	if err != nil {
		log.Fatalf("Failed to load addresses: %v", err)
	}

	log.Printf("Loaded %d addresses from %s", len(addresses), *addressesPath)

	// Connect to Ethereum RPC
	client, err := ethclient.Dial(config.RPCURL)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer client.Close()

	log.Printf("Connected to RPC: %s (Chain ID: %d)", config.RPCURL, config.ChainID)

	// Parse ERC20 ABI
	parsedABI, err := abi.JSON(strings.NewReader(erc20ABI))
	if err != nil {
		log.Fatalf("Failed to parse ERC20 ABI: %v", err)
	}

	// Process addresses
	addressesWithAllowance := processAddresses(client, config, addresses, parsedABI)

	// Save results
	if err := saveResults(config.OutputFile, addressesWithAllowance); err != nil {
		log.Fatalf("Failed to save results: %v", err)
	}

	log.Printf("Successfully processed %d addresses", len(addresses))
	log.Printf("Found %d addresses with available allowance", len(addressesWithAllowance))
	log.Printf("Results saved to: %s", config.OutputFile)
}

// loadConfig loads and parses the YAML configuration file
func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config YAML: %w", err)
	}

	// Set default values
	if config.OutputFile == "" {
		config.OutputFile = "addresses_with_allowance.txt"
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30
	}

	return &config, nil
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.SpenderAddress == "" {
		return fmt.Errorf("spender_address is required")
	}
	if !common.IsHexAddress(config.SpenderAddress) {
		return fmt.Errorf("invalid spender_address: %s", config.SpenderAddress)
	}
	if config.RPCURL == "" {
		return fmt.Errorf("rpc_url is required")
	}
	if config.ERC20Contract == "" {
		return fmt.Errorf("erc20_contract is required")
	}
	if !common.IsHexAddress(config.ERC20Contract) {
		return fmt.Errorf("invalid erc20_contract: %s", config.ERC20Contract)
	}
	return nil
}

// loadAddresses loads addresses from a text file (one address per line)
func loadAddresses(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading addresses file: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	var addresses []string

	for i, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Validate address
		if !common.IsHexAddress(line) {
			log.Printf("Warning: Invalid address at line %d: %s (skipping)", i+1, line)
			continue
		}

		addresses = append(addresses, line)
	}

	if len(addresses) == 0 {
		return nil, fmt.Errorf("no valid addresses found in file")
	}

	return addresses, nil
}

// processAddresses checks allowance and balance for each address
func processAddresses(client *ethclient.Client, config *Config, addresses []string, parsedABI abi.ABI) []AddressInfo {
	var results []AddressInfo
	contractAddress := common.HexToAddress(config.ERC20Contract)
	spenderAddress := common.HexToAddress(config.SpenderAddress)

	for i, addr := range addresses {
		address := common.HexToAddress(addr)
		
		log.Printf("Processing address %d/%d: %s", i+1, len(addresses), addr)

		// Get allowance
		allowance, err := getAllowance(client, contractAddress, address, spenderAddress, parsedABI, config.RequestTimeout)
		if err != nil {
			log.Printf("Error getting allowance for %s: %v", addr, err)
			continue
		}

		// Get balance
		balance, err := getBalance(client, contractAddress, address, parsedABI, config.RequestTimeout)
		if err != nil {
			log.Printf("Error getting balance for %s: %v", addr, err)
			continue
		}

		log.Printf("  Allowance: %s, Balance: %s", allowance.String(), balance.String())

		// Check if allowance is greater than 0
		if allowance.Cmp(big.NewInt(0)) > 0 {
			results = append(results, AddressInfo{
				Address:   addr,
				Allowance: allowance,
				Balance:   balance,
			})
			log.Printf("  ✓ Address has allowance")
		}
	}

	return results
}

// getAllowance queries the ERC20 allowance
func getAllowance(client *ethclient.Client, contract, owner, spender common.Address, parsedABI abi.ABI, timeout int) (*big.Int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Pack the allowance function call
	data, err := parsedABI.Pack("allowance", owner, spender)
	if err != nil {
		return nil, fmt.Errorf("packing allowance call: %w", err)
	}

	// Call the contract
	msg := ethereum.CallMsg{
		To:   &contract,
		Data: data,
	}

	result, err := client.CallContract(ctx, msg, nil)
	if err != nil {
		return nil, fmt.Errorf("calling contract: %w", err)
	}

	// Unpack the result
	var allowance *big.Int
	err = parsedABI.UnpackIntoInterface(&allowance, "allowance", result)
	if err != nil {
		return nil, fmt.Errorf("unpacking result: %w", err)
	}

	return allowance, nil
}

// getBalance queries the ERC20 balance
func getBalance(client *ethclient.Client, contract, account common.Address, parsedABI abi.ABI, timeout int) (*big.Int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Pack the balanceOf function call
	data, err := parsedABI.Pack("balanceOf", account)
	if err != nil {
		return nil, fmt.Errorf("packing balanceOf call: %w", err)
	}

	// Call the contract
	msg := ethereum.CallMsg{
		To:   &contract,
		Data: data,
	}

	result, err := client.CallContract(ctx, msg, nil)
	if err != nil {
		return nil, fmt.Errorf("calling contract: %w", err)
	}

	// Unpack the result
	var balance *big.Int
	err = parsedABI.UnpackIntoInterface(&balance, "balanceOf", result)
	if err != nil {
		return nil, fmt.Errorf("unpacking result: %w", err)
	}

	return balance, nil
}

// saveResults saves addresses with allowance to a file
func saveResults(path string, addresses []AddressInfo) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer file.Close()

	// Write header
	header := fmt.Sprintf("# Addresses with ERC20 Allowance\n# Generated: %s\n# Total: %d\n\n",
		time.Now().Format(time.RFC3339), len(addresses))
	if _, err := file.WriteString(header); err != nil {
		return fmt.Errorf("writing header: %w", err)
	}

	// Write addresses with details
	for _, info := range addresses {
		line := fmt.Sprintf("%s (Allowance: %s, Balance: %s)\n",
			info.Address, info.Allowance.String(), info.Balance.String())
		if _, err := file.WriteString(line); err != nil {
			return fmt.Errorf("writing address: %w", err)
		}
	}

	return nil
}
