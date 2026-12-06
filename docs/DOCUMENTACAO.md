# Documentação — Roteirização Urbana com Interdições

**Disciplina:** Estrutura de Dados 2 — Engenharia de Software (5º Período), Campus Rio Verde
**Estrutura de dados:** Grafo Ponderado — Caminhos Mínimos (Dijkstra)

**Integrantes:**

- Carlos Henrique Felix de Sousa
- Henrique Antunes da Silva
- João Paulo Gomes de Oliveira Sousa

## 1. Visão geral

O sistema calcula a menor rota entre dois pontos do centro de Rio Verde (GO) usando dados reais do OpenStreetMap. As ruas viram um grafo ponderado e direcionado: cada cruzamento é um vértice, cada trecho de rua é uma aresta e o peso é a distância em metros. O usuário escolhe origem e destino clicando no mapa, pode interditar e liberar trechos de via em tempo real, e o algoritmo de Dijkstra recalcula o caminho na hora, inclusive avisando quando o destino fica inalcançável.

O grafo, a fila de prioridade (Min-Heap) e o Dijkstra foram implementados manualmente pela equipe, sem bibliotecas externas. A explicação técnica da implementação está em [ESTRUTURA.md](ESTRUTURA.md).

## 2. Requisitos Funcionais (RF)

| Código | Requisito | Descrição |
| :--- | :--- | :--- |
| RF01 | Carregar o mapa viário | Ao iniciar, o sistema lê o recorte do OpenStreetMap em `data/mapa.osm` (ou o arquivo indicado em `OSM_MAP_PATH`) e monta o grafo apenas com as vias trafegáveis (tag `highway`). |
| RF02 | Respeitar o sentido das ruas | Ruas de mão dupla geram uma aresta em cada sentido; ruas de mão única (`oneway=yes` ou `oneway=-1`) geram aresta apenas no sentido permitido. |
| RF03 | Calcular o peso dos trechos | O peso de cada aresta é a distância real em metros entre os dois pontos, calculada pela fórmula de Haversine. |
| RF04 | Exibir o mapa | O sistema exibe todas as vias e cruzamentos carregados, sobre o Google Maps (com chave de API) ou em modo offline desenhado em Canvas. |
| RF05 | Selecionar a origem | O usuário clica no mapa e o sistema seleciona o cruzamento mais próximo do clique como origem (A), mostrando seu identificador e as ruas que se cruzam nele. |
| RF06 | Selecionar o destino | Um segundo clique seleciona o destino (B) da mesma forma e dispara o cálculo da rota. |
| RF07 | Calcular a menor rota | O sistema calcula o menor caminho de A até B com o algoritmo de Dijkstra, considerando apenas trechos não interditados. |
| RF08 | Exibir a rota reconstruída | A rota é desenhada no mapa e o painel mostra a distância total (em metros ou km), o número de vértices do caminho e a sequência de ruas percorridas, agrupando trechos seguidos da mesma rua. |
| RF09 | Interditar um trecho | O usuário clica na placa ⛔ de um trecho da rota (no mapa ou na lista de ruas) para interditá-lo. O trecho passa a ser ignorado pelo Dijkstra. |
| RF10 | Recalcular automaticamente | Ao interditar ou liberar um trecho com origem e destino selecionados, a rota é recalculada na hora. Ao interditar, a rota anterior fica em cinza no mapa e o painel mostra a diferença de distância (ex.: `+893 m vs. anterior`). |
| RF11 | Listar e liberar interdições | O painel "Vias Interditadas" lista os trechos bloqueados, cada um com o botão "Liberar", que remove a interdição. |
| RF12 | Informar destino inalcançável | Se não existir caminho entre A e B (por interdições ou pelo sentido das ruas), o sistema mostra a mensagem "destino inalcançável com as interdições atuais", sem encerrar. |
| RF13 | Mostrar o estado do grafo | O rodapé mostra o total de vértices, de arestas e de arestas interditadas, atualizado após cada ação. |
| RF14 | Limpar a seleção | O botão "Limpar Seleção" remove origem, destino e rota da tela. |
| RF15 | Navegar no mapa offline | No modo offline, o usuário pode aproximar e afastar com a roda do mouse, arrastar o mapa e ver o nome das ruas ao passar o mouse sobre um cruzamento. |

