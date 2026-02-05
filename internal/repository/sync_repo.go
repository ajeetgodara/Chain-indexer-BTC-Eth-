package repository

import (
	"database/sql"
)

type SyncRepository struct {
	db *sql.DB
}

func NewSyncRepository(db *sql.DB) *SyncRepository {
	return &SyncRepository{db: db}
}

func (r *SyncRepository) GetLastSyncedBlock(chainID string) (uint64, error) {
	var lastBlock uint64
	err := r.db.QueryRow("SELECT last_synced_block FROM sync_state WHERE chain_id = $1", chainID).Scan(&lastBlock)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return lastBlock, err
}

func (r *SyncRepository) UpdateLastSyncedBlock(chainID string, blockNumber uint64) error {
	_, err := r.db.Exec(`
		INSERT INTO sync_state (chain_id, last_synced_block)
		VALUES ($1, $2)
		ON CONFLICT (chain_id) DO UPDATE SET last_synced_block = $2
	`, chainID, blockNumber)
	return err
}
