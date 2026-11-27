package produtos

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrSKUDuplicado é retornado quando já existe um produto com o mesmo SKU.
var ErrSKUDuplicado = errors.New("sku já cadastrado")

// ErrNaoEncontrado é retornado quando o produto buscado não existe.
var ErrNaoEncontrado = errors.New("produto não encontrado")

// Repository dá acesso à tabela `produtos` no Postgres.
type Repository struct {
	db *sql.DB
}

// NovoRepository cria um Repository a partir de uma conexão já aberta.
func NovoRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Criar insere um novo produto e devolve o produto com o id gerado.
func (r *Repository) Criar(ctx context.Context, p Produto) (Produto, error) {
	linha := r.db.QueryRowContext(ctx,
		`INSERT INTO produtos (sku, nome, preco) VALUES ($1, $2, $3)
		 RETURNING id, sku, nome, preco, criado_em`,
		p.SKU, p.Nome, p.Preco,
	)
	var criado Produto
	err := linha.Scan(&criado.ID, &criado.SKU, &criado.Nome, &criado.Preco, &criado.CriadoEm)
	if err != nil {
		if ehViolacaoDeUnicidade(err) {
			return Produto{}, ErrSKUDuplicado
		}
		return Produto{}, err
	}
	return criado, nil
}

// ListarTodos devolve todos os produtos cadastrados.
func (r *Repository) ListarTodos(ctx context.Context) ([]Produto, error) {
	linhas, err := r.db.QueryContext(ctx,
		`SELECT id, sku, nome, preco, criado_em FROM produtos ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	var produtos []Produto
	for linhas.Next() {
		var p Produto
		if err := linhas.Scan(&p.ID, &p.SKU, &p.Nome, &p.Preco, &p.CriadoEm); err != nil {
			return nil, err
		}
		produtos = append(produtos, p)
	}
	return produtos, linhas.Err()
}

// BuscarPorID busca um produto pelo id.
func (r *Repository) BuscarPorID(ctx context.Context, id int) (Produto, error) {
	linha := r.db.QueryRowContext(ctx,
		`SELECT id, sku, nome, preco, criado_em FROM produtos WHERE id = $1`,
		id,
	)
	var p Produto
	err := linha.Scan(&p.ID, &p.SKU, &p.Nome, &p.Preco, &p.CriadoEm)
	if errors.Is(err, sql.ErrNoRows) {
		return Produto{}, ErrNaoEncontrado
	}
	if err != nil {
		return Produto{}, err
	}
	return p, nil
}

// Atualizar atualiza nome e preço de um produto existente.
func (r *Repository) Atualizar(ctx context.Context, id int, nome string, preco float64) (Produto, error) {
	linha := r.db.QueryRowContext(ctx,
		`UPDATE produtos SET nome = $1, preco = $2 WHERE id = $3
		 RETURNING id, sku, nome, preco, criado_em`,
		nome, preco, id,
	)
	var p Produto
	err := linha.Scan(&p.ID, &p.SKU, &p.Nome, &p.Preco, &p.CriadoEm)
	if errors.Is(err, sql.ErrNoRows) {
		return Produto{}, ErrNaoEncontrado
	}
	if err != nil {
		return Produto{}, err
	}
	return p, nil
}

// Remover remove um produto pelo id.
func (r *Repository) Remover(ctx context.Context, id int) error {
	resultado, err := r.db.ExecContext(ctx, `DELETE FROM produtos WHERE id = $1`, id)
	if err != nil {
		return err
	}
	linhasAfetadas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if linhasAfetadas == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// ehViolacaoDeUnicidade detecta a violação de uma constraint UNIQUE do Postgres
// (código SQLSTATE 23505), sem depender do texto da mensagem de erro.
func ehViolacaoDeUnicidade(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
