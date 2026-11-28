package estoque

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// Handler expõe os endpoints HTTP de estoque. Chama o Repository diretamente
// (sem Service) porque este domínio não tem cache nem evento.
type Handler struct {
	repo *Repository
}

// NovoHandler cria um Handler a partir do repository.
func NovoHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// ConsultarQuantidade trata GET /estoque/{produto_id}.
func (h *Handler) ConsultarQuantidade(w http.ResponseWriter, r *http.Request) {
	produtoID, err := strconv.Atoi(r.PathValue("produto_id"))
	if err != nil {
		http.Error(w, "produto_id inválido", http.StatusBadRequest)
		return
	}

	quantidade, err := h.repo.ConsultarQuantidade(r.Context(), produtoID)
	if errors.Is(err, ErrEstoqueNaoEncontrado) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Estoque{ProdutoID: produtoID, Quantidade: quantidade})
}

type requisicaoAjuste struct {
	Delta int `json:"delta"`
}

// Ajustar trata POST /estoque/{produto_id}/ajustar.
func (h *Handler) Ajustar(w http.ResponseWriter, r *http.Request) {
	produtoID, err := strconv.Atoi(r.PathValue("produto_id"))
	if err != nil {
		http.Error(w, "produto_id inválido", http.StatusBadRequest)
		return
	}

	var req requisicaoAjuste
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}

	quantidade, err := h.repo.Ajustar(r.Context(), produtoID, req.Delta)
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
	json.NewEncoder(w).Encode(Estoque{ProdutoID: produtoID, Quantidade: quantidade})
}
