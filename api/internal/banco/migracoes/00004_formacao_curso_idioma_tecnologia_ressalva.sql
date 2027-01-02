-- +goose Up
CREATE TABLE formacao (
    id INTEGER PRIMARY KEY,
    curso TEXT NOT NULL,
    instituicao TEXT NOT NULL,
    situacao TEXT NOT NULL CHECK (situacao IN ('em_andamento', 'concluida', 'interrompida')),
    grau TEXT CHECK (
        grau IN ('tecnico', 'tecnologo', 'bacharelado', 'licenciatura', 'especializacao', 'mestrado', 'doutorado')
    ),
    inicio TEXT NOT NULL,
    fim TEXT,
    ativo BOOLEAN NOT NULL
);

CREATE TABLE curso (
    id INTEGER PRIMARY KEY,
    nome TEXT NOT NULL,
    emissor TEXT NOT NULL,
    data TEXT,
    carga_horaria INTEGER CHECK (carga_horaria > 0),
    link TEXT,
    ativo BOOLEAN NOT NULL
);

CREATE TABLE idioma (
    id INTEGER PRIMARY KEY,
    nome TEXT NOT NULL COLLATE NOCASE UNIQUE,
    nivel TEXT NOT NULL CHECK (
        nivel IN ('basico', 'intermediario', 'avancado', 'fluente', 'nativo', 'a1', 'a2', 'b1', 'b2', 'c1', 'c2')
    ),
    ativo BOOLEAN NOT NULL
);

CREATE TABLE tecnologia (
    id INTEGER PRIMARY KEY,
    nome TEXT NOT NULL COLLATE NOCASE UNIQUE,
    nivel TEXT NOT NULL CHECK (nivel IN ('basico', 'intermediario', 'avancado')),
    uso TEXT NOT NULL CHECK (uso IN ('profissional', 'pessoal', 'estudo', 'nao_declarar')),
    ativo BOOLEAN NOT NULL
);

CREATE TABLE tecnologia_experiencia (
    tecnologia_id INTEGER NOT NULL REFERENCES tecnologia (id) ON DELETE CASCADE,
    experiencia_id INTEGER NOT NULL REFERENCES experiencia (id) ON DELETE CASCADE,
    PRIMARY KEY (tecnologia_id, experiencia_id)
);

CREATE TABLE tecnologia_projeto (
    tecnologia_id INTEGER NOT NULL REFERENCES tecnologia (id) ON DELETE CASCADE,
    projeto_id INTEGER NOT NULL REFERENCES projeto (id) ON DELETE CASCADE,
    PRIMARY KEY (tecnologia_id, projeto_id)
);

-- Sem nenhuma ligação, a ressalva vale para a base inteira.
CREATE TABLE ressalva (
    id INTEGER PRIMARY KEY,
    texto TEXT NOT NULL,
    sobre_perfil BOOLEAN NOT NULL,
    experiencia_id INTEGER REFERENCES experiencia (id) ON DELETE CASCADE,
    projeto_id INTEGER REFERENCES projeto (id) ON DELETE CASCADE,
    realizacao_id INTEGER REFERENCES realizacao (id) ON DELETE CASCADE,
    formacao_id INTEGER REFERENCES formacao (id) ON DELETE CASCADE,
    curso_id INTEGER REFERENCES curso (id) ON DELETE CASCADE,
    idioma_id INTEGER REFERENCES idioma (id) ON DELETE CASCADE,
    tecnologia_id INTEGER REFERENCES tecnologia (id) ON DELETE CASCADE,
    CHECK (
        sobre_perfil
        + (experiencia_id IS NOT NULL)
        + (projeto_id IS NOT NULL)
        + (realizacao_id IS NOT NULL)
        + (formacao_id IS NOT NULL)
        + (curso_id IS NOT NULL)
        + (idioma_id IS NOT NULL)
        + (tecnologia_id IS NOT NULL) <= 1
    )
);

-- +goose Down
DROP TABLE ressalva;
DROP TABLE tecnologia_projeto;
DROP TABLE tecnologia_experiencia;
DROP TABLE tecnologia;
DROP TABLE idioma;
DROP TABLE curso;
DROP TABLE formacao;
