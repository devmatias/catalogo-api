package auth

// Usuario representa um usuário do sistema, com a senha já em formato hash.
// Lista fixa em memória (ver design.md) — sem cadastro real, só o suficiente
// para exercitar login + JWT + RBAC de ponta a ponta.
type Usuario struct {
	Nome      string
	SenhaHash string
	Role      string
}

// usuarios: senha "admin123" para o usuário admin, "user123" para joao.
// Hashes gerados com bcrypt.GenerateFromPassword (custo padrão).
var usuarios = map[string]Usuario{
	"admin": {
		Nome:      "admin",
		SenhaHash: "$2a$10$bXMVWUYkTAJP8lnthp3pRO0c0mAY/e23fwXw1NSzbwK8.uEQ3wSza",
		Role:      "admin",
	},
	"joao": {
		Nome:      "joao",
		SenhaHash: "$2a$10$pEq/Wnr/ihyrf2rGG/018.zhGgIwVHfISl/rp.CLjdz9a5KFKEhVm",
		Role:      "user",
	},
}

// BuscarUsuario procura um usuário pelo nome. O segundo retorno indica se foi encontrado.
func BuscarUsuario(nome string) (Usuario, bool) {
	usuario, encontrado := usuarios[nome]
	return usuario, encontrado
}
