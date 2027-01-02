-- +goose Up
CREATE TABLE experiencia (
    id INTEGER PRIMARY KEY,
    cargo TEXT NOT NULL,
    empresa TEXT NOT NULL,
    inicio TEXT NOT NULL,
    fim TEXT,
    descricao TEXT,
    contrato TEXT CHECK (contrato IN ('clt', 'pj', 'estagio', 'freelance', 'temporario', 'outro')),
    modalidade TEXT CHECK (modalidade IN ('remoto', 'hibrido', 'presencial')),
    local TEXT,
    ativo BOOLEAN NOT NULL
);

CREATE TABLE projeto (
    id INTEGER PRIMARY KEY,
    nome TEXT NOT NULL,
    descricao TEXT NOT NULL,
    link TEXT,
    inicio TEXT,
    fim TEXT,
    experiencia_id INTEGER REFERENCES experiencia (id),
    ativo BOOLEAN NOT NULL
);

CREATE TABLE realizacao (
    id INTEGER PRIMARY KEY,
    texto TEXT NOT NULL,
    experiencia_id INTEGER REFERENCES experiencia (id),
    projeto_id INTEGER REFERENCES projeto (id),
    ativo BOOLEAN NOT NULL,
    CHECK ((experiencia_id IS NULL) <> (projeto_id IS NULL))
);

-- +goose Down
DROP TABLE realizacao;
DROP TABLE projeto;
DROP TABLE experiencia;
