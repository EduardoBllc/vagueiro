-- name: ListarIdiomas :many
SELECT * FROM idioma
ORDER BY nome;

-- name: CriarIdioma :one
INSERT INTO idioma (nome, nivel, ativo)
VALUES (?, ?, ?)
RETURNING *;

-- name: EditarIdioma :one
UPDATE idioma SET
    nome = ?,
    nivel = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverIdioma :one
DELETE FROM idioma
WHERE id = ?
RETURNING id;
