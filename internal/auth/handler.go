package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// Handler expõe os endpoints HTTP de autenticação.
type Handler struct {
	repo *Repository
}

// NovoHandler cria um Handler a partir do repository de usuários.
func NovoHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

type requisicaoLogin struct {
	Usuario string `json:"usuario"`
	Senha   string `json:"senha"`
}

type respostaLogin struct {
	Token string `json:"token"`
}

// HandlerLogin trata POST /login: verifica usuário/senha e, se corretos, emite um JWT.
func (h *Handler) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	var req requisicaoLogin
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return
	}

	usuario, err := h.repo.BuscarUsuario(r.Context(), req.Usuario)
	if errors.Is(err, ErrUsuarioNaoEncontrado) {
		http.Error(w, "usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(usuario.SenhaHash), []byte(req.Senha)) != nil {
		http.Error(w, "usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}

	token, err := GerarToken(usuario.Nome, usuario.Role)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respostaLogin{Token: token})
}
