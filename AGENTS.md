# Guia de Contribuição e Fluxo de Trabalho (`AGENTS.md`)

Este documento define o padrão obrigatório de **branches**, **commits** e **regras técnicas** para o desenvolvimento do Trabalho Final de Estrutura de Dados 2 (Roteirização Urbana com OpenStreetMap + Dijkstra em Go).

---

## 1. Estrutura de Branches

Utilizamos um fluxo enxuto baseado em `main` e `develop`:

- `main`: branch estável de entrega/produção. Recebe apenas merges vindos da `develop` quando o código estiver testado e validado.
- `develop`: branch principal de integração. **Toda nova tarefa deve partir da `develop` e retornar para a `develop` via Pull Request.**

### Nomenclatura das Branches de Trabalho

Sempre use letras minúsculas, palavras separadas por hífen (`kebab-case`), sem acentos e vinculando o número da issue:

```text
<tipo>/<numero-da-issue>-<descricao-curta>
```

Tipos permitidos:
- `feat/` — Nova funcionalidade (ex: `feat/2-grafo-lista-adjacencia`, `feat/5-parser-osm`)
- `fix/` — Correção de bug (ex: `fix/3-dijkstra-destino-inalcancavel`)
- `test/` — Criação ou ajuste de testes (ex: `test/4-testes-unitarios-grafo`)
- `docs/` — Documentação (ex: `docs/9-manual-usuario`)
- `refactor/` — Refatoração sem mudança de comportamento (ex: `refactor/6-servico-roteirizacao`)
- `chore/` — Setup, organização de pastas, `go.mod` (ex: `chore/1-setup-arquitetura-go`)

### Passo a passo antes de codar

```bash
git checkout develop
git pull origin develop
git checkout -b feat/2-grafo-lista-adjacencia
```

---

## 2. Padrão de Commits (Conventional Commits — Sem Body)

Todos os commits devem seguir o padrão **Conventional Commits** em **uma única linha** (apenas cabeçalho, **sem body** e sem footer).

### Formato

```text
<tipo>(<escopo opcional>): <descrição curta no imperativo>
```

### Tipos permitidos

| Tipo | Quando usar |
| :--- | :--- |
| `feat` | Implementação de nova funcionalidade |
| `fix` | Correção de erro ou comportamento inesperado |
| `docs` | Alterações em documentação (`README.md`, `AGENTS.md`, RF/RNF, Manual) |
| `test` | Adição ou manutenção de testes unitários / benchmarks |
| `refactor` | Reestruturação de código sem alterar funcionalidade |
| `chore` | Configurações de projeto, `go.mod`, estrutura de diretórios |

### Exemplos válidos

- `chore(setup): initialize go module and modular directory structure`
- `feat(graph): implement weighted adjacency list and edge blocking`
- `feat(dijkstra): add manual min-heap and route reconstruction`
- `fix(osm): handle oneway street direction during parsing`
- `test(graph): add edge cases for negative weights and unreachable targets`
- `docs: add functional requirements and user manual`

### Regras dos Commits

- **Proibido usar body** (mantenha a mensagem em apenas 1 linha).
- **Proibido incluir `Co-authored-by`** ou qualquer trailer/footer no commit.
- Escreva a descrição de forma objetiva, iniciando em minúsculo após `: ` e sem ponto final.
- **Rastreabilidade obrigatória:** cada integrante da equipe deve fazer commits próprios nas suas respectivas issues (não concentre os commits do trio em uma única conta).

---

## 3. Regras Técnicas do Projeto

- **Linguagem:** Exclusivamente **Go** (`.go`).
- **Sem comentários no código:** não deixe comentários (`//` ou `/* ... */`) nos arquivos `.go`; escreva código limpo e autoexplicativo com nomes claros de funções, structs e variáveis.
- **Implementação Autoral:** É proibido utilizar bibliotecas externas de grafos ou caminho mínimo. A lista de adjacência, a fila de prioridade (Min-Heap) e o algoritmo de Dijkstra devem ser implementados manualmente pela equipe.
- **Tratamento Defensivo:** Nenhuma operação pode gerar `panic` por referência nula, grafo vazio, vértice/aresta inexistente, peso menor ou igual a zero ou destino inalcançável.
- **Organização Modular:** Manter separação clara entre estrutura de dados (`internal/graph`), ingestão OpenStreetMap (`internal/osm`), lógica de roteirização (`internal/router`) e interface de usuário (`internal/ui` / `cmd`).
