package auth

import (
	"context"
	"database/sql"
	"errors"
)

// Usuario representa um usuário persistido na tabela `usuarios`.
type Usuario struct {
	ID        int
	Nome      string
	SenhaHash string
	Role      string
}

// ErrUsuarioNaoEncontrado é retornado quando nenhum usuário com o nome buscado existe.
var ErrUsuarioNaoEncontrado = errors.New("usuário não encontrado")

// Repository dá acesso à tabela `usuarios` no Postgres.
type Repository struct {
	db *sql.DB
}

// NovoRepository cria um Repository a partir de uma conexão já aberta.
func NovoRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// BuscarUsuario busca um usuário pelo nome de login.
func (r *Repository) BuscarUsuario(ctx context.Context, nome string) (Usuario, error) {
	var usuario Usuario
	linha := r.db.QueryRowContext(ctx,
		"SELECT id, nome, senha_hash, role FROM usuarios WHERE nome = $1",
		nome,
	)
	err := linha.Scan(&usuario.ID, &usuario.Nome, &usuario.SenhaHash, &usuario.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrUsuarioNaoEncontrado
	}
	if err != nil {
		return Usuario{}, err
	}
	return usuario, nil
}
