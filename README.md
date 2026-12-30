# cli-kit

> [!IMPORTANT]
> **O cli-kit está descontinuado e este repositório será removido.** O
> desenvolvimento segue no [`go-libs`](https://github.com/hatus/go-libs). Migre
> para ele: depois da remoção, `github.com/hatus/cli-kit` e as versões
> publicadas podem deixar de estar disponíveis. O proxy de módulos do Go pode
> continuar a servi-las, sem garantia.

Pacotes Go reutilizáveis para aplicativos de terminal no macOS e no Linux.

> Versão 0.x: a API pública ainda pode mudar. Toda quebra sobe a versão minor e
> traz uma nota de migração no changelog.

## Pacotes

| Pacote | O que faz |
|---|---|
| [`canvas`](canvas) | escrita de células no tcell, com a regra dos glifos largos |
| [`config`](config) | leitura de config YAML por schema e gravação que preserva comentários |
| [`input`](input) | eventos do tcell traduzidos em teclas, foco e fim da tela |
| [`runloop`](runloop) | laço de eventos de uma tela numa só goroutine |
| [`screentest`](screentest) | terminal simulado para testes |
| [`sound`](sound) | toca `.wav` com o player do sistema, com o sino como reserva |
| [`tui`](tui) | moldura, caixas de diálogo, menu, configurações e rodapé de atalhos |
| [`xdg`](xdg) | diretórios de configuração e de dados segundo o XDG |

## Migração para o go-libs

Os oito pacotes viraram três módulos independentes:
[`sound`](https://github.com/hatus/go-libs/tree/main/sound),
[`config`](https://github.com/hatus/go-libs/tree/main/config) e
[`tui`](https://github.com/hatus/go-libs/tree/main/tui).

| `cli-kit` (v0.4.0) | `github.com/hatus/go-libs/…` | O que muda para quem usa |
|---|---|---|
| `sound` | `sound` | `Beep` e `Warn` podem ser `nil`; volume fora da faixa é ajustado, menos `SystemVolume` |
| `config` | `config` | nome com separador ou `..` é recusado; o aviso cita o valor que vale |
| `xdg` | `config/xdg` | `ConfigDir` e `DataDir` também devolvem erro; base relativa é ignorada |
| `canvas` | `tui/canvas` | nada |
| `input` | `tui/input` | nada |
| `runloop` | `tui/runloop` | encerra com o canal fechado, mesmo sem tradução de EOF |
| `tui` | `tui` | `tui.Dim` vira `tui.Dim()`, e o mesmo com `Border`, `Title` e `Selected`; saem os seis símbolos de menu (`Menu`, `DrawMenu`, `MenuKey`, `Choice`, `Chosen` e `Cancelled`) |
| `screentest` | `tui/screentest` | ganha `Env`, `Take` e `Assert` |

Não há camada de compatibilidade entre os dois caminhos. Se você precisa de uma,
abra uma issue.

Para relatar uma falha de segurança no `go-libs`, siga a
[política de segurança dele](https://github.com/hatus/go-libs/blob/main/SECURITY.md).

## Uso

Requer Go 1.26 ou mais novo.

```bash
go get github.com/hatus/cli-kit@latest
```

```go
import "github.com/hatus/cli-kit/xdg"

config := xdg.ConfigDir("meu-app") // ~/.config/meu-app
data := xdg.DataDir("meu-app")     // ~/.local/share/meu-app
```

## Contribuir

Veja [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[MIT](LICENSE).
