package models

import "math/big"

// Ethereum Models
type EthBlock struct {
	Number     uint64 `json:"number"`
	Hash       string `json:"hash"`
	ParentHash string `json:"parent_hash"`
	Timestamp  uint64 `json:"timestamp"`
	Miner      string `json:"miner"`
	GasUsed    uint64 `json:"gas_used"`
	GasLimit   uint64 `json:"gas_limit"`
}

type EthTransaction struct {
	TxHash      string   `json:"tx_hash"`
	BlockNumber uint64   `json:"block_number"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Value       *big.Int `json:"value"`
	Gas         uint64   `json:"gas"`
	GasPrice    *big.Int `json:"gas_price"`
	Status      bool     `json:"status"`
	Timestamp   uint64   `json:"timestamp"`
	InputData   string   `json:"input_data"`
}

type EthAddress struct {
	Address            string           `json:"address"`
	Balance            *big.Int         `json:"balance"`
	TotalReceived      *big.Int         `json:"total_received"`
	TotalSent          *big.Int         `json:"total_sent"`
	TxCount            int              `json:"tx_count"`
	RecentTransactions []EthTransaction `json:"recent_transactions"`
}

// Bitcoin Models
type BtcBlock struct {
	Height     uint64  `json:"height"`
	Hash       string  `json:"hash"`
	PrevHash   string  `json:"prev_hash"`
	Timestamp  uint64  `json:"timestamp"`
	Difficulty float64 `json:"difficulty"`
	Size       int32   `json:"size"`
	Version    int32   `json:"version"`
	Nonce      uint32  `json:"nonce"`
	Bits       string  `json:"bits"`
	TxCount    int     `json:"tx_count"`
}

type BtcTransaction struct {
	Txid        string `json:"txid"`
	BlockHeight uint64 `json:"block_height"`
	BlockHash   string `json:"block_hash"`
	Timestamp   uint64 `json:"timestamp"`
	TotalValue  uint64 `json:"total_value"`
}

type BtcUTXO struct {
	Txid      string `json:"txid"`
	Vout      uint32 `json:"vout"`
	Address   string `json:"address"`
	Value     uint64 `json:"value"`
	SpentTxid string `json:"spent_txid,omitempty"`
}

type BtcAddress struct {
	Address            string           `json:"address"`
	Balance            uint64           `json:"balance"`
	TotalReceived      uint64           `json:"total_received"`
	TotalSent          uint64           `json:"total_sent"`
	TxCount            int              `json:"tx_count"`
	RecentTransactions []BtcTransaction `json:"recent_transactions"`
}
