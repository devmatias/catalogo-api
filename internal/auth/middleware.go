package auth

import (
	"context"
	"net/http"
	"strings"
)

type chaveContexto string

const chaveClaims chaveContexto = "claims"

// ComAutenticacao exige um header "Authorization: Bearer <token>" válido antes de
// encaminhar a requisição para o próximo handler. Os claims validados ficam
// disponíveis no contexto da requisição (ver ClaimsDoContexto).
func ComAutenticacao(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cabecalho := r.Header.Get("Authorization")
		if !strings.HasPrefix(cabecalho, "Bearer ") {
			http.Error(w, "token ausente", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimPrefix(cabecalho, "Bearer ")

		claims, err := ValidarToken(tokenString)
		if err != nil {
			http.Error(w, "token inválido ou expirado", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), chaveClaims, claims)
		proximo.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ComRole exige que o claim "role" do token seja igual ao papel informado.
// Deve vir depois de ComAutenticacao na cadeia, pois depende dos claims no contexto.
func ComRole(role string, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsDoContexto(r.Context())
		if !ok || claims.Role != role {
			http.Error(w, "sem permissão", http.StatusForbidden)
			return
		}
		proximo.ServeHTTP(w, r)
	})
}

// ClaimsDoContexto recupera os claims colocados no contexto por ComAutenticacao.
func ClaimsDoContexto(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(chaveClaims).(*Claims)
	return claims, ok
}

