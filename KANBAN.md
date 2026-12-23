# Kanban — Markdown Note-taking App

Projeto: https://roadmap.sh/projects/markdown-note-taking-app

Requisitos do projeto (4 endpoints):
1. Verificar a gramática de uma nota
2. Salvar uma nota (upload de `.md` ou texto Markdown)
3. Listar as notas salvas
4. Retornar o HTML renderizado de uma nota

## Colunas sugeridas

`Backlog` → `To Do` → `In Progress` → `Review/Testes` → `Done`

## Ordem sugerida (sprints)

1. **Sprint 1:** Épicos 1 e 2
2. **Sprint 2:** Épicos 3 e 4 (já dá para salvar e listar)
3. **Sprint 3:** Épico 5 (HTML)
4. **Sprint 4:** Épico 6 (gramática)
5. **Sprint 5:** Épico 7

> Cada task traz: **Descrição** (o que é e por quê), **Passos** (checklist para o card) e **Critério de pronto** (quando mover para `Done`).

---

# Épico 1 — Setup do projeto

### 1.1 Inicializar o módulo e a estrutura de pastas

**Descrição:** Criar a base do projeto Go com uma organização que separe as responsabilidades (HTTP, armazenamento, Markdown, gramática). Uma boa estrutura desde o início evita refatorações grandes depois.

**Passos:**
- [ ] Rodar `go mod init github.com/<seu-usuario>/NoteTakingAppGo`
- [ ] Criar as pastas:
  - `cmd/api/` — `main.go`, ponto de entrada da aplicação
  - `internal/handlers/` — handlers HTTP
  - `internal/storage/` — persistência das notas
  - `internal/markdown/` — renderização Markdown → HTML
  - `internal/grammar/` — integração com o verificador de gramática
  - `internal/models/` — structs de domínio
- [ ] Criar o `.gitignore` (binários, pasta de dados, `.env`)

**Critério de pronto:** `go build ./...` roda sem erros e a estrutura está commitada.

---

### 1.2 Escolher e configurar o roteador HTTP

**Descrição:** Definir como as rotas serão registradas. Desde o Go 1.22, o `http.ServeMux` padrão aceita métodos e parâmetros de rota (`GET /notes/{id}`), o que dispensa libs externas. O `chi` é uma alternativa leve, com middlewares prontos.

**Passos:**
- [ ] Comparar o `net/http` puro com o `chi` e decidir
- [ ] Criar a função `NewRouter()` em `internal/handlers` que registra todas as rotas
- [ ] Subir o servidor no `main.go` com `http.Server` (definindo `ReadTimeout` e `WriteTimeout`)

**Critério de pronto:** O servidor sobe na porta configurada e responde a uma rota de teste.

---

### 1.3 Configuração por variáveis de ambiente

**Descrição:** Centralizar as configurações num struct `Config`, lido das variáveis de ambiente, para rodar o projeto em ambientes diferentes (local, Docker) sem alterar o código.

**Passos:**
- [ ] Criar `internal/config/config.go` com o struct `Config`:
  - `PORT` (padrão `8080`)
  - `STORAGE_DIR` (padrão `./data`)
  - `MAX_UPLOAD_SIZE` (padrão 1 MB)
  - `LANGUAGETOOL_URL` (padrão `https://api.languagetool.org/v2`)
- [ ] Criar a função `Load()` com valores padrão
- [ ] Criar o `.env.example` documentando as variáveis

**Critério de pronto:** Os valores podem ser trocados por variável de ambiente sem recompilar.

---

### 1.4 Endpoint de health check

**Descrição:** Criar uma rota simples que mostra se a API está no ar. Ela é útil para o Docker, para o CI e para testar se o roteador funciona.

**Passos:**
- [ ] Criar o handler `GET /health`
- [ ] Retornar `200` com `{"status":"ok"}` e `Content-Type: application/json`
- [ ] Escrever o primeiro teste com `httptest`

**Critério de pronto:** `curl localhost:8080/health` retorna `{"status":"ok"}` e o teste passa.

---

### 1.5 Makefile e linter

**Descrição:** Automatizar os comandos repetitivos e garantir a qualidade do código com análise estática.

