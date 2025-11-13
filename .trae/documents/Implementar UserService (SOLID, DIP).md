## Objetivo
Implementar o UserService conforme especificação, aplicando Clean Architecture e DIP, sem dependências diretas de banco. O service usa apenas a interface `UserRepository` e retorna erros padronizados.

## Arquivo a criar/editar
- `internal/service/user/user_service.go`

## Implementação
- Adicionar a implementação exata do UserService:
  - Declarar `ErrInvalidEmail` e `ErrUserExists`.
  - Criar `UserServiceImpl` recebendo `repo.UserRepository`.
  - Implementar `CreateUser` com validação simples de email, checagem de unicidade pelo repositório e criação da entidade `domain.User` com `uuid.New()`.
  - Implementar `GetUserByID` e `GetUserByEmail` delegando ao repositório.
- Respeitar as assinaturas da interface `UserService` já criada em `internal/service/user/user_service_interface.go`.

## Validação
- Rodar `make build` para garantir compilação.
- Rodar `make test` (sem testes adicionais ainda) para verificar que o projeto continua íntegro.

## Observações
- Nenhuma chamada a AutoMigrate.
- Erros de busca não existentes devem seguir a convenção do repositório (retornar `nil, nil`), já contemplada nos adapters Postgres.
- Próximo passo: criar testes unitários de `UserService` e integrar com os demais services.