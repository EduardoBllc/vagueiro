-- name: ListarFormacoes :many
SELECT * FROM formacao
ORDER BY inicio DESC, id DESC;

-- name: CriarFormacao :one
INSERT INTO formacao (curso, instituicao, situacao, grau, inicio, fim, ativo)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: EditarFormacao :one
UPDATE formacao SET
    curso = ?,
    instituicao = ?,
    situacao = ?,
    grau = ?,
    inicio = ?,
    fim = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverFormacao :one
DELETE FROM formacao
WHERE id = ?
RETURNING id;
