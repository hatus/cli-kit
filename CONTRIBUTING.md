# Contribuindo

## O que ainda entra

O cli-kit está descontinuado e será removido: até lá, só entram correções de
segurança. Não relate a falha em issue nem em PR público antes de combinar; veja
[SECURITY.md](SECURITY.md). Funcionalidade nova vai para o
[`go-libs`](https://github.com/hatus/go-libs).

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

- `fix:` corrige (sobe a patch).

O título do PR também segue o padrão. `refactor:` não gera release.

Não edite `CHANGELOG.md` nem `.release-please-manifest.json` e não crie tags à
mão: o release-please cuida disso.
