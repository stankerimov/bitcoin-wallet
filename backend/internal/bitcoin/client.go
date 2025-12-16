package bitcoin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client represents a Bitcoin RPC client
type Client struct {
	url      string
	user     string
	password string
	client   *http.Client
}

// NewClient creates a new Bitcoin RPC client
func NewClient(host string, port int, user, password string) *Client {
	return &Client{
		url:      fmt.Sprintf("http://%s:%d", host, port),
		user:     user,
		password: password,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      string        `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
	ID     string          `json:"id"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// call makes an RPC call to bitcoind with context support
func (c *Client) call(ctx context.Context, method string, params []interface{}, result interface{}) error {
	reqBody := rpcRequest{
		JSONRPC: "1.0",
		ID:      "bitcoin-wallet",
		Method:  method,
		Params:  params,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.user, c.password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("RPC error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	if result != nil && rpcResp.Result != nil {
		if err := json.Unmarshal(rpcResp.Result, result); err != nil {
			return fmt.Errorf("failed to unmarshal result: %w", err)
		}
	}

	return nil
}

// GetBlockChainInfo returns blockchain information
func (c *Client) GetBlockChainInfo(ctx context.Context) (*BlockChainInfo, error) {
	var info BlockChainInfo
	err := c.call(ctx, "getblockchaininfo", []interface{}{}, &info)
	return &info, err
}

// GetBlockCount returns the current block height
func (c *Client) GetBlockCount(ctx context.Context) (int, error) {
	var count int
	err := c.call(ctx, "getblockcount", []interface{}{}, &count)
	return count, err
}

// GetBlockHash returns the block hash at a given height
func (c *Client) GetBlockHash(ctx context.Context, height int) (string, error) {
	var hash string
	err := c.call(ctx, "getblockhash", []interface{}{height}, &hash)
	return hash, err
}

// GetBlock returns block data
func (c *Client) GetBlock(ctx context.Context, hash string, verbosity int) (*Block, error) {
	var block Block
	err := c.call(ctx, "getblock", []interface{}{hash, verbosity}, &block)
	return &block, err
}

// GetRawTransaction returns raw transaction data
func (c *Client) GetRawTransaction(ctx context.Context, txid string, verbose bool) (*RawTransaction, error) {
	var tx RawTransaction
	err := c.call(ctx, "getrawtransaction", []interface{}{txid, verbose}, &tx)
	return &tx, err
}

// Ping checks if the Bitcoin node is responsive
func (c *Client) Ping(ctx context.Context) error {
	return c.call(ctx, "ping", []interface{}{}, nil)
}

// BlockChainInfo represents blockchain information
type BlockChainInfo struct {
	Chain                string  `json:"chain"`
	Blocks               int     `json:"blocks"`
	Headers              int     `json:"headers"`
	BestBlockHash        string  `json:"bestblockhash"`
	Difficulty           float64 `json:"difficulty"`
	MedianTime           int64   `json:"mediantime"`
	VerificationProgress float64 `json:"verificationprogress"`
	InitialBlockDownload bool    `json:"initialblockdownload"`
}

// Block represents a Bitcoin block
type Block struct {
	Hash              string   `json:"hash"`
	Confirmations     int      `json:"confirmations"`
	Height            int      `json:"height"`
	Version           int      `json:"version"`
	VersionHex        string   `json:"versionHex"`
	MerkleRoot        string   `json:"merkleroot"`
	Time              int64    `json:"time"`
	MedianTime        int64    `json:"mediantime"`
	Nonce             int64    `json:"nonce"`
	Bits              string   `json:"bits"`
	Difficulty        float64  `json:"difficulty"`
	ChainWork         string   `json:"chainwork"`
	NumTx             int      `json:"nTx"`
	PreviousBlockHash string   `json:"previousblockhash"`
	NextBlockHash     string   `json:"nextblockhash"`
	Tx                []string `json:"tx"`
}

// RawTransaction represents a raw Bitcoin transaction
type RawTransaction struct {
	TxID          string `json:"txid"`
	Hash          string `json:"hash"`
	Version       int    `json:"version"`
	Size          int    `json:"size"`
	VSize         int    `json:"vsize"`
	Weight        int    `json:"weight"`
	LockTime      int    `json:"locktime"`
	Vin           []Vin  `json:"vin"`
	Vout          []Vout `json:"vout"`
	Hex           string `json:"hex"`
	BlockHash     string `json:"blockhash"`
	Confirmations int    `json:"confirmations"`
	Time          int64  `json:"time"`
	BlockTime     int64  `json:"blocktime"`
}

// Vin represents a transaction input
type Vin struct {
	TxID        string    `json:"txid"`
	Vout        int       `json:"vout"`
	ScriptSig   ScriptSig `json:"scriptSig"`
	Sequence    uint32    `json:"sequence"`
	Coinbase    string    `json:"coinbase"`
	TxInWitness []string  `json:"txinwitness"`
}

// ScriptSig represents input script
type ScriptSig struct {
	Asm string `json:"asm"`
	Hex string `json:"hex"`
}

// Vout represents a transaction output
type Vout struct {
	Value        float64      `json:"value"`
	N            int          `json:"n"`
	ScriptPubKey ScriptPubKey `json:"scriptPubKey"`
}

// ScriptPubKey represents output script
type ScriptPubKey struct {
	Asm     string `json:"asm"`
	Hex     string `json:"hex"`
	Type    string `json:"type"`
	Address string `json:"address"`
}
