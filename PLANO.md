# Plano de estudos — missões e métricas

O `ROTEIRO.md` diz **o que** estudar no projeto Foco (as 12 fases). Este plano diz **como** estudar:
rotina, missões, metas e métricas. O `PROGRESSO.md` registra **onde você está** e o placar.

**Objetivo:** sair como um dev que sabe fazer o que se faz num time de verdade: código Go e TypeScript,
banco, API, front, filas, containers, arquitetura, testes, observabilidade, CI/CD e deploy.
E saber trabalhar como time: issues, branches, PRs, code review e decisões documentadas.

**Carga:** cerca de 10 h por semana. Ajuste aqui se mudar.

---

## 1. Papel de cada fonte

Cada fonte tem um trabalho. Não use duas para a mesma coisa no mesmo dia.

| Fonte | Papel | Quando |
| --- | --- | --- |
| **Udemy** | Sequência organizada da linguagem ou ferramenta da fase | Seg, Ter, Qui |
| **YouTube** | Visão geral, arquitetura, como empresas fazem, palestras | Qua, Sex |
| **LearnHarness** | Entender o porquê: palpites, quizzes, grafo de conceitos | Logo depois do vídeo |
| **Claude Code (aqui)** | Exercícios com teste, tarefa no projeto, revisão de código, "me testa", placar | Prática e fim de semana |

**Regra de ouro:** pelo menos **metade do tempo da semana é escrevendo código**. Vídeo sem código não conta como aprendido.

### Cursos da Udemy por mês

Um curso principal por vez. Assista **só as seções do tema da fase atual**, sem a obrigação de terminar o curso.

| Mês | Curso | Seções / uso |
| --- | --- | --- |
| 1 | Git e GitHub em 1 Hora (Escola de Devs) | Terminar os 10% que faltam |
| 1–3 | Aprenda Golang do Zero (Otávio Gallego) | Fundamentos e API. Pule a parte de front em Go (o front do Foco é React) |
| 4 | Curso de React com TypeScript da Hora de Codar (Matheus Battisti) | Confirmar o nome e se está no plano |
| 5 e 9 | Docker para Desenvolvedores (com Docker Swarm e Kubernetes), de Matheus Battisti | Docker no mês 5; Kubernetes no mês 9 |
| 5 | Linux Completo + Servidores (já em 22%) | Só processos, permissões e rede |
| 6 | RabbitMQ na Prática (Valdir Cezar) | Conceitos de filas; o código você faz em Go |
| 6–9 | Working with Microservices in Go, de Trevor Sawler (em inglês) | RabbitMQ, gRPC, Docker e Kubernetes em Go |
| 8 | Golang Avançado (Otávio Gallego) | Só a parte de desempenho (Fase 9) |
| 10+ | Cursos de Java/Spring que já estão na sua lista | Só se escolher Java como 2ª linguagem |

SQL/PostgreSQL (mês 3): ainda sem curso escolhido. Buscar quando chegar lá.

YouTube que vale seguir (escolha 2 ou 3, não todos):
- Português: **Full Cycle** (arquitetura e microsserviços), **Aprenda Go** (Ellen Körbes), **Fabio Akita** (carreira e fundamentos).
- Inglês: **ByteByteGo** (system design), **TechWorld with Nana** (Docker, Kubernetes, DevOps), **Fireship** (visões rápidas).

---

## 2. Semana tipo

| Dia | Assistir (20–30 min) | Fixar (20–30 min) |
| --- | --- | --- |
| Seg | Udemy: aula do tema da semana | LearnHarness: palpites e quiz do tema |
| Ter | Udemy: próxima aula | Exercício aqui, em `exercicios/faseN/` |
| Qua | YouTube: tema da trilha transversal do mês | Explicar em 5 linhas em `notas/` (técnica Feynman) |
| Qui | Udemy: próxima aula | Exercício ou subtarefa do projeto aqui |
| Sex | YouTube: palestra ou case real | "me testa" (5 perguntas) |
| **Sáb** | **Sem vídeo** | **Dia de projeto (2–3 h):** tarefa do Foco, commits e PR |
| Dom | Sem vídeo | Opcional (30–60 min): retro da semana, placar, planejar a próxima |

**Dia ruim?** Faça o **mínimo**: 15 min de vídeo e 1 linha no diário. Isso mantém a sequência.

---

## 3. Missões

### Diária (seg a sex) — 3 checks

- [ ] 🎥 **Assistir:** uma aula ou vídeo do tema do dia
- [ ] 🧠 **Fixar:** um quiz no LearnHarness, um exercício aqui ou uma nota Feynman
- [ ] 📝 **Registrar:** uma linha no diário do `PROGRESSO.md` (o que vi e o que ficou confuso)

### Semanal — 5 missões

1. **Exercício:** um exercício isolado com testes passando (`go test` verde).
2. **Projeto:** uma subtarefa do Foco com pelo menos 3 commits pequenos e `push`.
3. **Prova:** "me testa" com nota de pelo menos 70%.
4. **Trilha:** um conceito da trilha transversal explicado em `notas/`.
5. **Retro:** preencher a linha da semana no placar (5 min).

### Mensal — 5 missões

1. **Fase:** fechar a fase do mês, com o critério de pronto do `ROTEIRO.md` cumprido.
2. **Resumo:** "resumo da fase" salvo em `notas/`.
3. **Trabalho real:** um desafio que simula o dia a dia num time (ver seção 6).
4. **Prova mensal:** 10 perguntas misturando tudo o que você já viu (revisão espaçada). Meta: 70%.
5. **Portfólio:** README do repositório atualizado com o que já funciona e como rodar.

