# CLAUDE.md

API REST em Go com banco SQLite embutido: endpoints, regras e banco ficam no mesmo repositório e rodam em um único binário.

- **Projeto / módulo Go:** `goblues-pool`
- **O que a API faz:** SaaS para profissionais de limpeza de piscinas, resolvendo as 5 principais dores do dia a dia do piscineiro.
- **Recursos além de usuário:** <!-- TODO: ex. produto (nome, preço, estoque), pertence a um usuário -->

Se algum TODO acima ainda estiver vazio e a tarefa depender dele, pergunte antes de inventar o domínio.

## Stack

Go 1.26.3. Use estas versões e não atualize sem pedido:

| Pacote                          | Versão  | Uso                                                    |
| ------------------------------- | ------- | ------------------------------------------------------ |
| `github.com/gin-gonic/gin`      | v1.12.0 | HTTP e rotas                                           |
| `gorm.io/gorm`                  | v1.31.2 | ORM                                                    |
| `github.com/glebarez/sqlite`    | v1.11.0 | Driver SQLite em Go puro (compila com `CGO_ENABLED=0`) |
| `github.com/joho/godotenv`      | v1.5.1  | Leitura do `.env`                                      |
| `github.com/swaggo/swag`        | v1.16.6 | Geração do Swagger                                     |
| `github.com/swaggo/gin-swagger` | v1.6.1  | Swagger UI                                             |
| `github.com/swaggo/files`       | v1.0.1  | Arquivos do Swagger UI                                 |
| `github.com/golang-jwt/jwt/v5`  | v5.4.0  | Token de autenticação                                  |
| `golang.org/x/crypto`           | v0.56.0 | Hash de senha (`bcrypt`); mínimo exigido pelo cors     |
| `github.com/gin-contrib/cors`   | v1.7.9  | CORS                                                   |
| `github.com/stretchr/testify`   | v1.12.1 | Asserções nos testes (`assert`, `require`)             |

- `gin-contrib/cors` a partir da v1.7.10 exige Go 1.26.10. Não use `@latest` nele.
- Não troque o driver por `gorm.io/driver/sqlite`, que precisa de CGO.
- Pergunte antes de adicionar qualquer outra dependência.

## Comandos

```bash
make run     # gera o Swagger, compila e sobe a API
make build   # gera o Swagger e compila em bin/server
make docs    # swag init
make test    # go test ./...
make clear   # remove bin/

make docker-test   # roda go vet + go test dentro do estágio de build
make docker-build  # imagem final goblues-pool:latest
make docker-up     # sobe via compose (lê JWT_SECRET e CORS_ALLOWED_ORIGINS do .env)
make docker-down   # derruba (o volume db-data com o SQLite é mantido)
```

O CLI do Swagger é instalado à parte: `go install github.com/swaggo/swag/cmd/swag@v1.16.6`

### Docker

- Imagem final `distroless/static:nonroot`: só o binário estático, sem shell, sem root. Não adicione pacotes nela.
- O `HEALTHCHECK` chama `/app/server healthcheck` (o próprio binário), porque não há curl na imagem.
- `docker stop` manda SIGTERM: o servidor faz graceful shutdown em até 10s (`stop_grace_period` do compose é 15s).
- No compose o container é `read_only`; o único lugar gravável é o volume `db-data` em `/app/db`.
- Arquivo novo que o build precise e esteja no `.dockerignore` deve ser liberado lá.

Com a API no ar, o Swagger fica em `http://localhost:8080/swagger/index.html`.

## Estrutura

```
main.go              carrega config, inicia o router e trata SIGTERM
server.go            serve() com graceful shutdown
healthcheck.go       subcomando `server healthcheck` usado pelo Docker
config/              ambiente, logger, conexão SQLite e AutoMigrate
schemas/             models do GORM e structs de resposta
handler/             SendSuccess, SendError, ErrorResponse, ErrParamIsRequired
handler/auth/        register, login
handler/user/        perfil do usuário logado
handler/<recurso>/   um arquivo por operação + request.go + response.go
middleware/          auth.go (JWT) e cors.go
router/              router.go (engine e middlewares) e routes.go (rotas)
docs/                gerado pelo swag; nunca editar à mão
internal/testutil/   App de teste (router real + SQLite em t.TempDir()), Do, Data, RegisterUser
db/                  arquivo SQLite; fora do git
```

