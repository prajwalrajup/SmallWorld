-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Create objects table
CREATE TABLE IF NOT EXISTS objects (
    id UUID PRIMARY KEY,
    data JSONB NOT NULL,
    embedding VECTOR(1536),  -- Default dimension for OpenAI ada-002
    embedding_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_status CHECK (embedding_status IN ('pending', 'ready'))
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_embedding ON objects USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);  -- Adjust lists based on dataset size

CREATE INDEX IF NOT EXISTS idx_embedding_status ON objects (embedding_status);

CREATE INDEX IF NOT EXISTS idx_data_gin ON objects USING GIN (data);

CREATE INDEX IF NOT EXISTS idx_created_at ON objects (created_at DESC);

-- Create function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to call the function before updates
CREATE TRIGGER update_objects_updated_at
    BEFORE UPDATE ON objects
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Grant permissions (if needed for specific user)
GRANT ALL PRIVILEGES ON TABLE objects TO smallworld;
