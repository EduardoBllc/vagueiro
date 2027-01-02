-- name: ConsultarPerfil :one
SELECT * FROM perfil;

-- name: GravarPerfil :exec
INSERT INTO perfil (id, nome, titulo, resumo, email, telefone, local)
VALUES (1, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    nome = excluded.nome,
    titulo = excluded.titulo,
    resumo = excluded.resumo,
    email = excluded.email,
    telefone = excluded.telefone,
    local = excluded.local;

-- name: ListarLinksDoPerfil :many
SELECT endereco FROM perfil_link
ORDER BY posicao;

-- name: CriarLinkDoPerfil :exec
INSERT INTO perfil_link (posicao, endereco)
VALUES (?, ?);

-- name: RemoverLinksDoPerfil :exec
DELETE FROM perfil_link;
