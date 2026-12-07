# Roteiro — Foco, o painel de estudos (Go + React)

**Foco** é o sistema que você vai usar todo dia para estudar: missões do dia, sessões de estudo, sequência
de dias, placar semanal, progresso dos cursos e conceitos importados do LearnHarness. Ele começa como um
programa de terminal e termina como microsserviços publicados na internet, abertos pelo celular.

**Use desde cedo:** a partir da Fase 1 você registra seus estudos de verdade nele (arquivo JSON); na Fase 4,
pelo navegador; na Fase 11, pelo celular. Cada bug que você achar usando é uma tarefa real.

12 fases, cerca de 30 semanas a 10 h por semana. Cada fase tem: o que estudar, um exercício isolado,
a tarefa no projeto e o critério de pronto. Só avance quando o critério de pronto for cumprido.

Stack: Go · React + TypeScript (Vite) · PostgreSQL + sqlc · RabbitMQ · Docker / Compose / Kubernetes (kind) ·
slog, Prometheus, Grafana, OpenTelemetry + Jaeger · GitHub Actions.

## O domínio (as "coisas" do sistema)

- **Sessão de estudo:** data, minutos, fonte (Udemy, YouTube, LearnHarness, Claude, projeto), tema e uma nota.
- **Missão:** diária, semanal ou mensal (as do `PLANO.md`), com estado.
- **Curso:** nome, plataforma, seções e porcentagem concluída.
- **Conceito:** o que você aprendeu (importado do grafo do LearnHarness).
- **Prova:** resultado de um "me testa" (data, tema, acertos).
- **Placar:** calculado a partir do resto: horas, dias, sequência, missões cumpridas.

## Método para resolver qualquer problema

1. Entender: reescreva com suas palavras. Entrada, saída, 2 exemplos concretos.
2. Quebrar: partes que caibam numa função cada.
3. Pseudocódigo: os passos em português, como comentários.
4. Codar: um comentário vira código por vez, rodando a cada parte.
5. Testar: os exemplos do passo 1 e um caso estranho (vazio, negativo, repetido).
6. Melhorar: só agora organize nomes e estrutura.

---

## Fase 0 — Reaquecimento (semanas 1–2)

- **Estudar:** terminal (cd, ls, mkdir, pipes); Git (init, add, commit, branch, merge, .gitignore); Go básico:
  variáveis, tipos, if/for/switch, funções com múltiplos retornos, slices, maps, structs, erros (`if err != nil`), go mod.
- **Exercício:** FizzBuzz; contar palavras de um texto com map; calculadora de troco.
- **No projeto:** CLI `foco` com dados em memória: registrar uma sessão de estudo (minutos, fonte, tema),
  listar as sessões, mostrar o total de minutos por fonte e as 3 missões do dia (assistir, fixar, registrar)
  com a opção de marcar como feita.
- **Pronto quando:** `go run .` mostra um menu, você registra 3 sessões de fontes diferentes e o total por fonte
  sai certo; repositório no GitHub com commits pequenos.

## Fase 1 — Go de verdade (semanas 3–4)

- **Estudar:** métodos e ponteiros (quando usar `*`); interfaces; pacotes e organização (`cmd/`, `internal/`);
  testes com `testing` e table-driven tests; JSON com `encoding/json`; constantes com `iota`; o pacote `time`.
- **Exercício:** interface `Forma` com `Area()` para círculo e retângulo, com testes.
- **No projeto:** fonte e tipo de missão com `iota`; estados da missão (aberta → em andamento → concluída,
  ou adiada); interface `Repositorio` com versão em memória e em arquivo JSON; funções puras e testadas
  para a **sequência de dias** e o **placar da semana**.
- **Pronto quando:** transição inválida retorna erro; `go test ./...` passa; trocar memória por arquivo muda
  uma linha; **você passa a registrar seus estudos reais no `foco` todos os dias.**

## Fase 2 — HTTP e API REST (semanas 5–6)

- **Estudar:** como o HTTP funciona (request, response, métodos, headers, status codes); design de rotas REST;
  `net/http` e o roteador chi; middlewares (log, recover); validação de entrada; testes com `httptest`.
