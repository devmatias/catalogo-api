package produtos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// Handler expõe os endpoints HTTP de produtos.
type Handler struct {
	service *Service
}

// NovoHandler cria um Handler a partir do service.
func NovoHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type requisicaoProduto struct {
	SKU   string  `json:"sku"`
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
}

// Criar trata POST /produtos.
func (h *Handler) Criar(w http.ResponseWriter, r *http.Request) {
	var req requisicaoProduto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}

	criado, err := h.service.Criar(r.Context(), Produto{SKU: req.SKU, Nome: req.Nome, Preco: req.Preco})
	if errors.Is(err, ErrSKUDuplicado) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(criado)
}

// Listar trata GET /produtos.
func (h *Handler) Listar(w http.ResponseWriter, r *http.Request) {
	produtos, err := h.service.ListarTodos(r.Context())
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produtos)
}

// BuscarPorID trata GET /produtos/{id}.
func (h *Handler) BuscarPorID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	produto, err := h.service.BuscarPorID(r.Context(), id)
	if errors.Is(err, ErrNaoEncontrado) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produto)
}

// Atualizar trata PUT /produtos/{id}.
func (h *Handler) Atualizar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	var req requisicaoProduto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}

	atualizado, err := h.service.Atualizar(r.Context(), id, req.Nome, req.Preco)
	if errors.Is(err, ErrNaoEncontrado) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(atualizado)
}

// Remover trata DELETE /produtos/{id}.
func (h *Handler) Remover(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	err = h.service.Remover(r.Context(), id)
	if errors.Is(err, ErrNaoEncontrado) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
