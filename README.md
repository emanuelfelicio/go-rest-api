# Go REST API - Book Management

Este projeto é uma API REST simples desenvolvida em Go, focada na prática de princípios RESTful. Ela gerencia um recurso de 'livro', demonstrando as operações CRUD (Create, Read, Update, Delete) através de camadas bem definidas.

## Funcionalidades

*   **Listar Livros (GET /api/books)**: Retorna todos os livros.
*   **Obter Livro por ID (GET /api/books/:id)**: Retorna um livro específico pelo seu ID.
*   **Criar Livro (POST /api/books)**: Adiciona um novo livro.
*   **Atualizar Livro (PUT /api/books/:id)**: Atualiza um livro existente pelo seu ID.
*   **Deletar Livro (DELETE /api/books/:id)**: Remove um livro pelo seu ID.

## Tecnologias Utilizadas

*   **Go Lang**: Linguagem de programação.
*   **Gin Web Framework**: Para construir a API web.
*   **PostgreSQL**: Banco de dados relacional.
*   **`golang-migrate/migrate`**: Para migrações de banco de dados.

## Como Executar

1.  **Clone o repositório:**
    ```bash
    git clone https://github.com/emanuelfelicio/go-rest-api
    cd go-rest-api
    ```

2.  **Configurar Variáveis de Ambiente:**
    Crie um arquivo `.env` na raiz do projeto com as suas credenciais do PostgreSQL. Exemplo:
    ```
    POSTGRES_DB = db
    POSTGRES_USER = user
    POSTGRES_PASSWORD = postgres
    POSTGRES_URL = postgres://user:postgres@localhost:5432/db?sslmode=disable
    ```

3.  **Subir o Banco de Dados com Docker Compose:**
    Certifique-se de ter o Docker e o Docker Compose instalados.
    ```bash
    docker-compose up -d db
    ```

4.  **Executar Migrações do Banco de Dados:**
    Com o banco de dados Docker em execução, certifique-se de ter o `migrate` CLI instalado e execute as migrações:
    ```bash
    migrate -path db/migrations -database "postgresql://user:password@localhost:5432/books_db?sslmode=disable" up
    ```
    (Ajuste a string de conexão conforme as variáveis no seu `.env`)

5.  **Executar a Aplicação:**
    ```bash
    go run cmd/main.go
    ```
    A API estará disponível em `http://localhost:8080/api`.

---
