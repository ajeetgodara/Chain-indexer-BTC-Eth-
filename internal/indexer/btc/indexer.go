package btc

import (
	"chain-indexer/internal/models"
	"chain-indexer/internal/repository"
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/btcsuite/btcd/rpcclient"
)

type BtcIndexer struct {
	client     *rpcclient.Client
	repo       *repository.BtcRepository
	syncRepo   *repository.SyncRepository
	db         *sql.DB
	startBlock uint64
}

func NewBtcIndexer(url string, db *sql.DB, startBlock uint64) *BtcIndexer {
	connCfg := ParseBTCURL(url)
	client, err := rpcclient.New(connCfg, nil)
	if err != nil {
		log.Fatalf("Failed to connect to BTC RPC: %v", err)
	}
	return &BtcIndexer{
		client:     client,
		repo:       repository.NewBtcRepository(db),
		syncRepo:   repository.NewSyncRepository(db),
		db:         db,
		startBlock: startBlock,
	}
}

func (idx *BtcIndexer) Start(ctx context.Context) {
	log.Println("Starting Bitcoin Indexer...")

	lastSynced, err := idx.syncRepo.GetLastSyncedBlock("BTC")
	if err != nil {
		log.Printf("Error getting last synced BTC block: %v", err)
	}

	currentBlock := lastSynced
	if currentBlock < idx.startBlock {
		currentBlock = idx.startBlock
	}

	for {
		select {
		case <-ctx.Done():
			return
		default:
			count, err := idx.client.GetBlockCount()
			if err != nil {
				log.Printf("Error getting latest BTC block count: %v", err)
				time.Sleep(10 * time.Second)
				continue
			}

			latestBlock := uint64(count)
			if currentBlock >= latestBlock {
				log.Printf("BTC: Already synced to latest block %d. Waiting...", latestBlock)
				time.Sleep(15 * time.Second)
				continue
			}

			currentBlock++
			err = idx.ProcessBlock(ctx, currentBlock)
			if err != nil {
				log.Printf("Error processing BTC block %d: %v", currentBlock, err)
				currentBlock-- // retry
				time.Sleep(5 * time.Second)
				continue
			}

			err = idx.syncRepo.UpdateLastSyncedBlock("BTC", currentBlock)
			if err != nil {
				log.Printf("Error updating BTC sync state: %v", err)
			}
			log.Printf("BTC: Indexed block %d", currentBlock)
		}
	}
}

func (idx *BtcIndexer) ProcessBlock(ctx context.Context, height uint64) error {
	blockHash, err := idx.client.GetBlockHash(int64(height))
	if err != nil {
		return err
	}

	block, err := idx.client.GetBlockVerboseTx(blockHash)
	if err != nil {
		return err
	}

	tx, err := idx.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	btcBlock := &models.BtcBlock{
		Height:     uint64(block.Height),
		Hash:       block.Hash,
		PrevHash:   block.PreviousHash,
		Timestamp:  uint64(block.Time),
		Difficulty: block.Difficulty,
		Size:       int32(block.Size),
		Version:    block.Version,
		Nonce:      block.Nonce,
		Bits:       block.Bits,
		TxCount:    len(block.Tx),
	}

	if err := idx.repo.SaveBlock(tx, btcBlock); err != nil {
		return err
	}

	for _, rawTx := range block.Tx {
		var totalValue uint64
		for _, vout := range rawTx.Vout {
			totalValue += uint64(vout.Value * 1e8)
		}

		btcTx := &models.BtcTransaction{
			Txid:        rawTx.Txid,
			BlockHeight: btcBlock.Height,
			BlockHash:   btcBlock.Hash,
			Timestamp:   btcBlock.Timestamp,
			TotalValue:  totalValue,
		}

		if err := idx.repo.SaveTransaction(tx, btcTx); err != nil {
			return err
		}

		// Handle Inputs (Vins) - Mark as spent
		for _, vin := range rawTx.Vin {
			if vin.Txid != "" {
				if err := idx.repo.SpendUTXO(tx, vin.Txid, vin.Vout, btcTx.Txid); err != nil {
					return err
				}
			}
		}

		// Handle Outputs (Vouts) - Create new UTXOs
		for _, vout := range rawTx.Vout {
			if len(vout.ScriptPubKey.Addresses) > 0 {
				utxo := &models.BtcUTXO{
					Txid:    btcTx.Txid,
					Vout:    vout.N,
					Address: vout.ScriptPubKey.Addresses[0],
					Value:   uint64(vout.Value * 1e8), // Convert BTC to satoshis
				}
				if err := idx.repo.AddUTXO(tx, utxo); err != nil {
					return err
				}
			}
		}
	}

	return tx.Commit()
}
