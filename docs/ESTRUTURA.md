# Estrutura de Dados — Grafo Ponderado e Dijkstra

Este documento explica como a estrutura de dados central do projeto foi implementada e como ela resolve o problema de roteirização urbana com interdições. Ele complementa a documentação de requisitos e o manual do usuário (`docs/DOCUMENTACAO.md`).

## 1. Problema modelado

Calcular a menor rota entre dois pontos do centro de Rio Verde (GO), respeitando o sentido das ruas, e permitir **interditar e liberar trechos de via em tempo real**, recalculando o caminho na hora.

O mapa é um recorte real do OpenStreetMap guardado em `data/mapa.osm`, então o sistema funciona **totalmente offline**.

| Elemento do mundo real | Elemento do grafo |
| :--- | :--- |
| Cruzamento ou ponto de uma rua | Vértice (`graph.Vertex`) |
| Trecho de rua entre dois pontos | Aresta direcionada (`graph.Edge`) |
| Comprimento do trecho em metros | Peso da aresta |
| Rua de mão única | Uma única aresta no sentido permitido |
| Rua de mão dupla | Duas arestas, uma em cada sentido |
| Via interditada | Aresta com `Blocked = true` |

Com o recorte atual, o grafo tem **1.143 vértices e 1.894 arestas**.

## 2. Organização do código

```text
data/mapa.osm             Recorte offline do OpenStreetMap
internal/osm              Leitura do XML OSM e distância Haversine
internal/graph            Grafo, Min-Heap e Dijkstra (estrutura de dados)
internal/router           Monta o grafo a partir do mapa e expõe as operações
internal/ui               Servidor HTTP e interface web
cmd/app                   Ponto de entrada da aplicação
```

Fluxo de dados:

```text
data/mapa.osm → osm.Parse → router.BuildRoadNetwork → graph.Graph → RouterService → interface
```

Nenhuma biblioteca externa de grafos ou de caminho mínimo é usada: o `go.mod` não tem dependências. O Google Maps, quando disponível, é usado apenas como mapa de fundo; a rota desenhada vem sempre do nosso Dijkstra.

## 3. Grafo com lista de adjacência (`internal/graph/graph.go`)

```go
type Graph struct {
    Vertices map[int64]Vertex
    Adj      map[int64][]*Edge
}

type Edge struct {
    To         int64
    Weight     float64
    StreetName string
    Blocked    bool
}
```

- `Vertices` guarda os dados de cada vértice (ID do OSM, latitude, longitude e nome das ruas que passam por ele).
- `Adj` é a **lista de adjacência explícita**: para cada vértice, a lista das arestas que saem dele.
- As arestas são guardadas por **ponteiro** (`*Edge`). Assim, interditar uma via só muda `Blocked` na própria aresta, sem recriar a lista.

| Operação | O que valida | Complexidade |
| :--- | :--- | :--- |
| `AddVertex(v)` | grafo nulo, ID duplicado | O(1) |
| `AddEdge(from, to, peso, rua)` | peso `<= 0`, `NaN` ou infinito; vértices inexistentes; aresta duplicada | O(grau de saída) |
| `RemoveEdge(from, to)` | vértices e aresta inexistentes | O(grau de saída) |
| `RemoveVertex(id)` | vértice inexistente; remove também as arestas que chegavam nele | O(V + E) |
| `BlockEdge` / `UnblockEdge` | vértices e aresta inexistentes | O(grau de saída) |

Toda operação inválida devolve `error`; nenhuma gera `panic`, inclusive em um grafo criado sem `NewGraph()`.

## 4. Fila de prioridade Min-Heap (`internal/graph/heap.go`)

A fila de prioridade foi implementada à mão como um **heap binário mínimo** guardado em um vetor. Para o item na posição `i`:

- pai: `(i - 1) / 2`
- filho esquerdo: `2i + 1`
- filho direito: `2i + 2`

| Método | Funcionamento | Complexidade |
| :--- | :--- | :--- |
| `Push(item)` | insere no fim do vetor e sobe (`heapifyUp`) trocando com o pai enquanto for menor | O(log n) |
| `Pop()` | retira a raiz (menor distância), move o último item para a raiz e desce (`heapifyDown`) trocando com o menor filho | O(log n) |
| `Len()` | tamanho do vetor | O(1) |

`Pop` em um heap vazio devolve `false` em vez de falhar.

## 5. Algoritmo de Dijkstra (`internal/graph/dijkstra.go`)

`ShortestPath(origem, destino)`:

1. Valida o grafo e a existência da origem e do destino. Se origem e destino forem iguais, devolve a rota trivial de custo zero.
2. Inicializa `dist[v] = ∞` para todos os vértices e `dist[origem] = 0`, e coloca a origem no heap.
3. Enquanto o heap não estiver vazio:
   - retira o vértice `u` de menor distância;
   - se `u` já foi visitado, ignora (a mesma posição pode ter entrado mais de uma vez no heap com distâncias antigas);
   - marca `u` como visitado e **para assim que `u` é o destino**, porque a distância dele já é definitiva;
   - **relaxamento:** para cada aresta `u → v` **não bloqueada**, se `dist[u] + peso < dist[v]`, atualiza `dist[v]`, guarda `prev[v] = u` e o nome da rua, e insere `v` no heap.
4. Se `dist[destino]` continuar infinita, devolve o erro de **destino inalcançável**.
5. **Reconstrução da rota:** parte do destino e segue `prev` até a origem, depois inverte, obtendo a sequência de vértices, as ruas de cada trecho e a distância total acumulada.

