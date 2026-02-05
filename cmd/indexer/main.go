package main

import (
	"chain-indexer/internal/config"
	"chain-indexer/internal/db"
	"chain-indexer/internal/indexer/btc"
	"chain-indexer/internal/indexer/eth"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.LoadConfig()
	database := db.InitDB(cfg.DBURL)
	defer database.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ethIndexer := eth.NewEthIndexer(cfg.EthRPCURL, database, cfg.StartEthBlock)
	btcIndexer := btc.NewBtcIndexer(cfg.BtcRPCURL, database, cfg.StartBtcBlock)

	go ethIndexer.Start(ctx)
	go btcIndexer.Start(ctx)

	log.Println("Indexer service is running. Press CTRL+C to stop.")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down indexer...")
	cancel()
}
