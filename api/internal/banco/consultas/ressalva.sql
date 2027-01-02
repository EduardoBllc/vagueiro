-- name: ListarRessalvas :many
SELECT * FROM ressalva
ORDER BY id;

-- name: CriarRessalva :one
INSERT INTO ressalva (texto, sobre_perfil, experiencia_id, projeto_id, realizacao_id, formacao_id, curso_id, idioma_id, tecnologia_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: EditarRessalva :one
UPDATE ressalva SET
    texto = ?,
    sobre_perfil = ?,
    experiencia_id = ?,
    projeto_id = ?,
    realizacao_id = ?,
    formacao_id = ?,
    curso_id = ?,
    idioma_id = ?,
    tecnologia_id = ?
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverRessalva :one
DELETE FROM ressalva
WHERE id = ?
RETURNING id;