**Passos:**
- [ ] Criar o `Makefile` com os alvos `run`, `build`, `test` (com `-race -cover`), `lint` e `fmt`
- [ ] Instalar o `golangci-lint` e criar o `.golangci.yml` com linters básicos (`errcheck`, `govet`, `staticcheck`, `gofmt`)

**Critério de pronto:** `make test` e `make lint` rodam sem erros.

---

### 1.6 README inicial

**Descrição:** Documentar o objetivo do projeto e como rodá-lo. O README vai crescer conforme as features forem entregues.

**Passos:**
- [ ] Descrição do projeto e link do roadmap.sh
- [ ] Pré-requisitos (versão do Go)
- [ ] Como rodar e testar
- [ ] Seção "Endpoints", a ser preenchida ao longo do projeto

**Critério de pronto:** Outra pessoa consegue rodar o projeto seguindo só o README.

---

# Épico 2 — Modelo e armazenamento das notas

### 2.1 Definir o modelo `Note`

**Descrição:** Criar a struct que representa uma nota no sistema. Ela é usada por todas as camadas (storage, handlers e respostas JSON).

**Passos:**
- [ ] Criar `internal/models/note.go`:
  ```go
  type Note struct {
      ID        string    `json:"id"`
      Title     string    `json:"title"`
      Filename  string    `json:"filename"`
      Content   string    `json:"content,omitempty"`
      CreatedAt time.Time `json:"created_at"`
  }
  ```
- [ ] Definir de onde vem o `Title`: o primeiro `# heading` do Markdown, o nome do arquivo ou um campo enviado pelo usuário
- [ ] Documentar os campos com comentários

**Critério de pronto:** A struct está criada, documentada e com as tags JSON definidas.

---

### 2.2 Interface `NoteRepository`

**Descrição:** Definir um contrato de persistência para que os handlers não dependam de como as notas são guardadas. Isso permite trocar disco por SQLite e usar mocks nos testes.

**Passos:**
- [ ] Criar a interface em `internal/storage/repository.go`:
  ```go
  type NoteRepository interface {
      Save(ctx context.Context, note *models.Note) error
      List(ctx context.Context) ([]models.Note, error)
      GetByID(ctx context.Context, id string) (*models.Note, error)
  }
  ```
- [ ] Criar o erro sentinela `ErrNoteNotFound`

**Critério de pronto:** A interface e os erros estão definidos e compilando.

---

### 2.3 Armazenamento em disco

**Descrição:** Implementar o `NoteRepository` salvando cada nota como um arquivo `.md` em `STORAGE_DIR`. Os metadados (título, data, nome original) ficam num `index.json`.

**Passos:**
- [ ] Criar a struct `FileRepository` com o caminho base
- [ ] Criar a pasta automaticamente se ela não existir
- [ ] `Save`: grava `<id>.md` e atualiza o `index.json`
- [ ] `List`: lê o `index.json`
- [ ] `GetByID`: lê os metadados e o conteúdo do `.md`
- [ ] Proteger as escritas concorrentes com `sync.RWMutex`
- [ ] Usar uma escrita atômica (gravar num arquivo temporário e depois `os.Rename`) para não corromper o índice

**Critério de pronto:** As notas continuam salvas depois de reiniciar o servidor, e requisições simultâneas não corrompem os dados.

---

### 2.4 IDs únicos e sanitização de nomes

**Descrição:** Garantir que cada nota tenha um identificador único e que o nome do arquivo enviado pelo usuário não seja usado diretamente no disco, para evitar ataques de *path traversal*.

**Passos:**
- [ ] Gerar os IDs com `github.com/google/uuid`
- [ ] Salvar no disco sempre como `<uuid>.md`, nunca com o nome original
- [ ] Guardar o nome original só nos metadados, já limpo com `filepath.Base`
- [ ] Validar que o ID recebido na URL é um UUID válido

**Critério de pronto:** Enviar um arquivo chamado `../../etc/passwd.md` não escreve fora de `STORAGE_DIR`, e um ID inválido retorna `400`.

---

### 2.5 *(Opcional)* Implementação com SQLite

**Descrição:** Criar uma segunda implementação do `NoteRepository` usando SQLite, para praticar banco de dados e provar que a interface permite trocar a persistência.

