package notificacoes

import (
	"context"
	"database/sql"
)

// Repository dá acesso à tabela `notificacoes` no Postgres.
type Repository struct {
	db *sql.DB
}

// NovoRepository cria um Repository a partir de uma conexão já aberta.
func NovoRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Criar persiste uma notificação para o usuário destinatário.
func (r *Repository) Criar(ctx context.Context, usuarioID int, mensagem string) (Notificacao, error) {
	var n Notificacao
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO notificacoes (usuario_id, mensagem) VALUES ($1, $2)
		 RETURNING id, usuario_id, mensagem, lida, criado_em`,
		usuarioID, mensagem,
	).Scan(&n.ID, &n.UsuarioID, &n.Mensagem, &n.Lida, &n.CriadoEm)
	if err != nil {
		return Notificacao{}, err
	}
	return n, nil
}

// ListarPorUsuario devolve as notificações de um usuário, das mais recentes para as mais antigas.
func (r *Repository) ListarPorUsuario(ctx context.Context, usuarioID int) ([]Notificacao, error) {
	linhas, err := r.db.QueryContext(ctx,
		`SELECT id, usuario_id, mensagem, lida, criado_em FROM notificacoes
		 WHERE usuario_id = $1 ORDER BY criado_em DESC`,
		usuarioID,
	)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	notificacoes := []Notificacao{}
	for linhas.Next() {
		var n Notificacao
		if err := linhas.Scan(&n.ID, &n.UsuarioID, &n.Mensagem, &n.Lida, &n.CriadoEm); err != nil {
			return nil, err
		}
		notificacoes = append(notificacoes, n)
	}
	return notificacoes, linhas.Err()
}
