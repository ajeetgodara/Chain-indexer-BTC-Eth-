# Multi-Chain Indexer (ETH + BTC)

A production-ready blockchain indexer for Ethereum and Bitcoin built in Go.

## Features
- **Ethereum Indexing**: Tracks blocks, transactions, and real-time account balances.
- **Bitcoin Indexing**: Implements UTXO-based tracking to maintain accurate address balances.
- **REST API**: Clean API endpoints to query blocks, transactions, and address information.
- **Resilient Syncing**: Resumes from the last synced block stored in PostgreSQL.

## Prerequisites
- Go 1.21+
- [Docker](https://www.docker.com/products/docker-desktop/) (Required for database setup)
- Node.js & npm (For frontend)

## Quick Start
The easiest way to start everything is to run the universal startup script. It will:
1. Start PostgreSQL in a Docker container.
2. Initialize the database schema.
3. Install all Go and Node.js dependencies.
4. Launch the Indexer, API, and Frontend.

```bash
./start.sh
```

## Running

### Backend (Indexer & API)
To start the indexer (background process):
```bash
make run-indexer
```

To start the API server:
```bash
make run-api
```

### Frontend (Blockchain Explorer)
```bash
cd frontend
npm run dev
```
The explorer will be available at `http://localhost:5173`. It is configured to proxy API requests to the Go backend on port 8080.

## API Endpoints
- `GET /eth/block/{number}`
- `GET /eth/tx/{hash}`
- `GET /eth/address/{address}`
- `GET /btc/block/{height}`
- `GET /btc/tx/{txid}`
- `GET /btc/address/{address}`

## Architecture
- **cmd/**: Entry points for Indexer and API.
- **internal/**: Core logic, models, and repositories.
- **frontend/**: React/Vite explorer application.
- **schema.sql**: Database schema for PostgreSQL.
