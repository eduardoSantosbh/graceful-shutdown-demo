# Graceful Shutdown em Go (exemplo didático)

Projeto simples para demonstrar como encerrar um servidor HTTP em Go de forma graciosa, liberando recursos e finalizando rotinas em andamento antes de sair.

## Como rodar

```bash
cd /home/devops/projetos/graceful-shutdown-demo
go run ./cmd/server
```

Endpoints disponíveis:
- `GET /health` – resposta rápida para checar se está de pé.
- `GET /work` – simula um trabalho de 5s; será cancelado se o servidor estiver desligando.

## Testando o graceful shutdown

1) Em um terminal, inicie o servidor (`go run ...`).
2) Em outro terminal, dispare uma requisição lenta:
   ```bash
   curl localhost:8080/work
   ```
3) Volte ao terminal do servidor e pressione `Ctrl+C`.

Você verá nos logs:
- Mensagem indicando que o sinal foi recebido.
- `server.Shutdown` parando de aceitar novas conexões e aguardando as atuais com timeout de 10s.
- Worker em background recebendo o cancelamento do contexto e encerrando.
- A requisição em `/work` retornando erro HTTP porque o contexto foi cancelado.

Esse fluxo mostra como usar `signal.NotifyContext`, `http.Server.Shutdown` e contextos compartilhados para terminar o processo com segurança.
