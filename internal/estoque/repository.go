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
//
// Duas instruções, não um único upsert: o Postgres valida a constraint CHECK
// contra a linha candidata do INSERT (produto_id, delta) antes de detectar o
// conflito e ir para o caminho de UPDATE — então um `INSERT ... ON CONFLICT DO
// UPDATE SET quantidade = estoque.quantidade + $delta` falharia sempre que
// delta fosse negativo, mesmo quando o resultado real seria válido. Separar em
// "garantir que a linha existe" (candidato sempre (produto_id, 0), nunca viola
// o CHECK) e "aplicar o delta" (um UPDATE comum, que valida o CHECK contra o
// valor final) evita esse problema sem reabrir a janela leitura-decisão-escrita.
func (r *Repository) Ajustar(ctx context.Context, produtoID int, delta int) (int, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO estoque (produto_id, quantidade) VALUES ($1, 0)
		 ON CONFLICT (produto_id) DO NOTHING`,
		produtoID,
	)
	if err != nil {
		if ehViolacaoDeChaveEstrangeira(err) {
			return 0, ErrProdutoNaoEncontrado
		}
		return 0, err
	}

	var quantidade int
	err = r.db.QueryRowContext(ctx,
		`UPDATE estoque SET quantidade = quantidade + $2 WHERE produto_id = $1 RETURNING quantidade`,
		produtoID, delta,
	).Scan(&quantidade)
	if err != nil {
		if ehViolacaoDeCheck(err) {
			return 0, ErrEstoqueInsuficiente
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
