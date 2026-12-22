# Contribuindo

## Antes de propor um pacote

Um código entra no `cli-kit` quando dois aplicativos precisam dele e ele não
carrega regra de produto. Abra uma issue antes de acrescentar um pacote ou
quebrar uma API.

## Validação

```bash
go mod tidy -diff
go vet ./...
golangci-lint run
go test -race ./...
go build ./...
```

## Commits e PRs

Conventional Commits em português. A versão é calculada a partir deles:

- `feat:` acrescenta pacote ou funcionalidade (sobe a minor);
- `fix:` corrige (sobe a patch);
- `feat!:` ou `BREAKING CHANGE:` quebra a API (em 0.x, sobe a minor).

O título do PR também segue o padrão. `refactor:` não gera release.

Não edite `CHANGELOG.md` nem `.release-please-manifest.json` e não crie tags à
mão: o release-please cuida disso.
