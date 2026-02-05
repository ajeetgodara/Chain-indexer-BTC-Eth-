package repository

import (
	"chain-indexer/internal/models"
	"database/sql"
	"math/big"
)

func (r *EthRepository) GetLatestBlocks(limit int) ([]models.EthBlock, error) {
	rows, err := r.db.Query("SELECT number, hash, parent_hash, timestamp, miner, gas_used, gas_limit FROM eth_blocks ORDER BY number DESC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []models.EthBlock
	for rows.Next() {
		var b models.EthBlock
		if err := rows.Scan(&b.Number, &b.Hash, &b.ParentHash, &b.Timestamp, &b.Miner, &b.GasUsed, &b.GasLimit); err != nil {
			return nil, err
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

func (r *EthRepository) GetLatestTransactions(limit int) ([]models.EthTransaction, error) {
	rows, err := r.db.Query(`
		SELECT tx_hash, block_number, from_address, to_address, value, gas, gas_price, status, timestamp, input_data 
		FROM eth_transactions ORDER BY block_number DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.EthTransaction
	for rows.Next() {
		var tx models.EthTransaction
		var valStr, gpStr string
		var to sql.NullString
		if err := rows.Scan(&tx.TxHash, &tx.BlockNumber, &tx.From, &to, &valStr, &tx.Gas, &gpStr, &tx.Status, &tx.Timestamp, &tx.InputData); err != nil {
			return nil, err
		}
		tx.To = to.String
		tx.Value, _ = new(big.Int).SetString(valStr, 10)
		tx.GasPrice, _ = new(big.Int).SetString(gpStr, 10)
		txs = append(txs, tx)
	}
	return txs, nil
}

type EthRepository struct {
	db *sql.DB
}

func NewEthRepository(db *sql.DB) *EthRepository {
	return &EthRepository{db: db}
}

func (r *EthRepository) SaveBlock(tx *sql.Tx, block *models.EthBlock) error {
	_, err := tx.Exec(`
		INSERT INTO eth_blocks (number, hash, parent_hash, timestamp, miner, gas_used, gas_limit)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (number) DO NOTHING
	`, block.Number, block.Hash, block.ParentHash, block.Timestamp, block.Miner, block.GasUsed, block.GasLimit)
	return err
}

func (r *EthRepository) SaveTransaction(tx *sql.Tx, ethTx *models.EthTransaction) error {
	_, err := tx.Exec(`
		INSERT INTO eth_transactions (tx_hash, block_number, from_address, to_address, value, gas, gas_price, status, timestamp, input_data)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (tx_hash) DO NOTHING
	`, ethTx.TxHash, ethTx.BlockNumber, ethTx.From, ethTx.To, ethTx.Value.String(), ethTx.Gas, ethTx.GasPrice.String(), ethTx.Status, ethTx.Timestamp, ethTx.InputData)
	return err
}

func (r *EthRepository) UpdateAddressBalance(tx *sql.Tx, address string, value *big.Int, isReceived bool) error {
	if isReceived {
		_, err := tx.Exec(`
			INSERT INTO eth_addresses (address, balance, total_received, total_sent, tx_count)
			VALUES ($1, $2, $2, 0, 1)
			ON CONFLICT (address) DO UPDATE SET
				balance = eth_addresses.balance + EXCLUDED.balance,
				total_received = eth_addresses.total_received + EXCLUDED.total_received,
				tx_count = eth_addresses.tx_count + 1
		`, address, value.String())
		return err
	} else {
		_, err := tx.Exec(`
			INSERT INTO eth_addresses (address, balance, total_received, total_sent, tx_count)
			VALUES ($1, -($2::numeric), 0, $2, 1)
			ON CONFLICT (address) DO UPDATE SET
				balance = eth_addresses.balance - EXCLUDED.total_sent,
				total_sent = eth_addresses.total_sent + EXCLUDED.total_sent,
				tx_count = eth_addresses.tx_count + 1
		`, address, value.String())
		return err
	}
}

func (r *EthRepository) GetBlockByNumber(number uint64) (*models.EthBlock, error) {
	block := &models.EthBlock{}
	err := r.db.QueryRow("SELECT number, hash, parent_hash, timestamp, miner, gas_used, gas_limit FROM eth_blocks WHERE number = $1", number).
		Scan(&block.Number, &block.Hash, &block.ParentHash, &block.Timestamp, &block.Miner, &block.GasUsed, &block.GasLimit)
	return block, err
}

func (r *EthRepository) GetTransactionByHash(hash string) (*models.EthTransaction, error) {
	tx := &models.EthTransaction{}
	var valueStr, gasPriceStr string
	err := r.db.QueryRow("SELECT tx_hash, block_number, from_address, to_address, value, gas, gas_price, status, timestamp, input_data FROM eth_transactions WHERE tx_hash = $1", hash).
		Scan(&tx.TxHash, &tx.BlockNumber, &tx.From, &tx.To, &valueStr, &tx.Gas, &gasPriceStr, &tx.Status, &tx.Timestamp, &tx.InputData)
	if err != nil {
		return nil, err
	}
	tx.Value, _ = new(big.Int).SetString(valueStr, 10)
	tx.GasPrice, _ = new(big.Int).SetString(gasPriceStr, 10)
	return tx, nil
}

func (r *EthRepository) GetAddressInfo(address string) (*models.EthAddress, error) {
	info := &models.EthAddress{Address: address, RecentTransactions: []models.EthTransaction{}}
	var balanceStr, receivedStr, sentStr string
	err := r.db.QueryRow("SELECT balance, total_received, total_sent, tx_count FROM eth_addresses WHERE address = $1", address).
		Scan(&balanceStr, &receivedStr, &sentStr, &info.TxCount)
	if err == sql.ErrNoRows {
		return info, nil
	}
	if err != nil {
		return nil, err
	}
	info.Balance, _ = new(big.Int).SetString(balanceStr, 10)
	info.TotalReceived, _ = new(big.Int).SetString(receivedStr, 10)
	info.TotalSent, _ = new(big.Int).SetString(sentStr, 10)

	// Fetch recent transactions
	rows, err := r.db.Query(`
		SELECT tx_hash, block_number, from_address, to_address, value, gas, gas_price, status, timestamp, input_data
		FROM eth_transactions
		WHERE from_address = $1 OR to_address = $1
		ORDER BY block_number DESC
		LIMIT 10
	`, address)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var tx models.EthTransaction
			var valStr, gpStr string
			var to sql.NullString
			if err := rows.Scan(&tx.TxHash, &tx.BlockNumber, &tx.From, &to, &valStr, &tx.Gas, &gpStr, &tx.Status, &tx.Timestamp, &tx.InputData); err == nil {
				tx.To = to.String
				tx.Value, _ = new(big.Int).SetString(valStr, 10)
				tx.GasPrice, _ = new(big.Int).SetString(gpStr, 10)
				info.RecentTransactions = append(info.RecentTransactions, tx)
			}
		}
	}

	return info, nil
}