As arestas bloqueadas são simplesmente ignoradas no relaxamento. Por isso, interditar ou liberar uma via não exige reconstruir o grafo: a próxima consulta já considera o novo estado.

**Complexidade:** cada aresta pode inserir um item no heap, e cada inserção ou remoção custa O(log V), totalizando **O((V + E) log V)**. A memória extra é O(V + E).

## 6. Construção do grafo a partir do mapa (`internal/router`)

`BuildRoadNetwork` percorre cada via com a tag `highway` e liga os pontos consecutivos dela:

- **Peso:** distância real em metros pela fórmula de Haversine (raio da Terra de 6.371.000 m).
- **Mão dupla:** cria `u → v` e `v → u`.
- **`oneway=yes`:** cria só `u → v`. **`oneway=-1`:** cria só `v → u`.
- **Auto-laço** (mesmo ponto repetido): ignorado.
- **Pontos distintos na mesma coordenada:** recebem peso mínimo de 0,1 m, porque o grafo não aceita peso zero e o trecho precisa continuar conectado.
- **Trecho repetido em duas vias:** fica apenas o de menor peso, evitando aresta duplicada.
- **Nome do vértice:** as ruas que passam por ele, por exemplo `Rua 30 x Rua Major Rocha`.

O `RouterService` adiciona todos os vértices antes das arestas e expõe para a interface:

| Método | Uso |
| :--- | :--- |
| `LoadFromOSM(caminho)` | carrega o mapa e monta o grafo |
| `FindRoute(origem, destino)` | menor rota com ruas e distância |
| `FindNearestVertex(lat, lon)` | vértice mais próximo de um clique no mapa |
| `SearchVerticesByStreet(texto)` | busca por nome de rua, sem diferenciar maiúsculas |
| `BlockStreet` / `UnblockStreet` | interdita ou libera um sentido do trecho |
| `Stats()` | total de vértices, arestas e arestas interditadas |

O serviço usa um `sync.RWMutex`, permitindo várias consultas simultâneas da interface com segurança.

## 7. Exemplo real com interdição

Rota no mapa de Rio Verde entre:

- **A:** `Rua 30 x Rua Major Rocha` (-17.807506, -50.926652)
- **B:** `Rua Geraldo Luiz Ribeiro x Rua Senador Martins Borges` (-17.802963, -50.933779)

| Situação | Distância | Vértices no caminho | Ruas percorridas |
| :--- | ---: | ---: | :--- |
| Rota normal | **1.632,9 m** | 29 | Rua Major Rocha → Rua 26 → Rua 34 → Rua 25 → Rua Honorina Campos de Leão → Rua Coronel Vaiano → Rua São Sebastião → Rua Paulo Finholdt → Rua Senador Martins Borges |
| Trecho da Rua Honorina Campos de Leão interditado | **2.526,1 m** (+893,2 m) | 52 | Rua Major Rocha → Rua 27 → Rua Honorina Campos de Leão → Rua 26 → Rua Ana Mota → Alameda Eurico Veloso do Carmo → Rua Nizo Jaime de Gusmão → Alameda Eurico Veloso do Carmo → (via sem nome) → Rua Coronel Vaiano → Rua São Sebastião → Rua Paulo Finholdt → Rua Senador Martins Borges |
| Trecho liberado | **1.632,9 m** | 29 | volta à rota normal |

Capturas da interface (modo offline, sem chave do Google Maps):

| Rota normal | Trecho interditado | Trecho liberado |
| :---: | :---: | :---: |
| ![Rota normal](img/02-rota.png) | ![Trecho interditado](img/03-interdicao.png) | ![Trecho liberado](img/04-liberada.png) |

**Destino inalcançável:** partindo de um ponto da Avenida Presidente Vargas (-17.798094, -50.938382) que tem uma única saída, interditar essa saída faz o Dijkstra esgotar o heap sem alcançar o destino, e o sistema responde com a mensagem "destino inalcançável com as interdições atuais", sem encerrar.

![Destino inalcançável](img/05-inalcancavel.png)

## 8. Desempenho medido

Medições no mapa de `data/mapa.osm` (1.143 vértices, 1.894 arestas):

| Operação | Tempo |
| :--- | ---: |
| Ler o XML e montar o grafo completo | ~7 ms |
| Calcular uma rota (média de 2.000 consultas) | ~0,15 ms |

## 9. Testes automatizados

```bash
go test ./...
```

| Pacote | O que é verificado |
| :--- | :--- |
| `internal/graph` | pesos inválidos (zero, negativo, `NaN`, infinito); grafo nulo, vazio ou sem `NewGraph()`; vértice e aresta duplicados ou inexistentes; menor caminho com vários saltos; desvio ao bloquear e retorno ao liberar; destino inalcançável; remoção de vértices e arestas; benchmark do Dijkstra |
| `internal/osm` | Haversine com distâncias conhecidas e simetria; leitura de nós, vias, nomes e sentido; XML inválido, arquivo inexistente e mapa sem vias; leitura do mapa real |
| `internal/router` | mão única, mão dupla e `oneway=-1`; auto-laços e pontos sobrepostos; nomes dos cruzamentos; busca por rua e ponto mais próximo; rota contra a mão única inalcançável; interdição alterando a rota no mapa real; serviço nulo ou sem mapa sem `panic` |
