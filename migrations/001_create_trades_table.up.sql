CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE trades (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trade_id UUID NOT NULL UNIQUE DEFAULT uuid_generate_v4(),
    symbol VARCHAR(50) NOT NULL,
    price DECIMAL(20, 8) NOT NULL,
    size DECIMAL(20, 8) NOT NULL,
    timestamp BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes for better query performance
CREATE INDEX idx_trades_symbol ON trades(symbol);
CREATE INDEX idx_trades_timestamp ON trades(timestamp);
CREATE INDEX idx_trades_symbol_timestamp ON trades(symbol, timestamp);

-- Create a composite index for the most common query pattern
CREATE INDEX idx_trades_symbol_timestamp_desc ON trades(symbol, timestamp DESC);
