# ARA 1120 · Companheiro de Ansiedade

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1120 Companheiro de Ansiedade demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1120 logo" width="96" align="left">

**Uma onda calma azul-petróleo: registros de ansiedade, gatilhos, o que ajudou e um círculo visual de respiração 4-4-6, só na sua máquina.**

O ARA 1120 acompanha rotinas de ansiedade sem fingir tratá-las: registros com data, ansiedade (0–10), sono, gatilhos e o que ajudou viram médias, tendência, dias calmos e altos, frequência de gatilhos e estratégias, e um número sugerido de ciclos de respiração 4-4-6 para hoje — com o círculo de respiração na própria página. Tudo roda localmente: sem conta, sem telemetria, zero dependências (só a biblioteca padrão do Go).

<br clear="left">

![Companheiro de Ansiedade](assets/print.png)

## O que faz

- **Onda calma com círculo de respiração 4-4-6** — aperte começar, siga inspire 4 / segure 4 / expire 6, contador de ciclos, pare quando quiser.
- **Resumo dos registros** — ansiedade e sono médios, tendência, dias calmos (≤3), dias altos (≥7) e o dia de pico.
- **Frequência de gatilhos e estratégias** — o que costuma aparecer e o que você já usa que ajuda.
- **Ciclos de respiração sugeridos** — 4, 6 ou 8 ciclos conforme o registro mais recente, com tempo total.
- **Página trilíngue** — interface completa em inglês (padrão), português e espanhol, seletor EN/PT/ES visível, preferência salva em `localStorage`.

![Ansiedade por dia, gerada pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1120 demo
ARA 1120 Anxiety Companion — demo (fictional check-ins) (2026-12-17)
Days: 14 · Avg anxiety: 4.86/10 · Avg sleep: 6.93h · Trend: down (-0.21/day)
Calm days: 2 · High days: 2 · Peak: 2026-12-05 (7)

Daily wave (anxiety):
  2026-12-04  anxiety    6  sleep 6.0h  triggers work  coping breathing
  2026-12-05  anxiety    7  sleep 5.5h  triggers work,poor_sleep  coping none
  2026-12-06  anxiety    5  sleep 6.5h  triggers news  coping walk
  2026-12-07  anxiety    6  sleep 6.0h  triggers money  coping journal
  2026-12-08  anxiety    4  sleep 7.5h  triggers none  coping walk
  2026-12-09  anxiety    5  sleep 7.0h  triggers social  coping talk
  2026-12-10  anxiety    7  sleep 6.0h  triggers work  coping breathing
  ...
```

Rode com o seu próprio arquivo JSON (veja `exemplo/checkins.json`):

```console
$ ./bin/ara1120 analyze exemplo/checkins.json
$ ./bin/ara1120 analyze exemplo/checkins.json --json
```

A entrada é uma lista de registros ou `{"checkins":[...]}`. Cada registro precisa de `date` (AAAA-MM-DD), `anxiety` (0–10) e `sleepHours` (0–24); `triggers` e `coping` são listas opcionais de códigos (`work`, `health`, `money`, `social`, `news`, `poor_sleep`, `none` / `breathing`, `walk`, `talk`, `journal`, `rest`, `none`).

## Como rodar

Requer Go 1.22+. Sem instalação, sem dependências.

```console
./bin/ara1120 demo          # demo offline (registros fictícios)
./bin/ara1120 serve         # http://127.0.0.1:11200/
./bin/ara1120 grafico       # assets/grafico.svg
./bin/ara1120 --version
make test
make check
```

## API local

| Rota | Descrição |
|---|---|
| `GET /` | Página trilíngue (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1120","porta":11200}` |
| `GET /api/demo` | Demo fictícia determinística |
| `POST /api/analyze` | Corpo: `{"checkins":[...]}` → médias, gatilhos, plano de respiração |

Entrada inválida retorna HTTP 400 com uma mensagem `error` clara.

## Testes

```console
make test
```

9 testes cobrem as regras do núcleo, validação, determinismo da demo e do gráfico, o contrato HTTP e a regra trilíngue (dicionários EN/PT/ES com o mesmo conjunto de chaves, seletor + preferência salva + inglês padrão no HTML servido e os três READMEs linkados entre si).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:11200`, sem CDN, sem telemetria, sem conta e sem requisição externa. O que você digita nunca sai da máquina; a única preferência guardada é o idioma da interface no `localStorage` do navegador. Notas de saúde mental são sensíveis — guarde seus arquivos onde você confia.

## Limites honestos

**Se você está em crise, se sente inseguro ou pensa em se machucar, procure ajuda profissional ou o serviço de emergência local agora mesmo.** Este companheiro **não é terapia, diagnóstico, tratamento nem avaliação de risco**: ele resume seus registros e oferece um ritmo de respiração, e não sabe o quão ansioso você realmente está. Exercícios de respiração não são para emergências e nunca devem doer — pare se incomodar. Se a ansiedade persistir, piorar ou impedir sua vida, fale com um profissional de saúde qualificado. Os registros da demo são fictícios, com data de referência fixa (2026-12-17).

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