- **Exercício:** API de tarefas com 3 rotas.
- **No projeto:** a CLI vira API: `GET/POST /sessoes`, `GET /placar?semana=`, `GET/POST /missoes`,
  `PATCH /missoes/{id}/status`, `GET/POST /cursos`, `PATCH /cursos/{id}/progresso`, com erros num formato padrão.
  A CLI passa a chamar a API.
- **Pronto quando:** todas as rotas testadas com curl e `httptest`; status corretos (201, 400, 404, 409 ao
  concluir uma missão já concluída).

## Fase 3 — Banco de dados (semanas 7–9)

- **Estudar:** revisão de SQL (JOIN, GROUP BY, subqueries, funções de data); modelagem (chaves, 1:N, N:N) e
  normalização; PostgreSQL rodando com `docker run`; migrations (golang-migrate); pgx + sqlc; transações e ACID;
  índices e EXPLAIN; pool de conexões.
- **Exercício:** modelar uma biblioteca (livros, autores, empréstimos) e escrever 5 consultas.
- **No projeto:** tabelas de sessões, missões, cursos, conceitos e provas; repositório Postgres com a mesma
  interface da Fase 1; **importar o grafo do LearnHarness** (`nodes.jsonl`) numa transação, sem duplicar;
  relatório de horas por fonte e por semana com `GROUP BY`. Migrar os dados do arquivo JSON para o banco.
- **Pronto quando:** reiniciar a API não perde dados; uma linha inválida na importação desfaz tudo (rollback);
  importar duas vezes não duplica conceitos; a busca de sessões por período usa índice, confirmado no EXPLAIN.

## Fase 4 — Front-end (semanas 10–12)

- **Estudar:** HTML semântico; CSS (flexbox, grid) pensando no celular; JavaScript moderno (async/await, fetch,
  módulos); TypeScript (tipos, interfaces); React (componentes, props, estado, efeitos, hooks); React Router;
  formulários; CORS e por que ele existe.
- **Exercício:** lista de compras em React com TypeScript.
- **No projeto:** tela **Hoje** (os 3 checks e um cronômetro que vira sessão ao parar), tela **Semana**
  (placar e gráfico de horas por dia), tela **Cursos** (barras de progresso) e tela **Conceitos** (busca).
- **Pronto quando:** você registra uma sessão pelo navegador e o placar muda na hora; funciona bem na largura
  de um celular; erros da API viram mensagens amigáveis.

## Fase 5 — Autenticação e segurança (semanas 13–14)

- **Estudar:** autenticação vs autorização; hash de senha com bcrypt; sessão vs JWT e refresh token;
  papéis (RBAC); OWASP Top 10 (SQL injection, XSS, CSRF); segredos em variáveis de ambiente.
- **Exercício:** login com bcrypt e JWT num projeto isolado.
- **No projeto:** cadastro e login; papel **aluno** (vê e edita só os próprios dados) e papel **mentor**
  (vê o placar de quem o convidou, sem editar); middleware de autenticação.
- **Pronto quando:** rota protegida sem token dá 401; aluno A lendo as sessões do aluno B dá 403;
  mentor convidado consegue ler e não consegue editar; nenhum segredo no código.

## Fase 6 — Containers (semanas 15–16)

- **Estudar:** container vs máquina virtual; imagem e camadas; Dockerfile e multi-stage build; Docker Compose;
  volumes, redes e healthcheck; app 12-factor (configuração por ambiente).
- **Exercício:** colocar a API de tarefas da Fase 2 num container.
- **No projeto:** Dockerfile da API (imagem final abaixo de 30 MB) e do front (build + nginx);
  `docker-compose.yml` com api, web e postgres; migrations rodando na subida; backup do banco com um comando.
- **Pronto quando:** `docker compose up` numa máquina limpa sobe tudo funcionando, com os seus dados restaurados
  do backup.

## Fase 7 — Mensageria (semanas 17–19)

- **Estudar:** síncrono vs assíncrono; por que filas existem (desacoplar, absorver picos, tolerar falhas);
  RabbitMQ (exchange, queue, binding, routing key); ack e nack; retry com backoff; dead letter queue;
  entrega "pelo menos uma vez" e idempotência; evento vs comando; tarefas agendadas; SSE para tempo real.
- **Exercício:** produtor e consumidor em Go trocando mensagens por uma fila.
- **No projeto:** registrar sessão publica `sessao.registrada`; concluir missão publica `missao.concluida`;
  um worker de **métricas** recalcula placar e sequência; um agendador às 20h publica `lembrete.devido` se a
  missão do dia não foi feita; um worker de **notificações** manda a mensagem no Telegram; a tela Hoje
  atualiza sozinha via SSE.
