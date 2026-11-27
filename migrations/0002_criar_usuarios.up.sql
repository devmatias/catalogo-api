CREATE TABLE IF NOT EXISTS usuarios (
    id SERIAL PRIMARY KEY,
    nome TEXT NOT NULL UNIQUE,
    senha_hash TEXT NOT NULL,
    role TEXT NOT NULL
);

INSERT INTO usuarios (nome, senha_hash, role) VALUES
    ('admin', '$2a$10$bXMVWUYkTAJP8lnthp3pRO0c0mAY/e23fwXw1NSzbwK8.uEQ3wSza', 'admin'),
    ('joao', '$2a$10$pEq/Wnr/ihyrf2rGG/018.zhGgIwVHfISl/rp.CLjdz9a5KFKEhVm', 'user')
ON CONFLICT (nome) DO NOTHING;