Dependências entre pacotes: `router` → `middleware` e `handler/*` → `handler` → `config` → `schemas`. Nunca no sentido contrário, para não criar import cycle.

## Variáveis de ambiente

| Variável               | Exemplo                         | Regra                                         |
| ---------------------- | ------------------------------- | --------------------------------------------- |
| `PORT`                 | `8080`                          | padrão 8080                                   |
| `DB_PATH`              | `./db/main.db`                  | padrão `./db/main.db`                         |
| `JWT_SECRET`           | saída de `openssl rand -hex 32` | obrigatória, mínimo de 32 caracteres          |
| `JWT_EXPIRES_IN`       | `24h`                           | formato de `time.ParseDuration`, padrão `24h` |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000`         | obrigatória, separada por vírgula             |

- `.env` fica no `.gitignore`. Versione só o `.env.example`, sem segredos.
- A falta do arquivo `.env` não é erro (em Docker as variáveis vêm do ambiente). A falta de uma variável obrigatória é: a API não sobe e o log diz qual falta.
- Leia variáveis só em `config/`, nunca com `os.Getenv` em handlers.

## Endpoints

Prefixo `/api/v1`.

| Método           | Rota              | Acesso  |
| ---------------- | ----------------- | ------- |
| GET              | `/health`         | público |
| POST             | `/auth/register`  | público |
| POST             | `/auth/login`     | público |
| GET, PUT, DELETE | `/users/me`       | token   |
| GET, POST        | `/<recursos>`     | token   |
| GET, PUT, DELETE | `/<recursos>/:id` | token   |

- Recursos no plural e ID no path, não em query string.
- Rota nova nasce no grupo protegido. Só fica pública se for pedido.
- Não crie rota que liste, edite ou apague outros usuários: ainda não existe papel de admin.
- Se o recurso pertence a um usuário, filtre toda consulta pelo `user_id` do token e responda 404 quando for de outra pessoa.
- Listagens aceitam `page` e `limit` (padrão 20, máximo 100).

### Respostas

Sempre por `handler.SendSuccess` e `handler.SendError`:

```json
{ "message": "operation from handler create-product successful", "data": {} }
{ "message": "param: name (type: string) is required.", "code": 400 }
```

| Status    | Quando                                                         |
| --------- | -------------------------------------------------------------- |
| 200 / 201 | sucesso / criado                                               |
| 400       | JSON ou parâmetro inválido                                     |
| 401       | token ausente, inválido ou expirado; login incorreto           |
| 404       | não existe ou não pertence ao usuário                          |
| 409       | e-mail já cadastrado ou outro valor único repetido             |
| 500       | erro interno: detalhe só no log, mensagem genérica na resposta |

## Handlers

Cada handler segue esta ordem: ler a entrada, `Validate()`, banco, montar a struct de resposta, responder.

- Use `ctx.ShouldBindJSON` e trate o erro. `ctx.BindJSON` já escreve um 400 sozinho e atrapalha a nossa resposta de erro.
- `Validate()` checa cada campo obrigatório separadamente, com `handler.ErrParamIsRequired`.
- Em updates, os campos do request são ponteiros, para diferenciar "não enviado" de `0`, `false` ou `""`.
- Nunca devolva um model do GORM. Converta para `XxxResponse`, com tags `json` em camelCase.
- Use só o logger de `config`. O editor pode importar sozinho `github.com/bytedance/gopkg/util/logger`; remova se aparecer.
- Todo handler tem anotações do Swagger. Os protegidos incluem `@Security BearerAuth`, definido em `main.go` com `@securityDefinitions.apikey`, `@in header` e `@name Authorization`.

## Banco de dados

- Abra a conexão uma vez, em `config/`, com `?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)` no DSN e `gorm.Config{TranslateError: true}`. Sem `TranslateError`, `gorm.ErrDuplicatedKey` nunca aparece.
- Model novo precisa entrar no `AutoMigrate`. Ele não remove nem renomeia colunas: se precisar disso, avise antes.
- Converta o `:id` para `uint` antes de consultar e use placeholders: `db.Where("id = ? AND user_id = ?", id, userID)`. **Nunca passe string do cliente direto, como em `db.First(&x, id)`: o GORM trata a string como SQL e isso abre SQL injection.**
- Diferencie `gorm.ErrRecordNotFound` (404) dos demais erros (500).
- Use `db.Transaction` quando houver mais de uma escrita.
- `gorm.Model` faz soft delete. Para liberar o e-mail de uma conta apagada, o índice único ignora registros removidos: `gorm:"uniqueIndex:idx_users_email,where:deleted_at IS NULL"`.

## Autenticação

- **User:** `Name`, `Email`, `PasswordHash` (com `json:"-"`). A senha nunca aparece em resposta nem em log.
- **Cadastro:** e-mail salvo sem espaços nas pontas e em minúsculas. Senha com no mínimo 8 caracteres, incluindo maiúscula, minúscula, número e símbolo, e no máximo 72 **bytes** (`len(senha)`), que é o limite do bcrypt.
- **Hash:** `bcrypt.GenerateFromPassword` com `bcrypt.DefaultCost`.
- **Login:** e-mail inexistente e senha errada devolvem o mesmo 401 e a mesma mensagem.
- **Token:** JWT HS256 em `Authorization: Bearer <token>`, com `sub` (ID do usuário), `iat` e `exp`.
- **Validação:** sempre com o algoritmo fixado e a expiração obrigatória:

```go
claims := &jwt.RegisteredClaims{}
_, err := jwt.ParseWithClaims(raw, claims,
	func(*jwt.Token) (any, error) { return secret, nil },
	jwt.WithValidMethods([]string{"HS256"}),
	jwt.WithExpirationRequired(),
)
```

- O middleware confirma que o usuário do token ainda existe e grava o ID no contexto. Em falha, responde 401 e chama `ctx.Abort()`.
- Trocar a senha exige a senha atual.
- Refresh token, recuperação de senha, papéis e rate limit estão fora do escopo até serem pedidos.

## CORS

- Registre o middleware no engine, antes de qualquer rota, para que o preflight `OPTIONS` não passe pela autenticação.
- Origens vêm de `CORS_ALLOWED_ORIGINS`, com espaços removidos. Nunca use `*` nem `AllowAllOrigins`.
- Métodos: `GET, POST, PUT, DELETE, OPTIONS`. Headers: `Origin, Content-Type, Authorization`.
- `AllowCredentials: false`, porque o token vai no header e não em cookie.
- `cors.New` causa panic com origem inválida ou lista vazia. Valide em `config/` antes.

## Testes

- Toda função nova nasce com o seu teste unitário.
- Use `testify` (`require` para pré-condições, `assert` para verificações).
- Teste handlers com `httptest` passando pelo router real, incluindo os middlewares.
- Use `testutil.NewApp(t)` e `app.RegisterUser(t, email)` para montar o cenário.
- Cada teste usa um banco próprio em `t.TempDir()`. Não use `:memory:`, porque cada conexão do pool abriria um banco diferente.
- Todo endpoint protegido cobre: sucesso, entrada inválida, sem token e registro de outro usuário.

## Convenções

- Código, rotas, JSON e mensagens da API em inglês. Conversa comigo em português.
- Commits no padrão Conventional Commits, em inglês: `feat: add createProduct handler`.
- Faça um commit a cada feature nova.

## Antes de concluir uma tarefa

1. `gofmt -l .` não lista nada e `go vet ./...` passa.
2. `make test` passa.
3. Se mudou rota, request ou response: `make docs` e inclua `docs/` na mudança.
4. Se criou variável de ambiente: atualize o `.env.example` e a tabela acima.