- **Pronto quando:** você desliga o worker, registra sessões, religa e nada se perde; mensagem que falha 3 vezes
  vai para a DLQ; processar a mesma mensagem 2 vezes **não soma as horas em dobro**; o lembrete chega no seu
  celular.

## Fase 8 — Microsserviços (semanas 20–23)

- **Estudar:** monólito vs microsserviços (custos reais e quando NÃO usar); bounded contexts (DDD básico);
  um banco por serviço; REST e gRPC vs eventos; API Gateway; consistência eventual; Saga por coreografia;
  Outbox pattern; modelo de leitura separado (CQRS básico); versionamento de contratos.
- **Exercício:** dois serviços pequenos conversando por gRPC.
- **No projeto:** separar em `estudos` (sessões e missões), `catalogo` (cursos e conceitos), `metricas`
  (placar e sequência, montados a partir dos eventos) e `notificacoes`, com um gateway na frente.
  O **fechamento da semana** vira uma Saga: estudos pede o fechamento → métricas calcula e congela o placar
  → notificações envia o resumo; se métricas falhar, a semana volta a ficar aberta. Outbox no serviço de estudos.
- **Pronto quando:** derrubar notificações não impede registrar sessões; com métricas fora do ar, a semana fica
  pendente e fecha sozinha quando ele volta; cada serviço tem o seu banco.

## Fase 9 — Testes e performance (semanas 24–25)

- **Estudar:** pirâmide de testes; testes de integração com testcontainers-go; testes de contrato;
  cache com Redis (cache-aside, TTL, invalidação); rate limiting; teste de carga com k6; profiling com pprof.
- **Exercício:** medir uma rota com k6 antes e depois de um cache.
- **No projeto:** placar em cache no Redis, invalidado por `sessao.registrada`; rate limit no gateway;
  teste de integração do fluxo "registrar sessão → placar atualizado"; relatório de carga.
- **Pronto quando:** o ganho do cache está medido em números; o fluxo completo roda em teste automático
  com banco e fila reais.

## Fase 10 — Observabilidade e CI/CD (semanas 26–27)

- **Estudar:** logs, métricas e traces; logs estruturados com slog e correlation ID; Prometheus e Grafana
  (métricas RED: taxa, erros, duração); métricas de negócio; OpenTelemetry e Jaeger (tracing distribuído);
  alertas; GitHub Actions (lint, testes, build de imagem).
- **Exercício:** um contador numa API simples, visto no Prometheus.
- **No projeto:** todos os serviços com logs JSON, métricas e traces; um dashboard no Grafana com a saúde do
  sistema **e** os seus números de estudo (sessões por dia, horas por fonte); pipeline com lint, testes e build
  a cada push.
- **Pronto quando:** você segue uma sessão pelo trace, do gateway até a notificação; um PR com teste quebrado
  fica vermelho.

## Fase 11 — Kubernetes e deploy (semanas 28–30)

- **Estudar:** por que orquestrar; Pods, Deployments, Services, ConfigMaps, Secrets, Ingress; probes;
  escala horizontal; kind para rodar local; deploy numa VPS ou na nuvem; HTTPS.
- **Exercício:** subir um nginx no kind e escalar para 3 réplicas.
- **No projeto:** manifests (ou Helm) de todos os serviços rodando no kind; uma versão publicada na internet
  com HTTPS (VPS com Docker Compose já vale), que você usa pelo celular no dia a dia.
- **Pronto quando:** o Foco abre por uma URL no celular; o serviço de métricas escala para 3 réplicas sem parar
  o sistema.

---

## Arquitetura final

```
          Front-end (React + TS, no celular)
                    │ HTTPS
               API Gateway  (login, rate limit, roteamento)
        ┌───────────┼──────────────┐
     Estudos      Catálogo      Métricas            Notificações
  Postgres+outbox  Postgres   Postgres+Redis        → Telegram
        └───────────┴──── RabbitMQ (eventos) ──────────┘
```

O front fala só com o gateway; estudos, catálogo e métricas respondem por HTTP, e notificações só conversa
por eventos na fila. Cada serviço tem o próprio banco.
