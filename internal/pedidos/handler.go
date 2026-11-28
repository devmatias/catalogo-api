package pedidos

import (
	"encoding/json"
	"errors"
	"net/http"

	"catalogo-api/internal/auth"
)

// Handler expõe os endpoints HTTP de pedidos.
type Handler struct {
	service  *Service
	authRepo *auth.Repository
}

// NovoHandler cria um Handler a partir do service de pedidos e do repository
// de usuários (usado só para resolver claims.Usuario -> usuario_id).
func NovoHandler(service *Service, authRepo *auth.Repository) *Handler {
	return &Handler{service: service, authRepo: authRepo}
}

// Criar trata POST /pedidos: recebe uma lista de itens (produto_id, quantidade) em JSON.
func (h *Handler) Criar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsDoContexto(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	var itens []ItemPedidoEntrada
	if err := json.NewDecoder(r.Body).Decode(&itens); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}
	if len(itens) == 0 {
		http.Error(w, "o pedido precisa de ao menos um item", http.StatusBadRequest)
		return
	}

	usuario, err := h.authRepo.BuscarUsuario(r.Context(), claims.Usuario)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	pedido, err := h.service.Criar(r.Context(), usuario.ID, itens)
	if errors.Is(err, ErrProdutoNaoEncontrado) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if errors.Is(err, ErrEstoqueInsuficiente) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(pedido)
}

// Listar trata GET /pedidos: lista os pedidos do usuário autenticado.
func (h *Handler) Listar(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsDoContexto(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	usuario, err := h.authRepo.BuscarUsuario(r.Context(), claims.Usuario)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	pedidos, err := h.service.ListarPorUsuario(r.Context(), usuario.ID)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pedidos)
}