**Passos:**
- [ ] Usar o `modernc.org/sqlite` (sem CGO) ou o `mattn/go-sqlite3`
- [ ] Criar a migration da tabela `notes`
- [ ] Implementar os 3 métodos da interface
- [ ] Escolher a implementação por configuração (`STORAGE_DRIVER=file|sqlite`)

**Critério de pronto:** A API funciona igual com os dois drivers, sem mudar os handlers.

---

### 2.6 Testes do repositório

**Descrição:** Garantir que a camada de persistência funciona antes de construir os endpoints em cima dela.

**Passos:**
- [ ] Usar `t.TempDir()` para isolar cada teste
- [ ] Testar: salvar e ler, listar várias notas, buscar um ID inexistente (`ErrNoteNotFound`) e persistência ao recriar o repositório
- [ ] Testar a concorrência com várias goroutines salvando ao mesmo tempo (rodar com `-race`)

**Critério de pronto:** Os testes passam com `-race` e a cobertura do pacote é ≥ 80%.

---

# Épico 3 — Salvar nota (upload)

### 3.1 `POST /notes` com upload de arquivo

**Descrição:** Endpoint principal de criação. Recebe um arquivo `.md` por `multipart/form-data`, que é o foco de "file uploads" do projeto.

**Passos:**
- [ ] Ler o arquivo com `r.ParseMultipartForm` e `r.FormFile("file")`
- [ ] Ler o conteúdo com `io.ReadAll`
- [ ] Extrair o título (primeiro `#` ou o nome do arquivo)
- [ ] Chamar `repo.Save`
- [ ] Retornar `201 Created` com o JSON da nota (sem o conteúdo) e o header `Location: /notes/{id}`

**Exemplo:**
```bash
curl -F "file=@minha-nota.md" localhost:8080/notes
```

**Critério de pronto:** O arquivo fica salvo no disco e a resposta é `201` com o ID.

---

### 3.2 `POST /notes` com texto Markdown (JSON)

**Descrição:** O enunciado também diz que a nota "pode ser passada como texto Markdown". Por isso o mesmo endpoint aceita um JSON, e o formato é escolhido pelo `Content-Type`.

**Passos:**
- [ ] Se `Content-Type: application/json`, decodificar `{"title": "...", "content": "..."}`
- [ ] Se `multipart/form-data`, usar o fluxo da task 3.1
- [ ] Para qualquer outro tipo, retornar `415 Unsupported Media Type`
- [ ] Exigir que `content` não esteja vazio

**Critério de pronto:** Os dois formatos criam notas corretamente.

---

### 3.3 Validações do upload

**Descrição:** Proteger a API contra entradas inválidas ou abusivas.

**Passos:**
- [ ] Limitar o tamanho do corpo com `http.MaxBytesReader(w, r.Body, cfg.MaxUploadSize)`
- [ ] Aceitar só as extensões `.md` e `.markdown`
- [ ] Validar que o conteúdo é texto UTF-8 válido (`utf8.Valid`)
- [ ] Retornar mensagens de erro claras:
  - `400` para campo ausente, extensão inválida ou arquivo vazio
  - `413` para arquivo grande demais

**Critério de pronto:** Cada caso inválido retorna o status certo com uma mensagem JSON.

---

### 3.4 Testes do endpoint de criação

**Descrição:** Cobrir o endpoint com testes de integração usando `httptest`.

**Passos:**
- [ ] Montar o corpo multipart nos testes com `mime/multipart.Writer`
- [ ] Casos: upload válido, JSON válido, arquivo `.txt`, arquivo grande demais, corpo vazio e content-type não suportado
- [ ] Usar um repositório real com `t.TempDir()` ou um fake em memória

**Critério de pronto:** Todos os casos de sucesso e de erro estão cobertos e passando.

---

# Épico 4 — Listar notas

### 4.1 `GET /notes` — listar notas

**Descrição:** Retornar todas as notas salvas (os arquivos enviados), sem o conteúdo, para manter a resposta leve.

**Passos:**
- [ ] Chamar `repo.List`
- [ ] Ordenar da mais recente para a mais antiga
- [ ] Retornar `200` com um array JSON (`[]`, e não `null`, quando estiver vazio)

**Exemplo de resposta:**
```json
[{"id":"…","title":"Minha nota","filename":"minha-nota.md","created_at":"2026-12-22T10:00:00Z"}]
```

