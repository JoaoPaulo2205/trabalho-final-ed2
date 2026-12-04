# Trabalho Final — Estrutura de Dados 2

Trabalho Final Prático — Estruturas de Dados Avançadas no Mundo Real
Engenharia de Software (5º Período) — Campus Rio Verde

## Integrantes

- João Paulo
- Henrique Antunes
- Carlos Felix

## Estrutura de dados

Grafo Ponderado com caminho mínimo via Dijkstra, aplicado à roteirização urbana com dados do OpenStreetMap e interdição dinâmica de vias. Lista de adjacência, fila de prioridade (Min-Heap) e Dijkstra são implementados manualmente, sem bibliotecas externas de grafos.

## Estrutura do projeto

```text
.
├── cmd/app/          # Ponto de entrada da aplicação
├── internal/
│   ├── graph/        # Grafo, Min-Heap e Dijkstra
│   ├── osm/          # Parser OpenStreetMap e Haversine
│   ├── router/       # Integração OSM -> Grafo
│   └── ui/           # Interface de usuário
├── data/             # Recorte do mapa offline
└── docs/             # RF, RNF e Manual de Usuário
```

## Como executar

Pré-requisito: Go 1.22 ou superior.

```bash
go run ./cmd/app
```

## Como testar

```bash
go test ./...
```

## Contribuição

Antes de contribuir, leia o [AGENTS.md](AGENTS.md) com o padrão de branches, commits e regras técnicas do projeto.
