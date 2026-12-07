# Exercício 01 — Terminal (15–20 min)

Use apenas o terminal. Não abra editor de texto.

## Passos

1. A partir de `exercicios/fase0/`, crie a pasta `terminal-treino` e entre nela.
2. Rode `pwd` e confira se o caminho absoluto termina em `exercicios/fase0/terminal-treino`.
3. Crie o arquivo `pedidos.txt` usando só `echo`, `>` e `>>`, com estas 6 linhas, nesta ordem:

   ```
   pizza
   suco
   pizza
   salada
   suco
   pizza
   ```

4. Mostre quantas linhas o arquivo tem.
5. Mostre quantas vezes cada item aparece.
6. Conte quantas vezes `pizza` aparece usando `grep` e `wc`.
7. **Desafio:** repita o passo 5, mas com o item mais pedido no topo.

## Saída esperada

Passo 4:
```
6 pedidos.txt
```

Passo 5:
```
      3 pizza
      1 salada
      2 suco
```

Passo 6:
```
3
```

Passo 7:
```
      3 pizza
      2 suco
      1 salada
```

## Dicas

- `uniq` só junta linhas iguais que estão **vizinhas**.
- `man sort` mostra as opções do `sort`. Procure por "numeric" e "reverse".

## Entrega

Cole aqui os comandos que você usou em cada passo.