**Critério de pronto:** O endpoint retorna a lista correta e `[]` quando não há notas.

---

### 4.2 `GET /notes/{id}` — buscar uma nota

**Descrição:** Retornar uma nota específica com o conteúdo Markdown bruto.

**Passos:**
- [ ] Ler o ID com `r.PathValue("id")` (Go 1.22+) ou `chi.URLParam`
- [ ] Retornar `404` se for `ErrNoteNotFound`
- [ ] Retornar a nota em JSON com o `content`
- [ ] *(Opcional)* Com `Accept: text/markdown`, devolver só o texto bruto

**Critério de pronto:** Retorna a nota quando ela existe, `404` quando não existe e `400` para um ID inválido.

---

### 4.3 *(Opcional)* Paginação e ordenação

**Descrição:** Preparar a listagem para muitas notas.

**Passos:**
- [ ] Parâmetros `?page=1&limit=20` (limite máximo de 100)
- [ ] Parâmetro `?sort=created_at|title`
- [ ] Retornar os metadados de paginação (`total`, `page`, `limit`)

**Critério de pronto:** A paginação funciona e trata valores inválidos.

---

### 4.4 Testes dos endpoints de leitura

**Descrição:** Garantir o comportamento da listagem e da busca.

**Passos:**
- [ ] Testar a lista vazia, a lista com várias notas e a ordenação
- [ ] Testar a busca de uma nota existente, inexistente e com ID malformado

**Critério de pronto:** Os testes estão passando.

---

# Épico 5 — Renderizar em HTML

### 5.1 Escolher a biblioteca de Markdown

**Descrição:** O projeto pede o uso de uma lib para fazer o parse e a renderização. Compare as opções antes de decidir.

**Passos:**
- [ ] Avaliar o `github.com/yuin/goldmark` (compatível com CommonMark, extensível; é o usado pelo Hugo)
- [ ] Avaliar o `github.com/gomarkdown/markdown`
- [ ] Registrar a escolha e o motivo no README

**Critério de pronto:** A lib está escolhida e a decisão documentada.

---

### 5.2 Serviço de renderização

**Descrição:** Encapsular a conversão Markdown → HTML num pacote próprio, sem depender de HTTP, o que facilita os testes e permite trocar a lib depois.

**Passos:**
- [ ] Criar `internal/markdown/renderer.go` com `Render(src []byte) ([]byte, error)`
- [ ] Criar a instância do goldmark uma única vez e reutilizá-la
- [ ] Testar títulos, ênfase, listas, links, imagens e blocos de código

**Critério de pronto:** A função converte corretamente os elementos básicos.

---

### 5.3 `GET /notes/{id}/html`

**Descrição:** Endpoint que devolve a nota renderizada como HTML, pronta para abrir no navegador.

**Passos:**
- [ ] Buscar a nota no repositório (`404` se não existir)
- [ ] Renderizar o conteúdo
- [ ] Envolver o resultado num template HTML mínimo (`<html><head><title>{título}</title>…`) usando `html/template`
- [ ] Definir o header `Content-Type: text/html; charset=utf-8`

**Critério de pronto:** Ao abrir `localhost:8080/notes/{id}/html` no navegador, a nota aparece formatada.

---

### 5.4 Sanitizar o HTML (segurança)

**Descrição:** Uma nota pode conter HTML ou JavaScript malicioso. Sem sanitização, a API fica vulnerável a XSS.

**Passos:**
- [ ] Manter o modo padrão do goldmark, que não renderiza HTML bruto (não ativar `html.WithUnsafe()`)
- [ ] Passar o resultado pelo `github.com/microcosm-cc/bluemonday` (`UGCPolicy`)
- [ ] Bloquear links `javascript:`

**Critério de pronto:** Uma nota com `<script>alert(1)</script>` ou `[x](javascript:alert(1))` não executa código.

---

### 5.5 Extensões GFM

**Descrição:** Ativar os recursos do GitHub Flavored Markdown, que os usuários costumam esperar.

**Passos:**
- [ ] Ativar `extension.GFM` (tabelas, strikethrough, autolinks, task lists)
- [ ] *(Opcional)* Syntax highlighting com o `goldmark-highlighting`
- [ ] *(Opcional)* IDs automáticos nos títulos (`parser.WithAutoHeadingID()`)

