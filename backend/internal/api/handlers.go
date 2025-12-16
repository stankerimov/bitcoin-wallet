package api

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog"
	"github.com/stankerimov/bitcoin-wallet/internal/models"
)

// Handler handles HTTP requests
type Handler struct {
	wallet        WalletService
	bitcoinClient BitcoinClient
	logger        zerolog.Logger
}

// NewHandler creates a new HTTP handler
func NewHandler(wallet WalletService, bitcoinClient BitcoinClient, logger zerolog.Logger) *Handler {
	return &Handler{
		wallet:        wallet,
		bitcoinClient: bitcoinClient,
		logger:        logger.With().Str("component", "api").Logger(),
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// respondJSON sends a JSON response
func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error().Err(err).Msg("Failed to encode JSON response")
	}
}

// respondError sends an error response
func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, errorResponse{Error: message})
}

// GetBalance handles GET /api/v1/balance
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	balance, err := h.wallet.GetBalance(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get balance")
		h.respondError(w, http.StatusInternalServerError, "Failed to get balance")
		return
	}

	h.respondJSON(w, http.StatusOK, balance)
}

// GetUnusedAddress handles GET /api/v1/address/unused
func (h *Handler) GetUnusedAddress(w http.ResponseWriter, r *http.Request) {
	address, err := h.wallet.GetUnusedAddress(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get unused address")
		h.respondError(w, http.StatusInternalServerError, "Failed to get unused address")
		return
	}

	h.respondJSON(w, http.StatusOK, address)
}

// GenerateNewAddress handles POST /api/v1/address/new
func (h *Handler) GenerateNewAddress(w http.ResponseWriter, r *http.Request) {
	address, err := h.wallet.GenerateNewAddress(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate new address")
		h.respondError(w, http.StatusInternalServerError, "Failed to generate new address")
		return
	}

	h.respondJSON(w, http.StatusOK, address)
}

type utxosResponse struct {
	UTXOs []*models.UTXOResponse `json:"utxos"`
	Total int                    `json:"total"`
}

// GetUTXOs handles GET /api/v1/utxos
func (h *Handler) GetUTXOs(w http.ResponseWriter, r *http.Request) {
	utxos, err := h.wallet.GetUTXOs(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get UTXOs")
		h.respondError(w, http.StatusInternalServerError, "Failed to get UTXOs")
		return
	}

	// Get current block count for confirmations calculation
	blockCount, err := h.bitcoinClient.GetBlockCount(r.Context())
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get block count")
		blockCount = 0
	}

	// Convert to response format
	response := utxosResponse{
		UTXOs: make([]*models.UTXOResponse, 0, len(utxos)),
		Total: len(utxos),
	}

	for _, utxo := range utxos {
		confirmations := 0
		if utxo.BlockHeight != nil && blockCount > 0 {
			confirmations = blockCount - *utxo.BlockHeight + 1
		}

		response.UTXOs = append(response.UTXOs, &models.UTXOResponse{
			TxID:          utxo.TxID,
			Vout:          utxo.Vout,
			Address:       utxo.Address,
			Amount:        utxo.Amount,
			Confirmations: confirmations,
			BlockHeight:   utxo.BlockHeight,
		})
	}

	h.respondJSON(w, http.StatusOK, response)
}

type healthResponse struct {
	Status      string `json:"status"`
	Bitcoin     string `json:"bitcoin"`
	BlockHeight int    `json:"block_height"`
}

// Health handles GET /api/v1/health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	// Check Bitcoin connection
	bitcoinStatus := "connected"
	blockHeight := 0

	if err := h.bitcoinClient.Ping(r.Context()); err != nil {
		bitcoinStatus = "disconnected"
	} else {
		if count, err := h.bitcoinClient.GetBlockCount(r.Context()); err == nil {
			blockHeight = count
		}
	}

	h.respondJSON(w, http.StatusOK, healthResponse{
		Status:      "ok",
		Bitcoin:     bitcoinStatus,
		BlockHeight: blockHeight,
	})
}
