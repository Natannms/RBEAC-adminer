## Objetivo
Implementar `internal/service/user/user_service.go` aplicando Clean Architecture e DIP, recebendo apenas `repo.UserRepository` e retornando erros padronizados, conforme especificação fornecida.

## Alterações Planejadas
- Criar/atualizar `internal/service/user/user_service.go` com a struct `UserServiceImpl`, construtor `NewUserService` e métodos `CreateUser`, `GetUserByID`, `GetUserByEmail`.
- Usar `ErrInvalidEmail` e `ErrUserExists` conforme descrito.
- Garantir que não haja dependências diretas de banco; apenas chamadas ao `UserRepository`.

## Detalhes de Implementação
- `CreateUser`: valida email (contém "@"), verifica unicidade via `FindByEmail`, instancia `domain.User` com `uuid.New()` e chama `userRepo.Create`.
- `GetUserByID`: delega para `userRepo.FindByID`.
- `GetUserByEmail`: delega para `userRepo.FindByEmail`.
- Seguir exatamente as assinaturas e a lógica do conteúdo esperado.

## Validação
- Compilar com `make build`.
- Executar `make test` para garantir que o projeto continua compilando e testes existentes passam.

## Critérios de Aceite
- Código compila sem erros.
- Nenhuma dependência de banco adicionada.
- Erros padronizados retornados conforme especificação.
- Métodos implementados com a lógica descrita.

Confirma que posso aplicar as mudanças no arquivo `internal/service/user/user_service.go` exatamente como especificado?