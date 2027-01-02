-- name: ListarExperiencias :many
SELECT * FROM experiencia
ORDER BY inicio DESC, id DESC;

-- name: CriarExperiencia :one
INSERT INTO experiencia (cargo, empresa, inicio, fim, descricao, contrato, modalidade, local, ativo)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: EditarExperiencia :one
UPDATE experiencia SET
    cargo = ?,
    empresa = ?,
    inicio = ?,
    fim = ?,
    descricao = ?,
    contrato = ?,
    modalidade = ?,
    local = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverExperiencia :one
DELETE FROM experiencia
WHERE id = ?
RETURNING id;
