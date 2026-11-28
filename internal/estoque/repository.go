package estoque

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrEstoqueNaoEncontrado é retornado quando o produto nunca teve um ajuste de estoque registrado.
var ErrEstoqueNaoEncontrado = errors.New("estoque não encontrado para esse produto")

// ErrEstoqueInsuficiente é retornado quando um ajuste deixaria a quantidade negativa.
var ErrEstoqueInsuficiente = errors.New("estoque insuficiente")

// ErrProdutoNaoEncontrado é retornado quando o produto referenciado não existe.
var ErrProdutoNaoEncontrado = errors.New("produto não encontrado")

// Repository dá acesso à tabela `estoque` no Postgres.
type Repository struct {
	db *sql.DB
}

// NovoRepository cria um Repository a partir de uma conexão já aberta.
func NovoRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ConsultarQuantidade busca a quantidade disponível de um produto.
func (r *Repository) ConsultarQuantidade(ctx context.Context, produtoID int) (int, error) {
	var quantidade int
	err := r.db.QueryRowContext(ctx,
		"SELECT quantidade FROM estoque WHERE produto_id = $1",
		produtoID,
	).Scan(&quantidade)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrEstoqueNaoEncontrado
	}
	if err != nil {
		return 0, err
	}
	return quantidade, nil
}

// Ajustar soma `delta` (positivo = entrada, negativo = saída) à quantidade do produto,
// criando o registro se ainda não existir. A quantidade resultante nunca é negativa.
func (r *Repository) Ajustar(ctx context.Context, produtoID int, delta int) (int, error) {
	var quantidade int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO estoque (produto_id, quantidade) VALUES ($1, $2)
		 ON CONFLICT (produto_id) DO UPDATE SET quantidade = estoque.quantidade + $2
		 RETURNING quantidade`,
		produtoID, delta,
	).Scan(&quantidade)
	if err != nil {
		if ehViolacaoDeCheck(err) {
			return 0, ErrEstoqueInsuficiente
		}
		if ehViolacaoDeChaveEstrangeira(err) {
			return 0, ErrProdutoNaoEncontrado
		}
		return 0, err
	}
	return quantidade, nil
}

// ehViolacaoDeCheck detecta a violação de uma constraint CHECK do Postgres (SQLSTATE 23514).
func ehViolacaoDeCheck(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23514"
	}
	return false
}

// ehViolacaoDeChaveEstrangeira detecta a violação de uma constraint FOREIGN KEY (SQLSTATE 23503).
func ehViolacaoDeChaveEstrangeira(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
}
