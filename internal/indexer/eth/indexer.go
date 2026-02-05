package eth

import (
	"chain-indexer/internal/models"
	"chain-indexer/internal/repository"
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"time"

	"sort"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EthIndexer struct {
	client     *ethclient.Client
	repo       *repository.EthRepository
	syncRepo   *repository.SyncRepository
	db         *sql.DB
	startBlock uint64
}

func NewEthIndexer(url string, db *sql.DB, startBlock uint64) *EthIndexer {
	client, err := ethclient.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to ETH RPC: %v", err)
	}
	return &EthIndexer{
		client:     client,
		repo:       repository.NewEthRepository(db),
		syncRepo:   repository.NewSyncRepository(db),
		db:         db,
		startBlock: startBlock,
	}
}

func (idx *EthIndexer) Start(ctx context.Context) {
	log.Println("Starting Ethereum Indexer...")

	chainID, err := idx.client.NetworkID(ctx)
	if err != nil {
		log.Fatalf("Failed to get ETH network ID: %v", err)
	}

	lastSynced, err := idx.syncRepo.GetLastSyncedBlock("ETH")
	if err != nil {
		log.Printf("Error getting last synced ETH block: %v", err)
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
			var header *types.Header
			var err error

			// Retry loop for getting current head
			for i := 0; i < 3; i++ {
				header, err = idx.client.HeaderByNumber(ctx, nil)
				if err == nil {
					break
				}
				log.Printf("ETH: Retry %d getting latest block header: %v", i+1, err)
				time.Sleep(2 * time.Second)
			}

			if err != nil {
				log.Printf("ETH: Fatal error getting latest block: %v", err)
				time.Sleep(10 * time.Second)
				continue
			}

			latestBlock := header.Number.Uint64()
			if currentBlock >= latestBlock {
				log.Printf("ETH: Already synced to latest block %d. Waiting...", latestBlock)
				time.Sleep(15 * time.Second)
				continue
			}

			currentBlock++
			log.Printf("ETH: Processing block %d...", currentBlock)
			// Retry loop for processing the block itself to handle transient deadlocks
			for i := 0; i < 3; i++ {
				err = idx.ProcessBlock(ctx, currentBlock, chainID)
				if err == nil {
					break
				}
				if i < 2 {
					log.Printf("ETH: Retry %d processing block %d (possible deadlock): %v", i+1, currentBlock, err)
					time.Sleep(2 * time.Second)
				}
			}

			if err != nil {
				log.Printf("ETH: Failed to process block %d after retries: %v", currentBlock, err)
				currentBlock-- // retry later
				time.Sleep(5 * time.Second)
				continue
			}
			log.Printf("ETH: Successfully indexed block %d", currentBlock)

			err = idx.syncRepo.UpdateLastSyncedBlock("ETH", currentBlock)
			if err != nil {
				log.Printf("Error updating ETH sync state: %v", err)
			}
			log.Printf("ETH: Indexed block %d", currentBlock)
		}
	}
}

func (idx *EthIndexer) ProcessBlock(ctx context.Context, blockNumber uint64, chainID *big.Int) error {
	block, err := idx.client.BlockByNumber(ctx, big.NewInt(int64(blockNumber)))
	if err != nil {
		return err
	}

	// 1. Pre-fetch all receipts outside the DB transaction to avoid long-lived locks
	type txResult struct {
		hash    common.Hash
		receipt *types.Receipt
		err     error
	}

	results := make(chan txResult, len(block.Transactions()))
	for _, v := range block.Transactions() {
		go func(txHash common.Hash) {
			var receipt *types.Receipt
			var err error
			backoff := 1 * time.Second
			for i := 0; i < 3; i++ {
				receipt, err = idx.client.TransactionReceipt(ctx, txHash)
				if err == nil {
					break
				}
				log.Printf("ETH: Retry %d fetching receipt for %s: %v", i+1, txHash.Hex(), err)
				time.Sleep(backoff)
				backoff *= 2
			}
			results <- txResult{hash: txHash, receipt: receipt, err: err}
		}(v.Hash())
	}

	receiptMap := make(map[common.Hash]*types.Receipt)
	for i := 0; i < len(block.Transactions()); i++ {
		res := <-results
		if res.err != nil {
			return fmt.Errorf("failed to get receipt for %s: %w", res.hash.Hex(), res.err)
		}
		receiptMap[res.hash] = res.receipt
	}

	// 2. Start DB Transaction - Now only containing fast DB writes
	tx, err := idx.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	ethBlock := &models.EthBlock{
		Number:     block.Number().Uint64(),
		Hash:       block.Hash().Hex(),
		ParentHash: block.ParentHash().Hex(),
		Timestamp:  block.Time(),
		Miner:      block.Coinbase().Hex(),
		GasUsed:    block.GasUsed(),
		GasLimit:   block.GasLimit(),
	}

	if err := idx.repo.SaveBlock(tx, ethBlock); err != nil {
		return err
	}

	balanceChanges := make(map[string]*big.Int)
	signer := types.LatestSignerForChainID(chainID)

	for _, v := range block.Transactions() {
		receipt := receiptMap[v.Hash()]
		from, err := types.Sender(signer, v)
		if err != nil {
			continue
		}

		to := ""
		if v.To() != nil {
			to = v.To().Hex()
		}

		ethTx := &models.EthTransaction{
			TxHash:      v.Hash().Hex(),
			BlockNumber: ethBlock.Number,
			From:        from.Hex(),
			To:          to,
			Value:       v.Value(),
			Gas:         v.Gas(),
			GasPrice:    v.GasPrice(),
			Status:      receipt.Status == types.ReceiptStatusSuccessful,
			Timestamp:   ethBlock.Timestamp,
			InputData:   common.Bytes2Hex(v.Data()),
		}

		if err := idx.repo.SaveTransaction(tx, ethTx); err != nil {
			return fmt.Errorf("failed to save tx %s: %w", ethTx.TxHash, err)
		}

		// Progress balance changes
		if _, ok := balanceChanges[ethTx.From]; !ok {
			balanceChanges[ethTx.From] = new(big.Int)
		}
		balanceChanges[ethTx.From].Sub(balanceChanges[ethTx.From], v.Value())

		if ethTx.To != "" {
			if _, ok := balanceChanges[ethTx.To]; !ok {
				balanceChanges[ethTx.To] = new(big.Int)
			}
			balanceChanges[ethTx.To].Add(balanceChanges[ethTx.To], v.Value())
		}
	}

	// Sort addresses to prevent deadlocks
	var addrs []string
	for addr := range balanceChanges {
		addrs = append(addrs, addr)
	}
	sort.Strings(addrs)

	for _, addr := range addrs {
		val := balanceChanges[addr]
		isReceived := val.Sign() >= 0
		absVal := new(big.Int).Abs(val)
		if err := idx.repo.UpdateAddressBalance(tx, addr, absVal, isReceived); err != nil {
			return fmt.Errorf("failed to update balance for address %s: %w", addr, err)
		}
	}

	return tx.Commit()
}
