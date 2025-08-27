# Sistema de Gerenciamento de Produtos em Go 📦

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/HTML5-E34F26?style=for-the-badge&logo=html5&logoColor=white" alt="HTML">
  <img src="https://img.shields.io/badge/CSS3-1572B6?style=for-the-badge&logo=css3&logoColor=white" alt="CSS">
</p>

<p align="center">
  Um sistema web completo para gerenciamento de produtos, desenvolvido em Go, seguindo o padrão arquitetural MVC.
</p>

---

## ✨ Funcionalidades Principais

- **Listagem de Produtos**: Visualização de todos os produtos cadastrados no banco de dados.
- **Adição de Novos Produtos**: Formulário para inserção de novos itens.
- **Edição de Produtos**: Modificação de informações de produtos existentes.
- **Exclusão de Produtos**: Remoção de produtos com caixa de diálogo para confirmação.

---

## 🏛️ Arquitetura do Projeto (MVC)

O projeto foi estruturado utilizando o padrão **Model-View-Controller (MVC)** para garantir uma separação clara de responsabilidades e facilitar a manutenção do código.

- **Model (`/models`)**: Representa a estrutura de dados da aplicação. É responsável pela lógica de negócio e pela interação com o banco de dados (consultas, inserções, atualizações e exclusões).

- **View (`/templates`)**: É a camada de apresentação, responsável por exibir as informações ao usuário. Em nosso projeto, as views são compostas por arquivos HTML que renderizam os dados fornecidos pelo Controller.

- **Controller (`/controllers`)**: Atua como um intermediário entre o Model e a View. Ele recebe as requisições do usuário, processa os dados (com a ajuda do Model) e decide qual View será exibida.

As rotas da aplicação estão definidas no arquivo `/routes/routes.go`, que mapeia as URLs para as funções correspondentes no Controller, mantendo o código organizado e legível.

---

## 🚀 Como Executar o Projeto

Siga os passos abaixo para configurar e executar o projeto em seu ambiente local.

### 1. Pré-requisitos

- [Go](https://golang.org/dl/) (versão 1.15 ou superior)
- [PostgreSQL](https://www.postgresql.org/download/) ou um banco de dados de sua preferência.

### 2. Instalação

Clone o repositório para sua máquina local:

```bash
git clone https://github.com/vinicius-lugli/loja.git
cd loja
```

Instale as dependências do projeto:

```bash
go mod tidy
```

### 3. Configuração do Banco de Dados

1. Crie um banco de dados com o nome de sua preferência.
2. Crie a seguinte tabela para armazenar os produtos:

```sql
CREATE TABLE produtos (
    id SERIAL PRIMARY KEY,
    nome VARCHAR(100) NOT NULL,
    descricao TEXT,
    preco NUMERIC(10, 2) NOT NULL,
    quantidade INT NOT NULL
);
```

3. Configure a string de conexão com o banco de dados no arquivo `db/db.go`.

### 4. Executando a Aplicação

Para iniciar o servidor, execute o comando:

```bash
go run main.go
```

A aplicação estará disponível em `http://localhost:8000`.

---

## 📁 Estrutura de Diretórios

A estrutura de diretórios do projeto foi organizada da seguinte forma:

```
/
├── controllers/    # Contém a lógica de controle da aplicação
├── db/             # Configuração e conexão com o banco de dados
├── models/         # Estruturas de dados e lógica de negócio
├── routes/         # Definição das rotas da aplicação
├── templates/      # Arquivos HTML (views)
├── main.go         # Ponto de entrada da aplicação
└── go.mod          # Gerenciador de dependências
```
