# Progresso

**Fase atual:** 0 — Reaquecimento
**Passo atual:** Terminal e Git local concluídos; estudando GitHub (push, `origin/main`, push recusado)
**Última sessão:** 2026-11-30 (no LearnHarness)

> Também estudo pelo LearnHarness (dados locais em `~/.config/LearnHarness/data/`).
> Rotina, missões e metas: ver `PLANO.md`.

## Missões abertas

**Mês 1 (dez/26):**
- [ ] Fechar a Fase 0 (critério de pronto do `ROTEIRO.md`)
- [ ] Resumo da Fase 0 em `notas/fase0.md`
- [ ] Trabalho real: primeiro PR no GitHub com descrição clara
- [ ] Prova mensal (10 perguntas, meta 70%)
- [ ] README do repositório com como rodar

**Semana 1 (07–13/dez):**
- [ ] Exercício: terminar o `fizzbuzz-cozinha` (e responder lá no LearnHarness)
- [ ] Projeto: `git init` no `foco`, `.gitignore` (inclui `.idea/`), repositório no GitHub e primeiro `push`
- [ ] Prova: "me testa" de terminal, Git e FizzBuzz (meta 70%)
- [ ] Trilha: o que é um commit convencional e por que usar (5 linhas em `notas/`)
- [ ] Retro: linha da semana no placar

## Placar semanal

| Semana | Horas (meta 10) | Dias (meta 6) | Exercícios | Commits | Me testa | Conceitos LH | Missões (de 5) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Base (06/dez) | — | — | 1 (fizzbuzz) | 0 | — | 87 no total | — |
| 1 (07–13/dez) | | | | | | | |

## Fases

- [ ] Fase 0 — Reaquecimento
- [ ] Fase 1 — Go de verdade
- [ ] Fase 2 — HTTP e API REST
- [ ] Fase 3 — Banco de dados
- [ ] Fase 4 — Front-end
- [ ] Fase 5 — Autenticação e segurança
- [ ] Fase 6 — Containers
- [ ] Fase 7 — Mensageria
- [ ] Fase 8 — Microsserviços
- [ ] Fase 9 — Testes e performance
- [ ] Fase 10 — Observabilidade e CI/CD
- [ ] Fase 11 — Kubernetes e deploy

## Pendências e dúvidas

- Próximos: terminar GitHub (push, pull); Go instalado (1.27.4; há duas cópias: snap e `/usr/local/go`); FizzBuzz em andamento.
- Depois: Go básico (tipos, valor zero, if/for/switch, múltiplos retornos, erros, slices, maps,
  structs, stdin), exercícios (FizzBuzz, contar palavras, troco) e CLI `foco`.
- Projeto trocado de Delivery para **Foco** (painel de estudos) em 07/dez. A pasta foi renomeada para `foco` e ainda não é repositório Git; falta o repositório no GitHub com commits pequenos.
- Dúvida (LearnHarness): o que o `git push` faz com os ponteiros (respondeu "não sei" no palpite).
- Dificuldades: sintaxe do `>`/`>>` (palavra após `>` é o arquivo); caminho relativo
  (`cd a/b` entra nas duas); `ls | wc -l` conta nomes de arquivos, não o conteúdo.

## Diário

| Data | Horas | O que fiz | O que aprendi |
| --- | --- | --- | --- |
| 2026-11-27 | ~1 | Aula de terminal; exercício 01 (passos 1–5) | Navegação, `>` vs `>>`, pipes, `sort \| uniq -c`, `wc -l arquivo`, prompt de continuação `>` |
| 2026-11-27 a 30 | ? | LearnHarness: terminal (passos 6 e 7), Git local, início do GitHub | stdout/stderr, escopo do `>`, `grep -w/-x/-i/-c`, `sort -rn`; index e `add`, branch = ponteiro, HEAD, merge, fast-forward, `.gitignore`, `origin`/`push` |
