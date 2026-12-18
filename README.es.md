# ara1972 · Vinegar Making Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Madre del vinagre, acidez y vinagres aromatizados: paciencia, medida.**

## Qué hace

Planifica vinagre casero de bases de sidra, vino, arroz o malta: acidez potencial desde el alcohol inicial, volumen de la madre, agua de dilución para llegar al 5%, progreso ajustado por temperatura y dosis de aromatización con estragón, frambuesa, ajo o chile.

## Demo (determinista, sin conexión)

```bash
./bin/ara1972 demo
./bin/ara1972 vinegar exemplo/vinegar.json
```

```json
{
  "base": "apple_cider",
  "volume_l": 4,
  "potential_acidity_pct": 5.1,
  "mother_ml": 400,
  "dilution_water_ml": 0,
  "ready_weeks": 6,
  "progress_pct": 100,
  "flavor_dose_g": 20,
  "status": "ready",
  "warnings": [
    "cloth_cover",
    "no_metal"
  ]
}
```

![Screenshot](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1972 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1972 serve        # http://127.0.0.1:19720
./bin/ara1972 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1972","porta":19720}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/vinegar` | cálculo principal, cuerpo JSON como `exemplo/vinegar.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos centrales, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres READMEs.

## Privacidad

Local-first: solo escucha en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Guía de cocina casera solamente. La acidez aquí es una estimación, no una medición: el vinagre por debajo de ~4% de acidez no es seguro para encurtidos ni conservas; usa un kit de titulación o vinagre comercial para conservar. Mantén la vasija cubierta con tela (entra oxígeno, no moscas), evita metal reactivo y descarta lotes con moho.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
