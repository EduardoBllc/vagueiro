-- name: CriarBusca :one
INSERT INTO busca (situacao, iniciada_em)
VALUES (?, ?)
RETURNING *;

-- name: ListarBuscas :many
SELECT * FROM busca
ORDER BY iniciada_em DESC, id DESC;
