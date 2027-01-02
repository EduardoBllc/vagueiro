-- +goose Up
CREATE TABLE perfil (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    nome TEXT NOT NULL,
    titulo TEXT,
    resumo TEXT,
    email TEXT,
    telefone TEXT,
    local TEXT
);

CREATE TABLE perfil_link (
    posicao INTEGER PRIMARY KEY,
    endereco TEXT NOT NULL
);

-- +goose Down
DROP TABLE perfil_link;
DROP TABLE perfil;
