# ARA 1120 · Compañero de Ansiedad

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1120 Compañero de Ansiedad demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1120 logo" width="96" align="left">

**Una ola calma azul petróleo: registros de ansiedad, desencadenantes, lo que ayudó y un círculo visual de respiración 4-4-6, solo en tu máquina.**

ARA 1120 acompaña rutinas de ansiedad sin fingir tratarlas: registros con fecha, ansiedad (0–10), sueño, desencadenantes y lo que ayudó se convierten en promedios, tendencia, días calmos y altos, frecuencia de desencadenantes y estrategias, y un número sugerido de ciclos de respiración 4-4-6 para hoy, con el círculo de respiración en la propia página. Todo funciona localmente: sin cuenta, sin telemetría, cero dependencias (solo la biblioteca estándar de Go).

<br clear="left">

![Compañero de Ansiedad](assets/print.png)

## Qué hace

- **Ola calma con círculo de respiración 4-4-6** — pulsa empezar, sigue inhala 4 / retén 4 / exhala 6, contador de ciclos, detente cuando quieras.
- **Resumen de registros** — ansiedad y sueño medios, tendencia, días calmos (≤3), días altos (≥7) y el día pico.
- **Frecuencia de desencadenantes y estrategias** — lo que suele aparecer y lo que ya usas que ayuda.
- **Ciclos de respiración sugeridos** — 4, 6 u 8 ciclos según el registro más reciente, con tiempo total.
- **Página trilingüe** — interfaz completa en inglés (por defecto), portugués y español, selector EN/PT/ES visible, preferencia guardada en `localStorage`.

![Ansiedad por día, generada por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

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

Ejecútalo con tu propio archivo JSON (ver `exemplo/checkins.json`):

```console
$ ./bin/ara1120 analyze exemplo/checkins.json
$ ./bin/ara1120 analyze exemplo/checkins.json --json
```

La entrada es una lista de registros o `{"checkins":[...]}`. Cada registro necesita `date` (AAAA-MM-DD), `anxiety` (0–10) y `sleepHours` (0–24); `triggers` y `coping` son listas opcionales de códigos (`work`, `health`, `money`, `social`, `news`, `poor_sleep`, `none` / `breathing`, `walk`, `talk`, `journal`, `rest`, `none`).

## Cómo ejecutarlo

Requiere Go 1.22+. Sin instalación, sin dependencias.

```console
./bin/ara1120 demo          # demo sin conexión (registros ficticios)
./bin/ara1120 serve         # http://127.0.0.1:11200/
./bin/ara1120 grafico       # assets/grafico.svg
./bin/ara1120 --version
make test
make check
```

## API local

| Ruta | Descripción |
|---|---|
| `GET /` | Página trilingüe (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1120","porta":11200}` |
| `GET /api/demo` | Demo ficticia determinista |
| `POST /api/analyze` | Cuerpo: `{"checkins":[...]}` → promedios, desencadenantes, plan de respiración |

Una entrada inválida devuelve HTTP 400 con un mensaje `error` claro.

## Pruebas

```console
make test
```

9 pruebas cubren las reglas del núcleo, la validación, el determinismo de la demo y del gráfico, el contrato HTTP y la regla trilingüe (diccionarios EN/PT/ES con el mismo conjunto de claves, selector + preferencia guardada + inglés por defecto en el HTML servido y los tres README enlazados entre sí).

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1:11200`, sin CDN, sin telemetría, sin cuenta y sin peticiones externas. Lo que escribes nunca sale de la máquina; la única preferencia guardada es el idioma de la interfaz en el `localStorage` del navegador. Las notas de salud mental son sensibles: guarda tus archivos donde confíes.

## Límites honestos

**Si estás en crisis, te sientes inseguro o piensas en hacerte daño, busca ayuda profesional o los servicios de emergencia locales ahora mismo.** Este compañero **no es terapia, diagnóstico, tratamiento ni evaluación de riesgo**: resume tus registros y ofrece un ritmo de respiración, y no sabe cuán ansioso estás realmente. Los ejercicios de respiración no son para emergencias y nunca deben doler: detente si incomoda. Si la ansiedad persiste, empeora o te impide vivir tu vida, habla con un profesional de salud calificado. Los registros de la demo son ficticios, con fecha de referencia fija (2026-12-17).

## Licencia

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
