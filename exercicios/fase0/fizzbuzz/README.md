# Exercício 02 — FizzBuzz (30 min)

## Enunciado

Escreva a função:

```go
func FizzBuzz(n int) string
```

Regras:
- `n` divisível por 3 e por 5 → `"FizzBuzz"`
- `n` divisível só por 3 → `"Fizz"`
- `n` divisível só por 5 → `"Buzz"`
- caso contrário → o próprio número como texto (ex.: `7` → `"7"`)

## Exemplos

| Entrada | Saída |
| --- | --- |
| 1 | `"1"` |
| 3 | `"Fizz"` |
| 10 | `"Buzz"` |
| 15 | `"FizzBuzz"` |

## Como fazer

1. Nesta pasta, rode `go mod init fizzbuzz`.
2. Crie `fizzbuzz.go` começando com `package fizzbuzz`.
3. Antes de codar, escreva o pseudocódigo em comentários e me mostre.
4. Rode `go test` até passar. Use `go test -v` para ver cada caso.

## Dicas

- `%` devolve o resto da divisão: `9 % 3 == 0`.
- Para converter número em texto, veja o pacote `strconv`: https://pkg.go.dev/strconv
- A ordem dos `if` importa. Pense em qual regra testar primeiro.

## Extra (opcional)

Crie `cmd/main.go` que imprime `FizzBuzz` de 1 a 15, um por linha.
