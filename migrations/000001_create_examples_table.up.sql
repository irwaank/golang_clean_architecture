CREATE TABLE IF NOT EXISTS examples (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    birth_date DATE NOT NULL,
    salary NUMERIC(15, 2) NOT NULL DEFAULT 0, -- Support decimal precision
    number_of_child INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexing UUID karena akan sering dipakai untuk search by ID di public endpoint
CREATE UNIQUE INDEX IF NOT EXISTS idx_examples_uuid ON examples(uuid);