**Critério de pronto:** Tabelas e checklists renderizam corretamente.

---

### 5.6 Testes do renderizador

**Descrição:** Garantir que a renderização e a sanitização continuem funcionando com o tempo.

**Passos:**
- [ ] Testes table-driven com pares de entrada Markdown e saída HTML esperada
- [ ] Testes de segurança (XSS)
- [ ] Teste do handler `/html` (status, content-type e corpo)

**Critério de pronto:** Os testes estão passando.

---

# Épico 6 — Verificação de gramática

### 6.1 Escolher a solução de gramática

**Descrição:** Escolher a ferramenta que vai verificar a gramática. Não existe uma lib de gramática madura em Go puro, então o caminho mais comum é uma API externa.

**Passos:**
- [ ] Estudar a API do **LanguageTool** (`POST /v2/check`): a pública é gratuita com limite de requisições, e também dá para rodar localmente com Docker (`erikvl87/languagetool`)
- [ ] Ler a documentação dos parâmetros (`text`, `language`) e do formato da resposta (`matches`)
- [ ] Registrar a decisão no README

**Critério de pronto:** A ferramenta está escolhida e foi testada manualmente com `curl`.

---

### 6.2 Interface `GrammarChecker` e client do LanguageTool

**Descrição:** Criar uma abstração para a verificação de gramática e implementá-la com o LanguageTool. A interface permite usar mocks nos testes e trocar de provedor depois.

**Passos:**
- [ ] Definir:
  ```go
  type GrammarChecker interface {
      Check(ctx context.Context, text, lang string) ([]Issue, error)
  }
  type Issue struct {
      Message      string   `json:"message"`
      Offset       int      `json:"offset"`
      Length       int      `json:"length"`
      Replacements []string `json:"replacements"`
      Rule         string   `json:"rule"`
  }
  ```
- [ ] Implementar o `LanguageToolClient` com `http.Client` e timeout (ex.: 10s)
- [ ] Enviar a requisição como `application/x-www-form-urlencoded`
- [ ] Converter a resposta do LanguageTool para `[]Issue`
- [ ] Tratar erros de rede e o status `429` (limite de requisições)

**Critério de pronto:** O client retorna os erros de um texto com erros propositais.

---

### 6.3 Extrair texto puro do Markdown

**Descrição:** Mandar o Markdown cru para o verificador gera falsos positivos (`#`, `**`, URLs, código). Antes de verificar, é preciso extrair só o texto legível.

**Passos:**
- [ ] Usar o AST do goldmark para percorrer os nós e juntar apenas os nós de texto
- [ ] Ignorar blocos de código, código inline, URLs e HTML
- [ ] Separar os parágrafos com quebra de linha
- [ ] *(Avançado)* Mapear os offsets do texto puro de volta para as posições no Markdown original

**Critério de pronto:** Uma nota com blocos de código não gera erros de gramática dentro do código.

---

### 6.4 Endpoints de gramática

**Descrição:** Expor a verificação de gramática pela API, que é um dos 4 requisitos do projeto.

**Passos:**
- [ ] `POST /notes/{id}/grammar`: verifica uma nota já salva
- [ ] `POST /grammar`: verifica um texto enviado no corpo (`{"content": "..."}`) sem salvar
- [ ] Retornar `200` com `{"issues": [...], "count": N}`
- [ ] Retornar `502 Bad Gateway` se o LanguageTool falhar e `504` em caso de timeout

**Critério de pronto:** Os dois endpoints retornam os erros encontrados e tratam as falhas do serviço externo.

---

### 6.5 Suporte a idioma

**Descrição:** Permitir verificar notas em idiomas diferentes (ex.: português e inglês).

**Passos:**
- [ ] Parâmetro `?lang=pt-BR` (padrão `auto`, que deixa o LanguageTool detectar o idioma)
- [ ] Validar os códigos aceitos (`pt-BR`, `en-US`, `auto`…)
- [ ] *(Opcional)* Guardar o idioma preferido na própria nota

**Critério de pronto:** A verificação funciona em português e em inglês.

---

### 6.6 Testes da gramática com mock

**Descrição:** Testar a lógica sem depender da rede nem do limite de requisições da API pública.

