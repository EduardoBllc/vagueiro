-- name: ListarTecnologias :many
SELECT * FROM tecnologia
ORDER BY nome;

-- name: CriarTecnologia :one
INSERT INTO tecnologia (nome, nivel, uso, ativo)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: EditarTecnologia :one
UPDATE tecnologia SET
    nome = ?,
    nivel = ?,
    uso = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverTecnologia :one
DELETE FROM tecnologia
WHERE id = ?
RETURNING id;

-- name: ListarExperienciasDasTecnologias :many
SELECT * FROM tecnologia_experiencia
ORDER BY tecnologia_id, experiencia_id;

-- name: LigarExperienciaATecnologia :exec
INSERT INTO tecnologia_experiencia (tecnologia_id, experiencia_id)
VALUES (?, ?);

-- name: DesligarExperienciasDaTecnologia :exec
DELETE FROM tecnologia_experiencia
WHERE tecnologia_id = ?;

-- name: ListarProjetosDasTecnologias :many
SELECT * FROM tecnologia_projeto
ORDER BY tecnologia_id, projeto_id;

-- name: LigarProjetoATecnologia :exec
INSERT INTO tecnologia_projeto (tecnologia_id, projeto_id)
VALUES (?, ?);

-- name: DesligarProjetosDaTecnologia :exec
DELETE FROM tecnologia_projeto
WHERE tecnologia_id = ?;
