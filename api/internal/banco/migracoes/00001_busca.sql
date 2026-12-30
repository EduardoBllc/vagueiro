-- +goose Up
CREATE TABLE busca (
    id INTEGER PRIMARY KEY,
    situacao TEXT NOT NULL CHECK (situacao IN ('em_andamento', 'concluida', 'interrompida')),
    iniciada_em DATETIME NOT NULL,
    terminada_em DATETIME
);

-- +goose Down
DROP TABLE busca;
