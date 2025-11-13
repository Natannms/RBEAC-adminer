## Objetivo
Implementar `internal/service/role/role_service.go` e `internal/service/permission/permission_service.go` aplicando Clean Architecture e DIP, com lógica de domínio e erros claros.

## Alterações Planejadas
- Atualizar `internal/service/role/role_service.go` com `RoleServiceImpl`, construtor e métodos `CreateRole`, `GetRoleByID`, `ListRolesByOrganization` conforme especificado.
- Atualizar `internal/service/permission/permission_service.go` com `PermissionServiceImpl`, construtor e métodos `CreatePermission`, `ListPermissions`, `GetPermissionByKey` conforme especificado.
- Corrigir pequeno detalhe para compilação: adicionar import `github.com/google/uuid` em `permission_service.go`, já que o método usa `uuid.New()`.

## Detalhes de Implementação
- Validações:
  - Role: `ErrRoleNameRequired` quando `name` vazio.
  - Permission: `ErrPermissionKeyRequired` quando `key` vazio; se já existir, retorna registro existente.
- Delegar persistência aos repositórios via interfaces; sem dependência de banco.

## Validação
- Compilar com `make build` e executar `make test` para garantir que tudo compila e testes existentes passam.

## Critérios de Aceite
- Código compila sem erros.
- Services dependem apenas das interfaces dos repositórios.
- Erros padronizados e lógica de domínio implementada.

Posso aplicar as mudanças e incluir o import de `uuid` em `permission_service.go` para compilar corretamente?