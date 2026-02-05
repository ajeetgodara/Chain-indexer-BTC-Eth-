package repository

import (
	"chain-indexer/internal/models"
	"database/sql"
)

func (r *BtcRepository) GetLatestBlocks(limit int) ([]models.BtcBlock, error) {
	rows, err := r.db.Query(`
		SELECT height, hash, prev_hash, timestamp, difficulty, 
		       COALESCE(size, 0), COALESCE(version, 0), COALESCE(nonce, 0), 
		       COALESCE(bits, ''), COALESCE(tx_count, 0) 
		FROM btc_blocks ORDER BY height DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []models.BtcBlock
	for rows.Next() {
		var b models.BtcBlock
		if err := rows.Scan(&b.Height, &b.Hash, &b.PrevHash, &b.Timestamp, &b.Difficulty, &b.Size, &b.Version, &b.Nonce, &b.Bits, &b.TxCount); err != nil {
			return nil, err
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

func (r *BtcRepository) GetLatestTransactions(limit int) ([]models.BtcTransaction, error) {
	rows, err := r.db.Query("SELECT txid, block_height, block_hash, timestamp, COALESCE(total_value, 0) FROM btc_transactions ORDER BY block_height DESC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.BtcTransaction
	for rows.Next() {
		var tx models.BtcTransaction
		if err := rows.Scan(&tx.Txid, &tx.BlockHeight, &tx.BlockHash, &tx.Timestamp, &tx.TotalValue); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

type BtcRepository struct {
	db *sql.DB
}

func NewBtcRepository(db *sql.DB) *BtcRepository {
	return &BtcRepository{db: db}
}

func (r *BtcRepository) SaveBlock(tx *sql.Tx, block *models.BtcBlock) error {
	_, err := tx.Exec(`
		INSERT INTO btc_blocks (height, hash, prev_hash, timestamp, difficulty, size, version, nonce, bits, tx_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (height) DO UPDATE SET
			size = EXCLUDED.size,
			version = EXCLUDED.version,
			nonce = EXCLUDED.nonce,
			bits = EXCLUDED.bits,
			tx_count = EXCLUDED.tx_count
	`, block.Height, block.Hash, block.PrevHash, block.Timestamp, block.Difficulty, block.Size, block.Version, block.Nonce, block.Bits, block.TxCount)
	return err
}

func (r *BtcRepository) SaveTransaction(tx *sql.Tx, btcTx *models.BtcTransaction) error {
	_, err := tx.Exec(`
		INSERT INTO btc_transactions (txid, block_height, block_hash, timestamp, total_value)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (txid) DO UPDATE SET
			total_value = EXCLUDED.total_value
	`, btcTx.Txid, btcTx.BlockHeight, btcTx.BlockHash, btcTx.Timestamp, btcTx.TotalValue)
	return err
}

func (r *BtcRepository) AddUTXO(tx *sql.Tx, utxo *models.BtcUTXO) error {
	_, err := tx.Exec(`
		INSERT INTO btc_utxos (txid, vout, address, value)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (txid, vout) DO NOTHING
	`, utxo.Txid, utxo.Vout, utxo.Address, utxo.Value)
	if err != nil {
		return err
	}

	// Update address balance
	_, err = tx.Exec(`
		INSERT INTO btc_addresses (address, balance, total_received, total_sent, tx_count)
		VALUES ($1, $2, $2, 0, 1)
		ON CONFLICT (address) DO UPDATE SET
			balance = btc_addresses.balance + $2,
			total_received = btc_addresses.total_received + $2,
			tx_count = btc_addresses.tx_count + 1
	`, utxo.Address, utxo.Value)
	return err
}

func (r *BtcRepository) SpendUTXO(tx *sql.Tx, txid string, vout uint32, spendingTxid string) error {
	var address string
	var value uint64
	err := tx.QueryRow(`
		UPDATE btc_utxos
		SET spent_txid = $1
		WHERE txid = $2 AND vout = $3 AND spent_txid IS NULL
		RETURNING address, value
	`, spendingTxid, txid, vout).Scan(&address, &value)
	if err == sql.ErrNoRows {
		// Might have already been spent or it's a coinbase input (which shouldn't happen here)
		return nil
	}
	if err != nil {
		return err
	}

	// Update address balance
	_, err = tx.Exec(`
		UPDATE btc_addresses
		SET balance = balance - $1,
		    total_sent = total_sent + $1
		WHERE address = $2
	`, value, address)
	return err
}

func (r *BtcRepository) GetBlockByHeight(height uint64) (*models.BtcBlock, error) {
	block := &models.BtcBlock{}
	err := r.db.QueryRow(`
		SELECT height, hash, prev_hash, timestamp, difficulty, 
		       COALESCE(size, 0), COALESCE(version, 0), COALESCE(nonce, 0), 
		       COALESCE(bits, ''), COALESCE(tx_count, 0) 
		FROM btc_blocks WHERE height = $1`, height).
		Scan(&block.Height, &block.Hash, &block.PrevHash, &block.Timestamp, &block.Difficulty, &block.Size, &block.Version, &block.Nonce, &block.Bits, &block.TxCount)
	return block, err
}

func (r *BtcRepository) GetTransactionByTxid(txid string) (*models.BtcTransaction, error) {
	tx := &models.BtcTransaction{}
	err := r.db.QueryRow("SELECT txid, block_height, block_hash, timestamp, COALESCE(total_value, 0) FROM btc_transactions WHERE txid = $1", txid).
		Scan(&tx.Txid, &tx.BlockHeight, &tx.BlockHash, &tx.Timestamp, &tx.TotalValue)
	return tx, err
}

func (r *BtcRepository) GetAddressInfo(address string) (*models.BtcAddress, error) {
	info := &models.BtcAddress{Address: address, RecentTransactions: []models.BtcTransaction{}}
	err := r.db.QueryRow("SELECT balance, total_received, total_sent, tx_count FROM btc_addresses WHERE address = $1", address).
		Scan(&info.Balance, &info.TotalReceived, &info.TotalSent, &info.TxCount)
	if err == sql.ErrNoRows {
		return info, nil
	}
	if err != nil {
		return nil, err
	}

	// Fetch recent transactions involving this address
	rows, err := r.db.Query(`
		SELECT DISTINCT t.txid, t.block_height, t.block_hash, t.timestamp
		FROM btc_transactions t
		JOIN btc_utxos u ON t.txid = u.txid OR t.txid = u.spent_txid
		WHERE u.address = $1
		ORDER BY t.block_height DESC
		LIMIT 10
	`, address)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var tx models.BtcTransaction
			if err := rows.Scan(&tx.Txid, &tx.BlockHeight, &tx.BlockHash, &tx.Timestamp); err == nil {
				info.RecentTransactions = append(info.RecentTransactions, tx)
			}
		}
	}

	return info, nil
}