## 3. Requisitos Não Funcionais (RNF)

| Código | Categoria | Descrição |
| :--- | :--- | :--- |
| RNF01 | Linguagem e tecnologia | Backend em Go 1.22 ou superior, usando apenas a biblioteca padrão (`net/http`, `encoding/xml`, `embed`). Interface web em HTML, CSS e JavaScript, servida pelo próprio executável. |
| RNF02 | Implementação autoral | Lista de adjacência, Min-Heap e Dijkstra implementados pela equipe. O `go.mod` não tem dependências externas e não são usadas funções prontas de caminho mínimo. O Google Maps é usado apenas como mapa de fundo; nenhuma API de rotas do Google é chamada. |
| RNF03 | Complexidade | Dijkstra com Min-Heap em O((V + E) log V) de tempo e O(V + E) de memória. Inserção e remoção no heap em O(log n). Interditar ou liberar um trecho em O(grau de saída do vértice), sem reconstruir o grafo. |
| RNF04 | Desempenho | Com o mapa atual (1.143 vértices e 1.894 arestas), o grafo é montado em cerca de 7 ms e cada rota é calculada em cerca de 0,15 ms. |
| RNF05 | Tratamento de erros | Nenhuma operação encerra o programa por referência nula, grafo vazio, vértice ou aresta inexistente, peso menor ou igual a zero, aresta duplicada ou destino inalcançável. Todos os casos devolvem uma mensagem de erro em português. |
| RNF06 | Funcionamento offline | O mapa fica no repositório (`data/mapa.osm`). Sem internet ou sem chave do Google Maps, a interface desenha o mapa em Canvas e todas as funções continuam disponíveis. |
| RNF07 | Portabilidade | Roda em Linux, Windows e macOS com o mesmo comando (`go run ./cmd/app`), em qualquer navegador moderno. |
| RNF08 | Usabilidade | Interface em português, operada só com cliques: marcadores coloridos para origem (verde) e destino (vermelho), rota em azul, trechos interditados em vermelho, e mensagens claras de confirmação e de erro. |
| RNF09 | Concorrência | O serviço de rotas protege o grafo com `sync.RWMutex`, permitindo várias requisições simultâneas da interface com segurança. |
| RNF10 | Segurança da chave | A chave do Google Maps é lida da variável de ambiente `GOOGLE_MAPS_API_KEY` e nunca fica no código. Arquivos `.env` são ignorados pelo Git. |
| RNF11 | Qualidade | Testes automatizados para o grafo, o Dijkstra, o parser OSM e o serviço de rotas, executados com `go test ./...`. Código organizado em módulos: `internal/graph`, `internal/osm`, `internal/router` e `internal/ui`. |

## 4. Manual do Usuário

### 4.1 Instalação

1. Instale o Go 1.22 ou superior: https://go.dev/dl/
   Para conferir: `go version`.
2. Baixe o projeto:

   ```bash
   git clone https://github.com/JoaoPaulo2205/trabalho-final-ed2.git
   cd trabalho-final-ed2
   ```

### 4.2 Execução

Na pasta do projeto:

```bash
go run ./cmd/app
```

O terminal mostra `Servidor rodando em http://localhost:8080`. Abra **http://localhost:8080** no navegador.

Opções:

| Variável | Para que serve | Exemplo |
| :--- | :--- | :--- |
| `GOOGLE_MAPS_API_KEY` | Usa o Google Maps como fundo do mapa. Sem ela, o sistema abre em modo offline. | `GOOGLE_MAPS_API_KEY=sua-chave go run ./cmd/app` |
| `OSM_MAP_PATH` | Carrega outro recorte do OpenStreetMap. | `OSM_MAP_PATH=data/outro.osm go run ./cmd/app` |

Para encerrar, pressione `Ctrl + C` no terminal.

### 4.3 A tela

![Tela inicial](img/01-inicial.png)

