package produtos

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"catalogo-api/internal/events"
)

// Service orquestra as regras de negócio de produtos: grava/lê via Repository,
// mantém o cache-aside no Redis e publica eventos no RabbitMQ.
type Service struct {
	repo      *Repository
	cache     *redis.Client
	publisher *events.Publisher
}

// NovoService cria um Service a partir de suas dependências.
func NovoService(repo *Repository, cache *redis.Client, publisher *events.Publisher) *Service {
	return &Service{repo: repo, cache: cache, publisher: publisher}
}

// eventoProdutoCriado é o corpo publicado no exchange `catalogo-eventos`.
// O campo Evento identifica o tipo, já que o exchange é fanout (sem routing key).
type eventoProdutoCriado struct {
	Evento  string  `json:"evento"`
	Produto Produto `json:"produto"`
}

// Criar grava o produto e publica o evento `produto.criado`.
// Falha ao publicar o evento não desfaz a criação: o produto já foi persistido
// com sucesso, então é só registrada no log, sem propagar como erro da operação.
func (s *Service) Criar(ctx context.Context, p Produto) (Produto, error) {
	criado, err := s.repo.Criar(ctx, p)
	if err != nil {
		return Produto{}, err
	}

	corpo, err := json.Marshal(eventoProdutoCriado{Evento: "produto.criado", Produto: criado})
	if err != nil {
		log.Printf("aviso: falha ao serializar evento produto.criado: %v", err)
		return criado, nil
	}
	if err := s.publisher.Publish(ctx, corpo); err != nil {
		log.Printf("aviso: falha ao publicar evento produto.criado: %v", err)
	}

	return criado, nil
}

// ListarTodos delega direto ao repository, sem cache.
func (s *Service) ListarTodos(ctx context.Context) ([]Produto, error) {
	return s.repo.ListarTodos(ctx)
}

// BuscarPorID busca o produto seguindo o padrão cache-aside.
func (s *Service) BuscarPorID(ctx context.Context, id int) (Produto, error) {
	chave := chaveCache(id)

	valor, err := s.cache.Get(ctx, chave).Result()
	if err == nil {
		var p Produto
		if err := json.Unmarshal([]byte(valor), &p); err == nil {
			return p, nil
		}
	} else if err != redis.Nil {
		log.Printf("aviso: falha ao ler cache %s: %v", chave, err)
	}

	p, err := s.repo.BuscarPorID(ctx, id)
	if err != nil {
		return Produto{}, err
	}

	if corpo, err := json.Marshal(p); err == nil {
		if err := s.cache.Set(ctx, chave, corpo, 60*time.Second).Err(); err != nil {
			log.Printf("aviso: falha ao gravar cache %s: %v", chave, err)
		}
	}

	return p, nil
}

// Atualizar atualiza o produto e invalida o cache correspondente.
func (s *Service) Atualizar(ctx context.Context, id int, nome string, preco float64) (Produto, error) {
	p, err := s.repo.Atualizar(ctx, id, nome, preco)
	if err != nil {
		return Produto{}, err
	}

	if err := s.cache.Del(ctx, chaveCache(id)).Err(); err != nil {
		log.Printf("aviso: falha ao invalidar cache %s: %v", chaveCache(id), err)
	}

	return p, nil
}

// Remover remove o produto e invalida o cache correspondente.
func (s *Service) Remover(ctx context.Context, id int) error {
	if err := s.repo.Remover(ctx, id); err != nil {
		return err
	}

	if err := s.cache.Del(ctx, chaveCache(id)).Err(); err != nil {
		log.Printf("aviso: falha ao invalidar cache %s: %v", chaveCache(id), err)
	}

	return nil
}

func chaveCache(id int) string {
	return fmt.Sprintf("produto:%d", id)
}
