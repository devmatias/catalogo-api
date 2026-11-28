package pedidos

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrProdutoNaoEncontrado é retornado quando um item do pedido referencia um produto inexistente.
var ErrProdutoNaoEncontrado = errors.New("produto não encontrado")

// ErrEstoqueInsuficiente é retornado quando um item do pedido não tem estoque suficiente.
var ErrEstoqueInsuficiente = errors.New("estoque insuficiente")

// Repository dá acesso às tabelas `pedidos` e `itens_pedido` no Postgres.
type Repository struct {
	db *sql.DB
}

// NovoRepository cria um Repository a partir de uma conexão já aberta.
func NovoRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Criar cria o pedido e seus itens, baixa o estoque de cada produto, tudo numa
// única transação: se qualquer item falhar, nada é persistido.
func (r *Repository) Criar(ctx context.Context, usuarioID int, itensEntrada []ItemPedidoEntrada) (Pedido, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Pedido{}, err
	}
	defer tx.Rollback()

	var pedido Pedido
	err = tx.QueryRowContext(ctx,
		`INSERT INTO pedidos (usuario_id) VALUES ($1) RETURNING id, usuario_id, status, criado_em`,
		usuarioID,
	).Scan(&pedido.ID, &pedido.UsuarioID, &pedido.Status, &pedido.CriadoEm)
	if err != nil {
		return Pedido{}, err
	}

	for _, entrada := range itensEntrada {
		var preco float64
		err := tx.QueryRowContext(ctx,
			"SELECT preco FROM produtos WHERE id = $1", entrada.ProdutoID,
		).Scan(&preco)
		if errors.Is(err, sql.ErrNoRows) {
			return Pedido{}, ErrProdutoNaoEncontrado
		}
		if err != nil {
			return Pedido{}, err
		}

		// Duas instruções, não um único upsert -- mesmo motivo do
		// estoque.Repository.Ajustar: o Postgres valida o CHECK contra a
		// linha candidata do INSERT antes de resolver o conflito.
		_, err = tx.ExecContext(ctx,
			`INSERT INTO estoque (produto_id, quantidade) VALUES ($1, 0)
			 ON CONFLICT (produto_id) DO NOTHING`,
			entrada.ProdutoID,
		)
		if err != nil {
			return Pedido{}, err
		}

		_, err = tx.ExecContext(ctx,
			`UPDATE estoque SET quantidade = quantidade + $2 WHERE produto_id = $1`,
			entrada.ProdutoID, -entrada.Quantidade,
		)
		if err != nil {
			if ehViolacaoDeCheck(err) {
				return Pedido{}, ErrEstoqueInsuficiente
			}
			return Pedido{}, err
		}

		var item ItemPedido
		err = tx.QueryRowContext(ctx,
			`INSERT INTO itens_pedido (pedido_id, produto_id, quantidade, preco_unitario)
			 VALUES ($1, $2, $3, $4)
			 RETURNING id, pedido_id, produto_id, quantidade, preco_unitario`,
			pedido.ID, entrada.ProdutoID, entrada.Quantidade, preco,
		).Scan(&item.ID, &item.PedidoID, &item.ProdutoID, &item.Quantidade, &item.PrecoUnitario)
		if err != nil {
			return Pedido{}, err
		}

		pedido.Itens = append(pedido.Itens, item)
	}

	if err := tx.Commit(); err != nil {
		return Pedido{}, err
	}

	return pedido, nil
}

// ListarPorUsuario devolve os pedidos de um usuário, com seus itens, das mais
// recentes para as mais antigas.
func (r *Repository) ListarPorUsuario(ctx context.Context, usuarioID int) ([]Pedido, error) {
	linhasPedidos, err := r.db.QueryContext(ctx,
		`SELECT id, usuario_id, status, criado_em FROM pedidos
		 WHERE usuario_id = $1 ORDER BY criado_em DESC`,
		usuarioID,
	)
	if err != nil {
		return nil, err
	}
	defer linhasPedidos.Close()

	pedidos := []Pedido{}
	for linhasPedidos.Next() {
		var p Pedido
		if err := linhasPedidos.Scan(&p.ID, &p.UsuarioID, &p.Status, &p.CriadoEm); err != nil {
			return nil, err
		}
		pedidos = append(pedidos, p)
	}
	if err := linhasPedidos.Err(); err != nil {
		return nil, err
	}

	for i := range pedidos {
		itens, err := r.buscarItens(ctx, pedidos[i].ID)
		if err != nil {
			return nil, err
		}
		pedidos[i].Itens = itens
	}

	return pedidos, nil
}

func (r *Repository) buscarItens(ctx context.Context, pedidoID int) ([]ItemPedido, error) {
	linhas, err := r.db.QueryContext(ctx,
		`SELECT id, pedido_id, produto_id, quantidade, preco_unitario
		 FROM itens_pedido WHERE pedido_id = $1`,
		pedidoID,
	)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	itens := []ItemPedido{}
	for linhas.Next() {
		var item ItemPedido
		if err := linhas.Scan(&item.ID, &item.PedidoID, &item.ProdutoID, &item.Quantidade, &item.PrecoUnitario); err != nil {
			return nil, err
		}
		itens = append(itens, item)
	}
	return itens, linhas.Err()
}

// ehViolacaoDeCheck detecta a violação de uma constraint CHECK do Postgres (SQLSTATE 23514).
func ehViolacaoDeCheck(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23514"
	}
	return false
}
