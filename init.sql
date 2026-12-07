-- Property maintenance / work-order tracker
-- PostgreSQL schema seed data.

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    wallet_address VARCHAR(42) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO users
(email, wallet_address)
VALUES
('maintenance@example.com', '0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC'),
('admin@example.com', '0x70997970C51812dc3A010C7d01b50e0d17dc79C8');

CREATE TABLE IF NOT EXISTS work_orders (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_address                VARCHAR(255) NOT NULL,
    title                 VARCHAR(255) NOT NULL,
    description           TEXT NOT NULL DEFAULT '',

    category              VARCHAR(30) NOT NULL
                          CHECK (category IN (
                              'hvac',
                              'plumbing',
                              'electrical',
                              'roofing',
                              'appliance',
                              'general'
                          )),

    priority              VARCHAR(20) NOT NULL DEFAULT 'normal'
                          CHECK (priority IN (
                              'low',
                              'normal',
                              'high',
                              'urgent'
                          )),

    status                VARCHAR(30) NOT NULL DEFAULT 'submitted'
                          CHECK (status IN (
                              'submitted',
                              'in_review',
                              'assigned',
                              'in_progress',
                              'completed',
                              'closed',
                              'reopened'
                          )),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assignee_id               UUID REFERENCES users(id) ON DELETE SET NULL,
    token_id NUMERIC(78, 0)
);

CREATE TABLE IF NOT EXISTS work_order_events (
    id          UUID PRIMARY KEY,
    work_order_id UUID NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    actor_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type  VARCHAR(100) NOT NULL,
    from_status VARCHAR(30),
    to_status   VARCHAR(30),
    details     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS blockchain_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    event_id UUID NOT NULL UNIQUE,
    event_id_hash BYTEA,
    work_order_id UUID NOT NULL,
    work_order_id_hash BYTEA,
    contract_event_type SMALLINT NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    payload_hash BYTEA,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'processing',
            'submitted',
            'failed',
            'confirmed'
        )),

    tx_hash VARCHAR(66),
    
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    locked_at TIMESTAMPTZ,
    last_error TEXT,

    confirmed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    operation VARCHAR(30) NOT NULL DEFAULT 'audit',
    recipient_address VARCHAR(42),
    -- Not BIGINT, which would restrict uint256 token ID range
    token_id NUMERIC(78, 0)
);

CREATE UNIQUE INDEX idx_blockchain_outbox_event_id_hash
ON blockchain_outbox(event_id_hash);

CREATE UNIQUE INDEX uq_blockchain_outbox_nft_burn
ON blockchain_outbox (work_order_id)
WHERE operation = 'nft_burn';

CREATE INDEX IF NOT EXISTS idx_blockchain_outbox_pending
ON blockchain_outbox (next_attempt_at, created_at)
WHERE status IN ('pending', 'failed');

CREATE TABLE IF NOT EXISTS indexed_chain_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    chain_id BIGINT NOT NULL,

    -- Original UUIDs are resolved through the outbox.
    event_id UUID,
    work_order_id UUID,

    -- Actual identifiers emitted by Solidity.
    event_id_hash BYTEA NOT NULL
        CHECK (octet_length(event_id_hash) = 32),

    work_order_id_hash BYTEA NOT NULL
        CHECK (octet_length(work_order_id_hash) = 32),

    event_type SMALLINT NOT NULL,
    actor_address VARCHAR(42) NOT NULL,
    payload_hash BYTEA NOT NULL
        CHECK (octet_length(payload_hash) = 32),

    event_timestamp TIMESTAMPTZ NOT NULL,

    transaction_hash VARCHAR(66) NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,

    verification_status VARCHAR(20) NOT NULL
        DEFAULT 'pending'
        CHECK (
            verification_status IN (
                'verified',
                'mismatch',
                'unmatched'
            )
        ),

    indexed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (chain_id, transaction_hash, log_index)
);

CREATE INDEX IF NOT EXISTS idx_indexed_chain_events_event_id_hash
ON indexed_chain_events(event_id_hash);

CREATE INDEX IF NOT EXISTS idx_indexed_chain_events_work_order_id_hash
ON indexed_chain_events(work_order_id_hash);

CREATE TABLE IF NOT EXISTS indexer_checkpoints (
    chain_id        BIGINT UNIQUE PRIMARY KEY,
    last_block      BIGINT NOT NULL DEFAULT 0,
    last_block_hash VARCHAR(66),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO indexer_checkpoints (chain_id, last_block)
VALUES (1337, 0)
ON CONFLICT DO NOTHING;

CREATE TABLE indexed_nft_events (
    id BIGSERIAL PRIMARY KEY,
    chain_id BIGINT NOT NULL,

    event_type VARCHAR(30) NOT NULL,

    work_order_id UUID,
    work_order_id_hash BYTEA,

    token_id NUMERIC(78, 0) NOT NULL,
    from_address VARCHAR(42),
    to_address VARCHAR(42),

    transaction_hash VARCHAR(66) NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash VARCHAR(66) NOT NULL,
    log_index BIGINT NOT NULL,

    indexed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_indexed_nft_event
        UNIQUE (chain_id, transaction_hash, log_index)
);

COMMIT;