- **Selo no topo:** indica se o mapa está no Google Maps ou em modo offline.
- **Seleção de Pontos:** mostra a origem (A) e o destino (B) escolhidos e o botão "Limpar Seleção".
- **Menor Caminho:** aparece depois de calcular uma rota, com distância total, número de vértices e lista de ruas.
- **Vias Interditadas:** lista os trechos bloqueados, cada um com o botão "Liberar".
- **Rodapé:** estado do grafo — vértices, arestas e arestas bloqueadas.
- **Mapa:** à direita, com todas as vias carregadas. No modo offline, use a roda do mouse para aproximar ou afastar e arraste para mover. Passar o mouse sobre um cruzamento mostra o nome das ruas.

### 4.4 Calcular uma rota

1. Clique perto de um cruzamento no mapa. Ele vira a **origem (A)**, marcada em verde.
2. Clique em outro ponto. Ele vira o **destino (B)**, marcado em vermelho, e a rota é calculada.
3. A rota aparece em azul no mapa, e o painel "Menor Caminho" mostra a distância, o número de vértices e as ruas na ordem do trajeto.

Exemplo: de **Rua 30 x Rua Major Rocha** até **Rua Geraldo Luiz Ribeiro x Rua Senador Martins Borges**, a rota tem **1,63 km** e passa por 29 vértices.

![Rota calculada](img/02-rota.png)

Um novo clique depois de ter A e B começa uma nova seleção a partir da origem.

### 4.5 Interditar uma via

1. Com uma rota na tela, clique na placa **⛔** de um trecho — no mapa ou ao lado do nome da rua no painel.
2. O trecho fica vermelho, aparece em "Vias Interditadas" e o rodapé soma uma via bloqueada.
3. A rota é recalculada na hora, desviando do trecho. A rota anterior fica em cinza no mapa e o painel mostra quanto a distância aumentou.

No exemplo, interditar um trecho da Rua Honorina Campos de Leão faz a rota passar para **2,53 km** (**+893 m**), com 52 vértices.

![Via interditada e desvio](img/03-interdicao.png)

### 4.6 Liberar uma via

1. No painel "Vias Interditadas", clique em **Liberar** ao lado do trecho.
2. A interdição é removida e a rota volta a ser calculada. No exemplo, ela volta a **1,63 km**.

![Via liberada](img/04-liberada.png)

### 4.7 Destino inalcançável

Se todas as saídas da origem estiverem interditadas, ou se as ruas de mão única impedirem a chegada ao destino, o sistema mostra a mensagem **"destino inalcançável com as interdições atuais"** em vermelho. O programa continua funcionando: libere uma via ou escolha outros pontos.

Exemplo: origem em um ponto da Avenida Presidente Vargas que tem uma única saída; interditando essa saída, não há caminho até o destino.

![Destino inalcançável](img/05-inalcancavel.png)

### 4.8 Limpar a seleção

Clique em **Limpar Seleção** para remover origem, destino e rota. As interdições continuam ativas até serem liberadas.

### 4.9 Executar os testes

```bash
go test ./...
```

Todos os pacotes devem aparecer com `ok`. O que cada grupo de testes verifica está na seção 9 de [ESTRUTURA.md](ESTRUTURA.md).

### 4.10 Problemas comuns

| Problema | Solução |
| :--- | :--- |
| `go: command not found` | O Go não está instalado ou não está no `PATH`. Instale pelo link da seção 4.1 e abra um novo terminal. |
| `bind: address already in use` | Outro programa usa a porta 8080. Feche-o e rode de novo. |
| Erro ao abrir `data/mapa.osm` | Rode o comando a partir da pasta raiz do projeto, ou informe o caminho em `OSM_MAP_PATH`. |
| O mapa aparece em modo offline | Comportamento esperado sem `GOOGLE_MAPS_API_KEY` ou sem internet. Todas as funções continuam disponíveis. |
| O clique escolheu outro cruzamento | O sistema sempre usa o cruzamento mais próximo do clique. Aproxime o mapa com a roda do mouse para clicar com mais precisão. |
