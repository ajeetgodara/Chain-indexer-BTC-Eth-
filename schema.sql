-- Ethereum Blocks
CREATE TABLE IF NOT EXISTS eth_blocks (
    number BIGINT PRIMARY KEY,
    hash TEXT UNIQUE NOT NULL,
    parent_hash TEXT NOT NULL,
    timestamp BIGINT NOT NULL,
    miner TEXT NOT NULL,
    gas_used BIGINT NOT NULL,
    gas_limit BIGINT NOT NULL
);

-- Ethereum Transactions
CREATE TABLE IF NOT EXISTS eth_transactions (
    tx_hash TEXT PRIMARY KEY,
    block_number BIGINT REFERENCES eth_blocks(number),
    from_address TEXT NOT NULL,
    to_address TEXT, -- NULL for contract creation
    value NUMERIC(78, 0) NOT NULL, -- 256-bit unsigned integers
    gas BIGINT NOT NULL,
    gas_price NUMERIC(78, 0) NOT NULL,
    status BOOLEAN NOT NULL, -- true for success
    timestamp BIGINT NOT NULL,
    input_data TEXT
);

-- Ethereum Addresses
CREATE TABLE IF NOT EXISTS eth_addresses (
    address TEXT PRIMARY KEY,
    balance NUMERIC(78, 0) DEFAULT 0,
    total_received NUMERIC(78, 0) DEFAULT 0,
    total_sent NUMERIC(78, 0) DEFAULT 0,
    tx_count INT DEFAULT 0
);

-- Bitcoin Blocks
CREATE TABLE IF NOT EXISTS btc_blocks (
    height BIGINT PRIMARY KEY,
    hash TEXT UNIQUE NOT NULL,
    prev_hash TEXT NOT NULL,
    timestamp BIGINT NOT NULL,
    difficulty DOUBLE PRECISION NOT NULL,
    size INTEGER,
    version INTEGER,
    nonce BIGINT,
    bits TEXT,
    tx_count INTEGER
);

-- Bitcoin Transactions
CREATE TABLE IF NOT EXISTS btc_transactions (
    txid TEXT PRIMARY KEY,
    block_height BIGINT REFERENCES btc_blocks(height),
    block_hash TEXT NOT NULL,
    timestamp BIGINT NOT NULL,
    total_value BIGINT DEFAULT 0
);

-- Bitcoin UTXOs (and spent outputs)
CREATE TABLE IF NOT EXISTS btc_utxos (
    txid TEXT NOT NULL,
    vout INT NOT NULL,
    address TEXT NOT NULL,
    value BIGINT NOT NULL,
    spent_txid TEXT, -- NULL if unspent
    PRIMARY KEY (txid, vout)
);

-- Bitcoin Addresses
CREATE TABLE IF NOT EXISTS btc_addresses (
    address TEXT PRIMARY KEY,
    balance BIGINT DEFAULT 0,
    total_received BIGINT DEFAULT 0,
    total_sent BIGINT DEFAULT 0,
    tx_count INT DEFAULT 0
);

-- Sync State
CREATE TABLE IF NOT EXISTS sync_state (
    chain_id TEXT PRIMARY KEY, -- 'ETH' or 'BTC'
    last_synced_block BIGINT NOT NULL
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_eth_tx_block ON eth_transactions(block_number);
CREATE INDEX IF NOT EXISTS idx_eth_tx_time ON eth_transactions(timestamp);
CREATE INDEX IF NOT EXISTS idx_btc_tx_height ON btc_transactions(block_height);
CREATE INDEX IF NOT EXISTS idx_btc_tx_time ON btc_transactions(timestamp);
CREATE INDEX IF NOT EXISTS idx_eth_tx_from ON eth_transactions(from_address);
CREATE INDEX IF NOT EXISTS idx_eth_tx_to ON eth_transactions(to_address);
CREATE INDEX IF NOT EXISTS idx_btc_utxo_address ON btc_utxos(address) WHERE spent_txid IS NULL;
