# lets_go

Meu projeto de estudo de Go, seguindo o livro *Let's Go*, de Alex Edwards.

É o **Snippetbox**, um site para salvar e ver trechos de texto (snippets). O livro usa MySQL; aqui eu uso **PostgreSQL**.

## Como rodar

Precisa de Go e de um PostgreSQL rodando em `localhost:5432`.

1. Crie o banco:

   ```
   createdb snippetbox
   ```

2. Entre nele com `psql snippetbox` e crie a tabela:

   ```sql
   CREATE TABLE snippets (
       id      SERIAL PRIMARY KEY,
       title   VARCHAR(100) NOT NULL,
       content VARCHAR      NOT NULL,
       created TIMESTAMPTZ  NOT NULL,
       expires TIMESTAMPTZ  NOT NULL
   );
   ```

3. Ligue o servidor, na raiz do projeto:

   ```
   go run ./cmd/web
   ```

A porta padrão é a 4000. Para trocar: `go run ./cmd/web -port=:8080`

## Rotas

| Método | Rota | O que faz |
|---|---|---|
| GET | `/` | Página inicial, com os snippets recentes |
| GET | `/snippet/view/{id}` | Mostra um snippet |
| GET | `/snippet/create` | Formulário de criação (ainda só um texto) |
| POST | `/snippet/create` | Salva um snippet (por enquanto com valores fixos) |
| GET | `/teapot` | Responde 418, só por diversão |

## Organização das pastas

```
cmd/web/          servidor: main, rotas, handlers e helpers
internal/models/  acesso ao banco (todo o SQL fica aqui)
ui/html/pages/    páginas HTML
```

## O que aprendi até agora

### Servidor e rotas (capítulo 2)

- Um **handler** é a função que responde a uma rota: lê o pedido em `r` e escreve a resposta em `w`.
- O **mux** (roteador) escolhe qual handler atende cada endereço.
- `ListenAndServe` prende o programa: ele fica ali esperando pedidos.
- `/` sozinho responde por qualquer endereço. `/{$}` responde só pela página inicial.
- `{id}` na rota é um pedaço variável, lido com `r.PathValue("id")`. Ele vem como texto, e `strconv.Atoi` transforma em número.
- Colocar o método na rota (`GET`, `POST`) faz o Go responder 405 sozinho para os outros.
- A ordem da resposta importa: cabeçalho, depois status, depois conteúdo.

### Templates HTML (capítulos 2 e 5)

- `template.ParseFiles` abre o arquivo e `Execute` escreve a página em `w`.
- O segundo argumento do `Execute` são os dados. No template, `{{.Title}}` é o campo `Title` do que foi passado.
- O template usa o nome do campo da **struct**, não o da coluna do banco.
- Usar `html/template`, e não `text/template`, porque ele protege contra HTML malicioso nos dados.

### Configuração e erros (capítulo 3)

- `flag` lê opções da linha de comando, como a porta.
- `log/slog` escreve logs organizados, com nível e campos.
- A struct `application` guarda o que os handlers precisam, como o logger e o acesso ao banco. Os handlers são métodos dela. Isso é **injeção de dependência**.
- `serverError` registra o erro no log e responde 500, sem mostrar detalhes a quem acessa.
- Depois de tratar um erro, sempre `return`. Sem ele, a função continua.

### Banco de dados (capítulo 4)

- `sql.Open` só prepara a conexão. Quem testa de verdade é o `Ping`.
- Se o banco falhar ao iniciar, o programa registra o motivo e fecha com `os.Exit(1)`.
- O SQL fica nos **models**, separado dos handlers.
- Valores entram por `$1`, `$2`, nunca colando texto no SQL. Isso evita SQL injection.
- `QueryRow` traz uma linha e `Scan` copia as colunas para as variáveis, na mesma ordem do `SELECT`.
- `RETURNING id` devolve o id criado pelo `INSERT`.
- `Query` traz várias linhas: `for rows.Next()` lê uma por vez, `defer rows.Close()` fecha no final e `rows.Err()` confere se a leitura terminou bem.
- `sql.ErrNoRows` quer dizer "não achei": vira 404. Outros erros viram 500.
- **Transação** junta vários comandos: ou todos valem, ou nenhum vale.

### Detalhes do Go

- Nome com letra maiúscula é público. Com minúscula, só é visto dentro do próprio pacote.
- `%+v` mostra uma struct com os nomes dos campos, mas isso não é JSON. Para JSON existe o `encoding/json`.

## Provas práticas

Além do livro, fiz dois exercícios em um projeto separado, para treinar com menos cópia:

1. **Servidor web**: rotas, template, flag, logger e tratamento de erros.
2. **API de tarefas com PostgreSQL**: criar, buscar por id e listar as 5 mais novas em JSON.

## Próximos passos

- [ ] Mostrar a lista de snippets na página inicial com `range`
- [ ] Em `GetRecent`: esconder os vencidos, conferir `rows.Err()` e trocar `SELECT *` pelos nomes das colunas
- [ ] Reaproveitar partes das páginas (layout base e partials)
- [ ] Arquivos estáticos (CSS, imagens)
- [ ] Formulário de verdade para criar snippets
- [ ] Continuar o livro a partir do capítulo 5
