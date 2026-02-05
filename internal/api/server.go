package api

import (
	"chain-indexer/internal/repository"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router  *gin.Engine
	ethRepo *repository.EthRepository
	btcRepo *repository.BtcRepository
}

func NewServer(db *sql.DB) *Server {
	return &Server{
		router:  gin.Default(),
		ethRepo: repository.NewEthRepository(db),
		btcRepo: repository.NewBtcRepository(db),
	}
}

func (s *Server) Start(port string) error {
	s.setupRoutes()
	return s.router.Run(":" + port)
}

func (s *Server) setupRoutes() {
	// ETH Endpoints
	s.router.GET("/eth/blocks/latest", s.getEthLatestBlocks)
	s.router.GET("/eth/transactions/latest", s.getEthLatestTransactions)
	s.router.GET("/eth/block/:number", s.getEthBlock)
	s.router.GET("/eth/tx/:hash", s.getEthTx)
	s.router.GET("/eth/address/:address", s.getEthAddress)

	// BTC Endpoints
	s.router.GET("/btc/blocks/latest", s.getBtcLatestBlocks)
	s.router.GET("/btc/transactions/latest", s.getBtcLatestTransactions)
	s.router.GET("/btc/block/:height", s.getBtcBlock)
	s.router.GET("/btc/tx/:txid", s.getBtcTx)
	s.router.GET("/btc/address/:address", s.getBtcAddress)
}

func (s *Server) getEthLatestBlocks(c *gin.Context) {
	blocks, err := s.ethRepo.GetLatestBlocks(10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, blocks)
}

func (s *Server) getEthLatestTransactions(c *gin.Context) {
	txs, err := s.ethRepo.GetLatestTransactions(10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, txs)
}

func (s *Server) getBtcLatestBlocks(c *gin.Context) {
	blocks, err := s.btcRepo.GetLatestBlocks(10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, blocks)
}

func (s *Server) getBtcLatestTransactions(c *gin.Context) {
	txs, err := s.btcRepo.GetLatestTransactions(10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, txs)
}

func (s *Server) getEthBlock(c *gin.Context) {
	numStr := c.Param("number")
	num, _ := strconv.ParseUint(numStr, 10, 64)
	block, err := s.ethRepo.GetBlockByNumber(num)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Block not found"})
		return
	}
	c.JSON(http.StatusOK, block)
}

func (s *Server) getEthTx(c *gin.Context) {
	hash := c.Param("hash")
	tx, err := s.ethRepo.GetTransactionByHash(hash)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}
	c.JSON(http.StatusOK, tx)
}

func (s *Server) getEthAddress(c *gin.Context) {
	address := c.Param("address")
	info, err := s.ethRepo.GetAddressInfo(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

func (s *Server) getBtcBlock(c *gin.Context) {
	numStr := c.Param("height")
	height, _ := strconv.ParseUint(numStr, 10, 64)
	block, err := s.btcRepo.GetBlockByHeight(height)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Block not found"})
		return
	}
	c.JSON(http.StatusOK, block)
}

func (s *Server) getBtcTx(c *gin.Context) {
	txid := c.Param("txid")
	if len(txid) > 2 && (txid[0:2] == "0x" || txid[0:2] == "0X") {
		txid = txid[2:]
	}
	tx, err := s.btcRepo.GetTransactionByTxid(txid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}
	c.JSON(http.StatusOK, tx)
}

func (s *Server) getBtcAddress(c *gin.Context) {
	address := c.Param("address")
	if len(address) > 2 && (address[0:2] == "0x" || address[0:2] == "0X") {
		address = address[2:]
	}
	info, err := s.btcRepo.GetAddressInfo(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}