**Passos:**
- [ ] Criar um `fakeGrammarChecker` que implementa a interface
- [ ] Testar o client do LanguageTool com `httptest.NewServer` simulando as respostas
- [ ] Testar os cenários de sucesso, erro `500`, timeout e JSON inválido
- [ ] Testar a extração de texto (task 6.3)

**Critério de pronto:** Os testes passam offline.

---

# Épico 7 — Qualidade e acabamento

### 7.1 Padronizar as respostas de erro

**Descrição:** Garantir que todos os erros da API tenham o mesmo formato, o que facilita a vida de quem consome a API.

**Passos:**
- [ ] Criar os helpers `writeJSON(w, status, v)` e `writeError(w, status, msg)`
- [ ] Usar o formato `{"error": "mensagem"}`
- [ ] Não vazar detalhes internos (stack traces, caminhos de arquivo) nas respostas
- [ ] Refatorar todos os handlers para usar os helpers

**Critério de pronto:** Todos os handlers seguem o mesmo padrão.

---

### 7.2 Middlewares de logging e recover

**Descrição:** Registrar cada requisição e impedir que um panic derrube o servidor.

**Passos:**
- [ ] Middleware de log com `log/slog`: método, rota, status, duração e ID da requisição
- [ ] Middleware de recover que transforma um panic em `500` e registra o erro
- [ ] *(Opcional)* Middleware de request ID (header `X-Request-ID`)

**Critério de pronto:** As requisições aparecem no log, e um panic forçado retorna `500` sem derrubar o processo.

---

### 7.3 Graceful shutdown

**Descrição:** Ao parar o servidor (Ctrl+C ou `docker stop`), terminar as requisições em andamento antes de sair.

**Passos:**
- [ ] Capturar `SIGINT` e `SIGTERM` com `signal.NotifyContext`
- [ ] Chamar `server.Shutdown(ctx)` com timeout (ex.: 10s)
- [ ] Registrar no log o início e o fim do desligamento

**Critério de pronto:** Uma requisição em andamento termina antes de o processo sair.

---

### 7.4 Docker e docker-compose

**Descrição:** Empacotar a aplicação e subir as dependências com um único comando.

**Passos:**
- [ ] `Dockerfile` multi-stage: build com `golang:1.x` e imagem final `gcr.io/distroless/static` ou `alpine`
- [ ] `docker-compose.yml` com os serviços `api` e `languagetool`
- [ ] Volume para a pasta de notas (`STORAGE_DIR`)
- [ ] Healthcheck usando `/health`

**Critério de pronto:** `docker compose up` sobe tudo, e a API usa o LanguageTool local.

---

### 7.5 Documentar a API

**Descrição:** Documentar todos os endpoints para quem for usar ou avaliar o projeto.

**Passos:**
- [ ] Escrever o `openapi.yaml` com todas as rotas, parâmetros, corpos e respostas
- [ ] *(Alternativa)* Criar uma coleção do Postman ou do Bruno no repositório
- [ ] Atualizar o README com exemplos de `curl` para cada endpoint

**Critério de pronto:** Todos os endpoints estão documentados com exemplos.

---

### 7.6 CI no GitHub Actions

**Descrição:** Rodar build, testes e lint automaticamente a cada push ou pull request.

**Passos:**
- [ ] Criar `.github/workflows/ci.yml`
- [ ] Etapas: checkout, `setup-go` (com cache), `go build ./...`, `go test -race -cover ./...` e `golangci-lint-action`
- [ ] Adicionar o badge do CI no README

**Critério de pronto:** O pipeline fica verde na branch `main`.

---

### 7.7 Revisão final e envio da solução

**Descrição:** Revisar o projeto inteiro e enviar a solução no roadmap.sh.

**Passos:**
- [ ] Conferir os 4 requisitos: gramática, salvar, listar e HTML
- [ ] Revisar o README (instruções, decisões técnicas e exemplos)
- [ ] Deixar o repositório público no GitHub
- [ ] Enviar o link em "Submit Solution" no roadmap.sh

**Critério de pronto:** A solução foi enviada e aparece em "Community Solutions".

---

> Observações: a página do roadmap.sh não define se a nota chega como upload de arquivo ou como texto, por isso as tasks 3.1 e 3.2 cobrem os dois formatos. Ela também não indica bibliotecas: goldmark, bluemonday e LanguageTool são apenas sugestões.
