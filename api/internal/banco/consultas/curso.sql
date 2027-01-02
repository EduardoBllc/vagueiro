-- name: ListarCursos :many
SELECT * FROM curso
ORDER BY data DESC, id DESC;

-- name: CriarCurso :one
INSERT INTO curso (nome, emissor, data, carga_horaria, link, ativo)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: EditarCurso :one
UPDATE curso SET
    nome = ?,
    emissor = ?,
    data = ?,
    carga_horaria = ?,
    link = ?,
    ativo = COALESCE(sqlc.narg('ativo'), ativo)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: RemoverCurso :one
DELETE FROM curso
WHERE id = ?
RETURNING id;
