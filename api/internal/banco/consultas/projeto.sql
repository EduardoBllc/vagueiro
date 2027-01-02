-- name: ListarProjetos :many
SELECT * FROM projeto
ORDER BY inicio DESC, id DESC;

-- name: CriarProjeto :one
INSERT INTO projeto (nome, descricao, link, inicio, fim, experiencia_id, ativo)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: EditarProjeto :one
UPDATE projeto SET
    nome = ?,
    descricao = ?,
    link = ?,
    inicio = ?,
    fim = ?,
    experiencia_id = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverProjeto :one
DELETE FROM projeto
WHERE id = ?
RETURNING id;
