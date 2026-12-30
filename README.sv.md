<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

[English](README.md) · **Svenska** · [Suomi](README.fi.md)

[JudoShiai](https://judoshiai.sourceforge.io) omskrivet i Go: samma funktioner och samma sätt att arbeta,
på dator, platta och mobil. Ett program körs på en dator i hallen. Alla skärmar är webbsidor, så på de
andra behöver inget installeras.

![Klockan på matta 1](docs/images/clock.png)

**Tidigt skede.** Vågen, infotavlan och klockan fungerar ihop med ett riktigt JudoShiai 4.4.2.
Huvudprogrammet, där själva tävlingen körs, håller på att byggas: de tävlande och invägningen finns. Inget här har använts på en riktig
tävling än, så ha JudoShiais egna program till hands.

> JudoShiaiGO är ett eget projekt. Det är inte gjort av, eller knutet till, JudoShiais upphovsmän, och det
> är inte nästa version av JudoShiai.

## Vad som finns

| Del | Sida | I JudoShiai | Nu |
| --- | --- | --- | --- |
| [Vågen](docs/scale.md) | `/weight` | JudoWeight | Går att prova |
| [Infotavlan](docs/info-board.md) | `/info` | JudoInfo | Går att prova |
| [Klockan](docs/timer.md) | `/timer` | JudoTimer | Går att prova |
| [Tävlande och filen](docs/main.md) | `/main` | JudoShiai | Går att prova |
| Lottning, matcher, resultat | | JudoShiai | Byggs |

Det talar JudoShiais eget protokoll, så du kan byta en skärm i taget: vår våg bredvid en riktig
JudoTimer, eller tvärtom. Protokollet är detsamma i JudoShiai 4.3.1 till
4.4.2. Vi har provat med 4.4.2.

Det som JudoShiai inte har, som att söka på efternamn vid vågen eller stora knappar för klockan, är
**avstängt från början**. Slå på det under Inställningar, *Extra funktioner...*

## Prova

Det finns ingen färdig fil att ladda ner än. Du behöver
[Docker](https://docs.docker.com/get-started/get-docker/) eller [Go](https://go.dev/dl/) 1.26 för att bygga.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .    # Go i en container. Med eget Go: go build -o judoshiai-go .
./judoshiai-go --demo
```

Öppna <http://localhost:4390>. Provläget har påhittade tävlande och matcher som spelas av sig själva, och
sparar inget. Prova ID T-1, T-2, T-3, T-42 och T-81 vid vågen.

Med ett riktigt JudoShiai:

```bash
./judoshiai-go                              # hittar JudoShiai på nätet av sig självt
./judoshiai-go --judoshiai 192.168.1.10     # eller säg var det finns
./judoshiai-go --lan                        # plattor och mobiler kan också öppna sidorna
```

`--lan` har ingen inloggning, precis som JudoShiai, utom för huvudprogrammet som kräver lösenord. Använd det på arrangörens eget nät, aldrig på
publikens. Alla portar står i [docs/network.md](docs/network.md).

## Hjälp till

Kör det bredvid JudoShiai på en träning och [berätta hur det gick](../../issues/new/choose), även när allt
gick bra. [CONTRIBUTING.md](CONTRIBUTING.md) beskriver hur du ändrar i koden. Dokumenten är på engelska.

## Licens

GPL-3.0-or-later, samma som JudoShiai: [COPYING](COPYING). JudoShiai är Copyright 2006-2026 Hannu Jokinen
och 2023-2025 Steve Horvath. [NOTICE](NOTICE) säger vad som kommer varifrån.
