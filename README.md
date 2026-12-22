# cli-kit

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