---

## 4. Metas e métricas

| Métrica | Meta semanal | Como medir |
| --- | --- | --- |
| Horas | 10 h | Soma da coluna "Horas" do diário |
| Dias de estudo | 6 (5 úteis + sábado) | Linhas do diário |
| Sequência | Não quebrar 2 dias úteis seguidos | Dias úteis seguidos com o mínimo feito |
| Exercícios | 1 com teste verde | Pastas em `exercicios/` com `go test` passando |
| Commits | 3 ou mais | `git log --since="1 week ago" --oneline` |
| Nota "me testa" | 70% ou mais | Registrada no placar |
| Conceitos novos | 10 ou mais | Grafo do LearnHarness (`nodes.jsonl`) |

Diga **"atualiza o progresso"** que eu calculo o que der automaticamente (commits, testes, conceitos do
LearnHarness) e pergunto o resto.

**Sinal de alerta:** duas semanas seguidas abaixo de 60% das metas. Nesse caso a gente reduz o escopo,
não a frequência.

---

## 5. Calendário — fases do Foco + trilhas transversais

As **trilhas** são o que todo dev usa no trabalho, além do Go. Cada uma entra no mês em que a fase do
projeto precisa dela, para nunca estudar algo que você ainda não vai usar.

| Mês | Fases do roteiro | Trilha transversal (YouTube de quarta + notas) |
| --- | --- | --- |
| 1 — dez/26 | 0 e início da 1 | Git profissional (branch, PR, commits convencionais); lógica e intuição de Big-O; clean code: nomes e funções pequenas |
| 2 — jan/27 | 1 e 2 | Redes e HTTP por dentro (DNS, TCP, TLS); design de APIs REST; interfaces e injeção de dependência |
| 3 — fev/27 | 3 | SQL a fundo; estruturas de dados (hash map, árvore B, que é o índice do banco); transações |
| 4 — mar/27 | 4 | **Linguagem nova 1: TypeScript**; como o navegador funciona; Scrum e Kanban; quebrar tarefas em histórias |
| 5 — abr/27 | 5 e 6 | Segurança (OWASP Top 10); Linux para devs (processos, permissões, rede); 12-factor app |
| 6 — mai/27 | 7 | Padrões de mensageria (pub/sub, retry, idempotência); design patterns (Observer, Strategy, Adapter) |
| 7 — jun/27 | 8 | **Arquitetura:** monólito modular, hexagonal/clean architecture, DDD, ADRs, gRPC e protobuf |
| 8 — jul/27 | 8 (fim) e 9 | System design (cache, filas, escala); pirâmide de testes; performance e profiling |
| 9 — ago/27 | 10 e 11 | Observabilidade; CI/CD; Kubernetes; noções de nuvem (rede, DNS, HTTPS, custo) |
| 10+ — set/27 | Expansão | Ver seção 7 |

O mês 1 tem as festas de fim de ano. Se atrasar, empurre o calendário inteiro em vez de pular conteúdo.

---

## 6. Trabalhar como um time de verdade

A partir do mês 1, o projeto segue o fluxo de uma empresa:

- **Backlog:** cada subtarefa vira uma *issue* no GitHub.
- **Branch por tarefa** → commits pequenos (`feat:`, `fix:`, `test:`...) → **pull request** com descrição.
- **Code review:** antes do merge, peça "revisa meu código". Eu reviso como um colega de time faria.
- **Decisões:** escolhas importantes viram um ADR curto em `docs/adr/` (a partir do mês 2).
- **Definição de pronto:** testes passando, README atualizado, PR revisado.

**Desafios mensais de trabalho real** (um por mês, nesta ordem):

1. Abrir o primeiro PR com uma descrição clara do que mudou e como testar.
2. Corrigir um bug a partir de uma issue que eu escrevo (sem saber onde ele está).
3. Escrever um ADR comparando duas opções (ex.: sqlc vs ORM).
4. Revisar um PR que eu escrevo, cheio de problemas, e comentar como revisor.
5. Investigar um "incidente": um log com erro e descobrir a causa.
6. Estimar uma feature, quebrar em tarefas e comparar a estimativa com o tempo real.
7. Apresentar a arquitetura do Foco em 5 minutos (gravar ou escrever), como numa entrevista.
8. Medir e melhorar uma rota lenta, com números de antes e depois.
9. Fazer um deploy e escrever o runbook: como subir, como voltar atrás.

---

## 7. Depois do roteiro (mês 10 em diante)

Escolha um caminho por vez, sempre aplicado ao Foco:

- **Linguagem nova 2:** reescrever o serviço de `notificacoes` em **Python** ou **Java/Kotlin**, consumindo os
  mesmos eventos do RabbitMQ. É assim que times com várias linguagens trabalham.
- **Kafka:** comparar com RabbitMQ num fluxo do Foco (quando usar cada um).
- **Nuvem:** publicar numa nuvem de verdade (AWS ou GCP) com infraestrutura como código (Terraform).
- **Entrevistas:** algoritmos (nível fácil e médio), system design e o projeto como portfólio.
- **Open source:** um PR pequeno num projeto Go que você usa.

---

## 8. Revisão do plano

- **Todo domingo (opcional):** 5 min de retro: o que funcionou, o que travou, o que muda.
- **Todo fim de mês:** revisar metas e calendário com "vamos revisar o plano".
