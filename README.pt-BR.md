# ara1972 · Vinegar Making Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Mãe do vinagre, acidez e vinagres aromatizados — paciência, medida.**

## O que faz

Planeja vinagre caseiro de bases de cidra, vinho, arroz ou malte: acidez potencial a partir do álcool inicial, volume da mãe, água de diluição para chegar a 5%, progresso ajustado pela temperatura e doses de aromatização com estragão, framboesa, alho ou pimenta.

## Demo (determinística, offline)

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

Gráfico gerado pela própria ferramenta (`./bin/ara1972 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1972 serve        # http://127.0.0.1:19720
./bin/ara1972 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1972","porta":19720}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/vinegar` | cálculo principal, corpo JSON como `exemplo/vinegar.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos centrais, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: só escuta em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Orientação de cozinha caseira apenas. A acidez aqui é estimativa, não medição: vinagre abaixo de cerca de 4% de acidez não é seguro para conservas — use kit de titulação ou vinagre comercial para conservar. Mantenha o pote coberto com pano (oxigênio entra, moscas não), evite metal reativo e descarte lotes com mofo.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
