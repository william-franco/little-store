# Little Store

Loja simples full-stack para o usuário final: catálogo de produtos, carrinho, checkout e perfil. O front-end é um app **Flutter**; a API é **.NET 10 Minimal API** com **SQLite**, autenticação **JWT + refresh token** e documentação via **Scalar**.

## Sobre o projeto

| Camada | Tecnologia | Descrição |
|--------|------------|-----------|
| App | Dart SDK ^3.14.4 | Interface do cliente (login, produtos, carrinho, perfil) |
| API | .NET 10 Minimal API | REST monolítica com JWT, carrinho, pedidos e favoritos |
| Banco | SQLite + EF Core | Migrations automáticas; arquivo `little_store.db` |

## Estrutura do monorepo

```
little_store/
├── LittleStoreBackend/     → [README do backend](LittleStoreBackend/README.md)
└── little-store-app/       → [README do app](little-store-app/README.md)
```

Documentação complementar:

| Documento | Conteúdo |
|-----------|----------|
| [`little-store-app/README.md`](little-store-app/README.md) | Arquitetura Flutter, testes, coverage, screenshots |
| [`LittleStoreBackend/README.md`](LittleStoreBackend/README.md) | Pacotes, migrations, execução e URLs da API |

## Pré-requisitos

- [.NET 10 SDK](https://dotnet.microsoft.com/download)
- [Dart SDK ^3.14.4](https://dart.dev/get-dart) (via [Flutter SDK](https://flutter.dev/docs/get-started/install))

## Quick start

### 1. Backend

```bash
cd LittleStoreBackend
dotnet run
```

A API REST sobe em `http://localhost:5064/api/v1`. O banco é criado/atualizado automaticamente via EF Core migrations, com produtos de exemplo.

Para migrations, pacotes e documentação interativa (Scalar), consulte [`LittleStoreBackend/README.md`](LittleStoreBackend/README.md).

#### Backend com Kiri (Docker)

Alternativa ao `dotnet run`: com [Kiri](https://kiri.dev) ativo, em `LittleStoreBackend` execute `kiri compose up -d` (API em **http://localhost:5064/api/v1**). Na pasta do monorepo `flutter-apps`: `./flutter-backend-kiri.sh up little-store`. Ver [Run with Kiri (Docker)](LittleStoreBackend/README.md#run-with-kiri-docker) no README do backend.

### 2. App Flutter

```bash
cd little-store-app
flutter pub get
flutter run
```

> O backend deve estar em execução antes de usar o app.

Para arquitetura, testes e coverage, consulte [`little-store-app/README.md`](little-store-app/README.md).

## Integração app ↔ API

Base URL configurada em `little-store-app/lib/src/common/constants/api_constant.dart`:

| Plataforma | URL |
|------------|-----|
| Web / Desktop / iOS | `http://localhost:5064/api/v1` |
| Android Emulator | `http://10.0.2.2:5064/api/v1` |

Scalar: `http://localhost:5064/scalar` · OpenAPI: `http://localhost:5064/openapi/v1.json` · Detalhes no [README do backend](LittleStoreBackend/README.md).

## Funcionalidades

### Autenticação
- Cadastro, login e logout
- Sessão com JWT + refresh token

### Produtos
- Grid com busca por nome ou descrição
- Detalhe do produto (toque no card)
- Adicionar ao carrinho e favoritar

### Carrinho e checkout
- Badge de quantidade na AppBar
- Alterar quantidade, remover itens e finalizar compra

### Perfil
- Dados do usuário e data de cadastro
- Minhas compras (histórico com data da compra)
- Favoritos e configurações (tema escuro)

### Navegação
- Via AppBar (sem bottom navigation)
- Produtos → carrinho / perfil; demais telas com botão voltar

## Fluxo do usuário

```mermaid
flowchart TD
    Register[Cadastro / Login] --> Products[Grid de produtos]
    Products -->|toque no card| Detail[Detalhe do produto]
    Detail -->|favoritar| Favorites[Lista de favoritos]
    Detail -->|adicionar| Cart[Carrinho]
    Products -->|badge| Cart
    Cart --> Checkout[Checkout]
    Checkout --> Orders[Minhas compras]
    Products --> Profile[Perfil]
    Profile --> Orders
    Profile --> Favorites
    Profile --> Settings[Configurações]
    Profile -->|Sair| Register
```

1. Cadastre-se ou faça login
2. Navegue pelos produtos (busca opcional)
3. Toque em um produto para ver detalhes e favoritar
4. Adicione itens ao carrinho e finalize a compra
5. Consulte Minhas compras e Favoritos no perfil
6. Saia quando desejar

## E2E Flutter (Linux)

- **CI:** o job Flutter roda `integration_test` em smoke (`CI_SMOKE`) com `xvfb`, sem subir a API (integração HTTP fica no job `backend-integration` com `dotnet test`).
- **Local com API:** na pasta `flutter-apps`, suba o backend (`./flutter-backend-kiri.sh up little-store` ou `dotnet run` em `LittleStoreBackend`) e execute em `little-store-app`:

```bash
flutter test integration_test -d linux
```

## Examples of commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":building_construction: Update project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
git add . && git commit -m ":memo: Updated code documentation." && git push
git add . && git commit -m ":white_check_mark: Added feature xyz." && git push
git add . && git commit -m ":wrench: Fixed xyz usage." && git push
git add . && git commit -m ":heavy_minus_sign: Removed xyz." && git push
git add . && git commit -m ":memo: Adjusted project imports." && git push
git add . && git commit -m ":arrow_up: Updated dependencies." && git push
git add . && git commit -m ":arrow_down: Removed dependencies." && git push
git add . && git commit -m ":wastebasket: Removed unused code." && git push
git add . && git commit -m ":test_tube: Added test functionality xyz." && git push
git add . && git commit -m ":construction_worker: Building in progress." && git push
git add . && git commit -m ":construction_worker: Added CI build system." && git push
```

## License

[MIT License](https://opensource.org/licenses/MIT)

Copyright (c) 2026 William Franco.

