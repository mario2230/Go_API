# API de álbuns em Go

Projeto simples feito para **estudo e prática de Go** e do framework
[Gin](https://github.com/gin-gonic/gin). A API demonstra como criar rotas HTTP,
receber dados em JSON e devolver respostas JSON.

> **Apenas para fins educacionais.** Este projeto não foi preparado para uso em
> produção. Os álbuns ficam armazenados somente na memória: as alterações são
> perdidas quando o servidor é encerrado. Não há banco de dados nem autenticação.

## O que a API faz

A aplicação mantém uma lista inicial de álbuns e oferece estas rotas:

| Método | Rota | Ação |
| --- | --- | --- |
| `GET` | `/albums` | Retorna todos os álbuns. |
| `GET` | `/albums/:id` | Retorna o álbum com o ID informado. |
| `POST` | `/albums` | Adiciona um álbum à lista em memória. |

O servidor é iniciado em `localhost:8080`.

## Requisitos

- Go instalado.
- A dependência Gin, declarada no `go.mod`.

## Executar

Na pasta do projeto, rode:

```bash
go run .
```

O servidor ficará disponível em `http://localhost:8080`. Para pará-lo, use
`Ctrl+C` no terminal.

## Exemplos de uso

Listar todos os álbuns:

```bash
curl http://localhost:8080/albums
```

Buscar um álbum pelo ID:

```bash
curl http://localhost:8080/albums/1
```

Adicionar um álbum:

```bash
curl -X POST http://localhost:8080/albums \
  -H "Content-Type: application/json" \
  -d '{"ID":"4","Title":"Kind of Blue","Artist":"Miles Davis","Price":29.99}'
```

## Dependências do Go

- `go get github.com/gin-gonic/gin@latest` baixa e adiciona o Gin ao projeto,
  atualizando `go.mod` e `go.sum`.
- `go mod tidy` analisa os imports do projeto e sincroniza `go.mod` e
  `go.sum`, adicionando dependências necessárias e removendo as que não são
  mais usadas.
