package notificacoes

import "time"

// Notificacao representa um aviso persistido para um usuário.
type Notificacao struct {
	ID        int       `json:"id"`
	UsuarioID int       `json:"usuario_id"`
	Mensagem  string    `json:"mensagem"`
	Lida      bool      `json:"lida"`
	CriadoEm  time.Time `json:"criado_em"`
}
