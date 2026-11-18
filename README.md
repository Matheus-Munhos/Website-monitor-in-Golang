> 🇺🇸 **English speakers:** an English version of this README is available below. [Jump to the English version ↓](#english)

# Website Monitor em Go

Monitor de sites via linha de comando, escrito em Go. Ele lê uma lista de URLs de um arquivo, verifica de tempos em tempos se cada site está respondendo e grava o resultado de cada verificação em um arquivo de log.

Não usa nenhuma dependência externa, só a biblioteca padrão do Go.

## Funcionalidades

- Menu interativo (iniciar monitoramento, exibir logs, sair)
- Verificação de **todos os sites em paralelo** (goroutines)
- Timeout por requisição, para um site travado não segurar o programa
- Log padronizado com data, status HTTP, tempo de resposta e erro
- Configuração por flags: arquivo de sites, arquivo de log, quantidade de ciclos, intervalo e timeout
- Modo direto (`-monitorar`), sem menu, ideal para Agendador de Tarefas do Windows ou `cron`
- Validação das URLs do `sites.txt`, com aviso da linha com problema

## Como funciona

```mermaid
flowchart TD
    A[Início] --> B{Menu}
    B -- "1" --> C[Lê sites.txt]
    B -- "2" --> L[Exibe log.txt]
    B -- "0" --> Z[Sai]
    C --> D[Ciclo N: verifica todos os sites em paralelo]
    D --> E[Mostra o resultado na tela]
    E --> F[Grava uma linha por site no log.txt]
    F --> G{Último ciclo?}
    G -- Não --> H[Aguarda o intervalo] --> D
    G -- Sim --> B
    L --> B
```

1. **Leitura dos sites:** o programa abre o `sites.txt` e lê uma URL por linha. Linhas em branco e linhas que começam com `#` são ignoradas. Toda URL precisa começar com `http://` ou `https://`; se alguma estiver inválida, o programa avisa o número da linha e não inicia.
2. **Verificação:** a cada ciclo, uma requisição `GET` é disparada para cada site **ao mesmo tempo**. O programa espera todas terminarem (ou estourarem o timeout) e mostra os resultados na mesma ordem do arquivo.
3. **Quando um site é considerado online:**
   | Situação | Resultado |
   |---|---|
   | Resposta com status `2xx` (ex.: 200, 204) | ✅ online |
   | Resposta com status `3xx` (ex.: 304) | ✅ online |
   | Resposta com status `4xx` ou `5xx` (ex.: 404, 500, 503) | ❌ offline |
   | Sem resposta (DNS não encontrado, conexão recusada, timeout) | ❌ offline, com o erro registrado |

   Redirecionamentos (301, 302...) são seguidos automaticamente, e o status considerado é o da página final.
4. **Registro:** ao fim de cada ciclo, uma linha por site é **acrescentada** ao `log.txt` (o arquivo é criado se não existir; nada é apagado).
5. **Intervalo:** entre um ciclo e outro o programa espera o intervalo configurado. Depois do último ciclo ele volta ao menu (ou encerra, no modo `-monitorar`).

## Requisitos

- [Go](https://go.dev/dl/) 1.22 ou superior

## Instalação

```bash
git clone https://github.com/Matheus-Munhos/Website-monitor-in-Golang.git
cd Website-monitor-in-Golang
go build -o website-monitor .
```

No Windows, use `-o website-monitor.exe`. Também dá para rodar sem compilar com `go run .`.

## Uso

### 1. Configure os sites

Edite o `sites.txt` e coloque um site por linha:

```text
# Sites que quero monitorar
https://www.youtube.com/
https://github.com/
http://google.com.br/
```

### 2. Modo interativo (menu)

```bash
go run .
```

```text
Website Monitor - versão 2.0.0

1 - Iniciar monitoramento
2 - Exibir logs
0 - Sair
> 1
Monitorando 3 site(s): 3 ciclo(s), intervalo de 3m0s

Ciclo 1 de 3
  [ONLINE]  https://www.youtube.com/ - status 200 em 336ms
  [ONLINE]  https://github.com/ - status 200 em 158ms
  [OFFLINE] https://site-fora-do-ar.com/ - erro: Get "https://site-fora-do-ar.com/": dial tcp: lookup site-fora-do-ar.com: no such host
Aguardando 3m0s até o próximo ciclo...
```

### 3. Modo direto (sem menu)

```bash
go run . -monitorar -ciclos 1
```

Executa os ciclos e encerra. O código de saída é `0` em caso de sucesso, `1` se houver erro de execução (ex.: `sites.txt` não encontrado) e `2` se alguma flag for inválida.

### Flags disponíveis

| Flag | Padrão | Descrição |
|---|---|---|
| `-sites` | `sites.txt` | Arquivo com a lista de sites (um por linha) |
| `-log` | `log.txt` | Arquivo onde os resultados são registrados |
| `-ciclos` | `3` | Quantidade de rodadas de verificação (mínimo 1) |
| `-intervalo` | `3m` | Tempo de espera entre as rodadas (ex.: `30s`, `5m`, `1h`) |
| `-timeout` | `10s` | Tempo máximo de espera pela resposta de cada site |
| `-monitorar` | `false` | Inicia o monitoramento direto, sem exibir o menu |

Para ver a ajuda: `go run . -h`

**Exemplos:**

```bash
# 10 ciclos, um a cada 30 segundos
go run . -ciclos 10 -intervalo 30s

# Outra lista de sites e outro arquivo de log, com timeout menor
go run . -sites producao.txt -log producao.log -timeout 5s

# Uma única verificação, sem menu
go run . -monitorar -ciclos 1
```

### Agendando a verificação

Com o modo `-monitorar -ciclos 1` dá para deixar o sistema operacional chamar o programa periodicamente:

- **Windows (Agendador de Tarefas):**
  ```powershell
  schtasks /Create /SC MINUTE /MO 15 /TN "WebsiteMonitor" /TR "C:\caminho\website-monitor.exe -monitorar -ciclos 1 -sites C:\caminho\sites.txt -log C:\caminho\log.txt"
  ```
- **Linux/macOS (cron), a cada 15 minutos:**
  ```cron
  */15 * * * * /caminho/website-monitor -monitorar -ciclos 1 -sites /caminho/sites.txt -log /caminho/log.txt
  ```

Use caminhos absolutos no agendamento, porque o diretório de trabalho pode ser outro.

## Formato do log

Cada verificação vira uma linha no `log.txt`, com os campos separados por `|`:

```text
2026-06-01 15:11:39 | https://www.youtube.com/ | online=true | status=200 | tempo=336ms
2026-06-01 15:11:39 | https://github.com/ | online=true | status=200 | tempo=158ms
2026-06-01 15:11:39 | https://site-fora-do-ar.com/ | online=false | status=- | tempo=12ms | erro=Get "https://site-fora-do-ar.com/": dial tcp: lookup site-fora-do-ar.com: no such host
```

| Campo | Significado |
|---|---|
| data/hora | Momento do ciclo (`AAAA-MM-DD HH:MM:SS`) |
| site | URL verificada |
| `online` | `true` ou `false`, conforme a tabela da seção [Como funciona](#como-funciona) |
| `status` | Código HTTP recebido, ou `-` quando não houve resposta |
| `tempo` | Tempo de resposta em milissegundos |
| `erro` | Só aparece quando a requisição falhou |

O `log.txt` está no `.gitignore`, então não é enviado para o repositório.

## Estrutura do projeto

```text
.
├── main.go          # Ponto de entrada: flags, validação e menu interativo
├── monitor.go       # Verificação HTTP dos sites (paralela) e ciclos de monitoramento
├── sites.go         # Leitura e validação do sites.txt
├── logs.go          # Formatação, gravação e exibição do log
├── *_test.go        # Testes automatizados
├── sites.txt        # Lista de sites a monitorar
└── go.mod
```

## Testes

```bash
go test ./...
```

Os testes usam `net/http/httptest` para subir servidores locais falsos, então **não dependem de internet**. Eles cobrem os status online/offline, site fora do ar, timeout, ordem dos resultados na verificação paralela, leitura e validação do `sites.txt` e formato e gravação do log.

---

<a id="english"></a>

# 🇺🇸 Website Monitor in Go (English version)

A command-line website monitor written in Go. It reads a list of URLs from a file, periodically checks whether each site is responding, and appends the result of every check to a log file.

No external dependencies, only the Go standard library.

## Features

- Interactive menu (start monitoring, show logs, exit)
- **All sites are checked concurrently** (goroutines)
- Per-request timeout, so a hanging site never blocks the program
- Standardized log with timestamp, HTTP status, response time and error
- Configuration through flags: sites file, log file, number of cycles, interval and timeout
- Direct mode (`-monitorar`), with no menu, ideal for Windows Task Scheduler or `cron`
- Validates the URLs in `sites.txt` and reports the offending line number

> The program's messages and flag names are in Portuguese. Quick glossary: *monitorar* = monitor, *ciclos* = cycles, *intervalo* = interval, *Iniciar monitoramento* = Start monitoring, *Exibir logs* = Show logs, *Sair* = Exit.

## How it works

```mermaid
flowchart TD
    A[Start] --> B{Menu}
    B -- "1" --> C[Read sites.txt]
    B -- "2" --> L[Print log.txt]
    B -- "0" --> Z[Exit]
    C --> D[Cycle N: check all sites concurrently]
    D --> E[Print results]
    E --> F[Append one line per site to log.txt]
    F --> G{Last cycle?}
    G -- No --> H[Wait for the interval] --> D
    G -- Yes --> B
    L --> B
```

1. **Reading the sites:** the program opens `sites.txt` and reads one URL per line. Blank lines and lines starting with `#` are ignored. Every URL must start with `http://` or `https://`; if any is invalid, the program reports the line number and does not start.
2. **Checking:** in each cycle, a `GET` request is sent to every site **at the same time**. The program waits for all of them to finish (or time out) and prints the results in the same order as the file.
3. **When a site is considered online:**
   | Situation | Result |
   |---|---|
   | Response with status `2xx` (e.g. 200, 204) | ✅ online |
   | Response with status `3xx` (e.g. 304) | ✅ online |
   | Response with status `4xx` or `5xx` (e.g. 404, 500, 503) | ❌ offline |
   | No response (DNS not found, connection refused, timeout) | ❌ offline, with the error logged |

   Redirects (301, 302...) are followed automatically, and the status of the final page is the one that counts.
4. **Logging:** at the end of each cycle, one line per site is **appended** to `log.txt` (the file is created if it does not exist; nothing is ever deleted).
5. **Interval:** the program waits for the configured interval between cycles. After the last cycle it returns to the menu (or exits, in `-monitorar` mode).

## Requirements

- [Go](https://go.dev/dl/) 1.22 or newer

## Installation

```bash
git clone https://github.com/Matheus-Munhos/Website-monitor-in-Golang.git
cd Website-monitor-in-Golang
go build -o website-monitor .
```

On Windows, use `-o website-monitor.exe`. You can also run it without building, using `go run .`.

## Usage

### 1. Configure the sites

Edit `sites.txt` and put one site per line:

```text
# Sites I want to monitor
https://www.youtube.com/
https://github.com/
http://google.com.br/
```

### 2. Interactive mode (menu)

```bash
go run .
```

```text
Website Monitor - versão 2.0.0

1 - Iniciar monitoramento
2 - Exibir logs
0 - Sair
> 1
Monitorando 3 site(s): 3 ciclo(s), intervalo de 3m0s

Ciclo 1 de 3
  [ONLINE]  https://www.youtube.com/ - status 200 em 336ms
  [ONLINE]  https://github.com/ - status 200 em 158ms
  [OFFLINE] https://site-fora-do-ar.com/ - erro: Get "https://site-fora-do-ar.com/": dial tcp: lookup site-fora-do-ar.com: no such host
Aguardando 3m0s até o próximo ciclo...
```

### 3. Direct mode (no menu)

```bash
go run . -monitorar -ciclos 1
```

Runs the cycles and exits. The exit code is `0` on success, `1` on a runtime error (e.g. `sites.txt` not found) and `2` if a flag is invalid.

### Available flags

| Flag | Default | Description |
|---|---|---|
| `-sites` | `sites.txt` | File with the list of sites (one per line) |
| `-log` | `log.txt` | File where results are written |
| `-ciclos` | `3` | Number of check cycles (minimum 1) |
| `-intervalo` | `3m` | Wait time between cycles (e.g. `30s`, `5m`, `1h`) |
| `-timeout` | `10s` | Maximum time to wait for each site's response |
| `-monitorar` | `false` | Starts monitoring right away, without the menu |

To see the help: `go run . -h`

**Examples:**

```bash
# 10 cycles, one every 30 seconds
go run . -ciclos 10 -intervalo 30s

# Different sites list and log file, with a shorter timeout
go run . -sites production.txt -log production.log -timeout 5s

# A single check, no menu
go run . -monitorar -ciclos 1
```

### Scheduling the checks

With `-monitorar -ciclos 1` you can let the operating system call the program periodically:

- **Windows (Task Scheduler):**
  ```powershell
  schtasks /Create /SC MINUTE /MO 15 /TN "WebsiteMonitor" /TR "C:\path\website-monitor.exe -monitorar -ciclos 1 -sites C:\path\sites.txt -log C:\path\log.txt"
  ```
- **Linux/macOS (cron), every 15 minutes:**
  ```cron
  */15 * * * * /path/website-monitor -monitorar -ciclos 1 -sites /path/sites.txt -log /path/log.txt
  ```

Use absolute paths when scheduling, since the working directory may be different.

## Log format

Each check becomes one line in `log.txt`, with fields separated by `|`:

```text
2026-06-01 15:11:39 | https://www.youtube.com/ | online=true | status=200 | tempo=336ms
2026-06-01 15:11:39 | https://github.com/ | online=true | status=200 | tempo=158ms
2026-06-01 15:11:39 | https://site-fora-do-ar.com/ | online=false | status=- | tempo=12ms | erro=Get "https://site-fora-do-ar.com/": dial tcp: lookup site-fora-do-ar.com: no such host
```

| Field | Meaning |
|---|---|
| date/time | When the cycle ran (`YYYY-MM-DD HH:MM:SS`) |
| site | The URL that was checked |
| `online` | `true` or `false`, following the table in [How it works](#how-it-works) |
| `status` | HTTP status code received, or `-` when there was no response |
| `tempo` | Response time in milliseconds (*tempo* = time) |
| `erro` | Only present when the request failed (*erro* = error) |

`log.txt` is listed in `.gitignore`, so it is never pushed to the repository.

## Project structure

```text
.
├── main.go          # Entry point: flags, validation and interactive menu
├── monitor.go       # Concurrent HTTP checks and monitoring cycles
├── sites.go         # Reading and validating sites.txt
├── logs.go          # Formatting, writing and printing the log
├── *_test.go        # Automated tests
├── sites.txt        # List of sites to monitor
└── go.mod
```

## Tests

```bash
go test ./...
```

The tests use `net/http/httptest` to spin up fake local servers, so they **don't need internet access**. They cover online/offline status codes, sites that are down, timeouts, result ordering in concurrent checks, reading and validating `sites.txt`, and log formatting and writing.
