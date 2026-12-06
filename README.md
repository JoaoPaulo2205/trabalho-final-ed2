# Trabalho Final — Estrutura de Dados 2

Trabalho Final Prático — Estruturas de Dados Avançadas no Mundo Real  
Engenharia de Software (5º Período) — Campus Rio Verde

## Descrição

Aplicação web em **Go** para cálculo de menor rota com o algoritmo de **Dijkstra** sobre malhas viárias carregadas do **OpenStreetMap**, com bloqueio e desbloqueio dinâmico de vias, recálculo automático de rota e visualização interativa em **Google Maps** ou em **modo offline via HTML5 Canvas** (com zoom, pan, destaque de cruzamentos e nome de rua no *hover*).

## Integrantes

- Carlos Henrique Felix de Sousa
- Henrique Antunes da Silva
- João Paulo Gomes de Oliveira Sousa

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

## Documentação

- [Requisitos Funcionais, Requisitos Não Funcionais e Manual do Usuário](docs/DOCUMENTACAO.md)
- [Explicação técnica do grafo, do Min-Heap e do Dijkstra](docs/ESTRUTURA.md)

## Como executar

Pré-requisito: [Go](https://go.dev/dl/) 1.22 ou superior.

```bash
git clone https://github.com/JoaoPaulo2205/trabalho-final-ed2.git
cd trabalho-final-ed2
go run ./cmd/app
```

Acesse **http://localhost:8080** no navegador.

O mapa de Rio Verde (`data/mapa.osm`) já está no repositório, então o sistema funciona sem internet, desenhando o mapa em modo offline. Para usar o Google Maps como fundo, informe uma chave da Maps JavaScript API:

```bash
GOOGLE_MAPS_API_KEY=sua-chave go run ./cmd/app
```

Para carregar outro recorte do OpenStreetMap, use `OSM_MAP_PATH=caminho/do/mapa.osm`.

## Como testar

```bash
go test ./...
```

## Contribuição

O padrão de branches, commits e regras técnicas do projeto está no [AGENTS.md](AGENTS.md).
