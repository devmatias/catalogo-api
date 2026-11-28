CREATE TABLE IF NOT EXISTS estoque (
    produto_id INTEGER PRIMARY KEY REFERENCES produtos(id),
    quantidade INTEGER NOT NULL CHECK (quantidade >= 0)
);
