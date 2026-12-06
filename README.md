# Trabalho Final — Estrutura de Dados 2

Trabalho Final Prático — Estruturas de Dados Avançadas no Mundo Real  
Engenharia de Software (5º Período) — Campus Rio Verde

## Descrição

Aplicação web em **Go** para cálculo de menor rota com o algoritmo de **Dijkstra** sobre malhas viárias carregadas do **OpenStreetMap**, com bloqueio e desbloqueio dinâmico de vias, recálculo automático de rota e visualização interativa em **Google Maps** ou em **modo offline via HTML5 Canvas** (com zoom, pan, destaque de cruzamentos e nome de rua no *hover*).

## Integrantes

- João Paulo Gomes de Oliveira Sousa
- Henrique Antunes da Silva
- Carlos Henrique Felix de Sousa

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