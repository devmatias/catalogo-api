package notificacoes

import (
	"encoding/json"
	"net/http"

	"catalogo-api/internal/auth"
)

// Handler expõe os endpoints HTTP de notificações.
type Handler struct {
	repo     *Repository
	authRepo *auth.Repository
}

// NovoHandler cria um Handler a partir do repository de notificações e do
// repository de usuários (usado só para resolver claims.Usuario -> usuario_id).
func NovoHandler(repo *Repository, authRepo *auth.Repository) *Handler {
	return &Handler{repo: repo, authRepo: authRepo}
}

// Listar trata GET /notificacoes: lista as notificações do usuário autenticado.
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

	notificacoes, err := h.repo.ListarPorUsuario(r.Context(), usuario.ID)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notificacoes)
}
