-- name: ListarRealizacoes :many
SELECT * FROM realizacao
ORDER BY id;

-- name: CriarRealizacao :one
INSERT INTO realizacao (texto, experiencia_id, projeto_id, ativo)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: EditarRealizacao :one
UPDATE realizacao SET
    texto = ?,
    experiencia_id = ?,
    projeto_id = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverRealizacao :one
DELETE FROM realizacao
WHERE id = ?
RETURNING id;
