package main

import (
	"context"
	"log"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"catalogo-api/internal/auth"
	"catalogo-api/internal/cache"
	"catalogo-api/internal/config"
	"catalogo-api/internal/db"
	"catalogo-api/internal/estoque"
	"catalogo-api/internal/events"
	"catalogo-api/internal/notificacoes"
	"catalogo-api/internal/pedidos"
	"catalogo-api/internal/produtos"
)

func main() {
	cfg := config.Load()
	auth.DefinirSegredo(cfg.JWTSecret)

	log.Println("aplicando migrations pendentes...")
	m, err := migrate.New("file://migrations", cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("erro ao preparar migrations: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("erro ao aplicar migrations: %v", err)
	}

	conexao, err := db.Connect(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("erro ao conectar no Postgres: %v", err)
	}

	redisCliente, err := cache.Connect(cfg.RedisAddr)
	if err != nil {
		log.Fatalf("erro ao conectar no Redis: %v", err)
	}

	publisher, err := events.Connect(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("erro ao conectar no RabbitMQ: %v", err)
	}
	defer publisher.Close()

	authRepo := auth.NovoRepository(conexao)
	authHandler := auth.NovoHandler(authRepo)

	produtosRepo := produtos.NovoRepository(conexao)
	produtosService := produtos.NovoService(produtosRepo, redisCliente, publisher)
	produtosHandler := produtos.NovoHandler(produtosService)

	estoqueRepo := estoque.NovoRepository(conexao)
	estoqueHandler := estoque.NovoHandler(estoqueRepo)

	notificacoesRepo := notificacoes.NovoRepository(conexao)
	notificacoesConsumidor, err := notificacoes.NovoConsumidor(cfg.RabbitMQURL, notificacoesRepo)
	if err != nil {
		log.Fatalf("erro ao conectar o consumidor de notificacoes: %v", err)
	}
	defer notificacoesConsumidor.Close()
	notificacoesHandler := notificacoes.NovoHandler(notificacoesRepo, authRepo)

	pedidosRepo := pedidos.NovoRepository(conexao)
	pedidosService := pedidos.NovoService(pedidosRepo, publisher)
	pedidosHandler := pedidos.NovoHandler(pedidosService, authRepo)

	go func() {
		if err := notificacoesConsumidor.Iniciar(context.Background()); err != nil {
			log.Printf("aviso: consumidor de notificacoes parou: %v", err)
		}
	}()
	log.Println("consumidor de notificacoes escutando a fila")

	mux := http.NewServeMux()

	mux.HandleFunc("POST /login", authHandler.HandlerLogin)

	mux.Handle("GET /produtos", auth.ComAutenticacao(http.HandlerFunc(produtosHandler.Listar)))
	mux.Handle("GET /produtos/{id}", auth.ComAutenticacao(http.HandlerFunc(produtosHandler.BuscarPorID)))
	mux.Handle("POST /produtos", auth.ComAutenticacao(auth.ComRole("admin", http.HandlerFunc(produtosHandler.Criar))))
	mux.Handle("PUT /produtos/{id}", auth.ComAutenticacao(auth.ComRole("admin", http.HandlerFunc(produtosHandler.Atualizar))))
	mux.Handle("DELETE /produtos/{id}", auth.ComAutenticacao(auth.ComRole("admin", http.HandlerFunc(produtosHandler.Remover))))

	mux.Handle("GET /estoque/{produto_id}", auth.ComAutenticacao(http.HandlerFunc(estoqueHandler.ConsultarQuantidade)))
	mux.Handle("POST /estoque/{produto_id}/ajustar", auth.ComAutenticacao(auth.ComRole("admin", http.HandlerFunc(estoqueHandler.Ajustar))))

	mux.Handle("GET /notificacoes", auth.ComAutenticacao(http.HandlerFunc(notificacoesHandler.Listar)))

	mux.Handle("POST /pedidos", auth.ComAutenticacao(http.HandlerFunc(pedidosHandler.Criar)))
	mux.Handle("GET /pedidos", auth.ComAutenticacao(http.HandlerFunc(pedidosHandler.Listar)))

	log.Printf("servidor escutando na porta %s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
