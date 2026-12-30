<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

[English](README.md) · **Svenska** · [Suomi](README.fi.md)

Sköt en judotävling från vilken skärm som helst: dator, platta eller mobil. Ett program körs på en dator i
hallen. Alla skärmar är webbsidor, så på de andra behöver inget installeras.

![Klockan på matta 1](docs/images/clock.png)

**Tidigt skede.** Vågen, infotavlan och klockan går att prova, ihop med
[JudoShiai](https://judoshiai.sourceforge.io) 4.3.1 till 4.4.2 (provat med 4.4.2). Huvudprogrammet byggs.
Inget har använts på en riktig tävling än, så ha en reserv till hands.

## Vad som finns

| Del | Sida | Nu |
| --- | --- | --- |
| [Vågen](docs/scale.md) | `/weight` | Går att prova |
| [Infotavlan](docs/info-board.md) | `/info` | Går att prova |
| [Klockan](docs/timer.md) | `/timer` | Går att prova |
| Tävlande, lottning, matcher, resultat | | Byggs |

Byt en skärm i taget: börja med vågen och behåll resten.

Nya funktioner, som att söka på efternamn vid vågen eller stora knappar för klockan, är **avstängda från
början**. Slå på dem under Inställningar, *Extra funktioner...*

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

I hallen:

```bash
./judoshiai-go                              # hittar JudoShiai på nätet av sig självt
./judoshiai-go --judoshiai 192.168.1.10     # eller säg var det finns
./judoshiai-go --lan                        # plattor och mobiler kan också öppna sidorna
```

`--lan` har ingen inloggning. Använd det på arrangörens eget nät, aldrig på
publikens. Alla portar står i [docs/network.md](docs/network.md).

## Hjälp till

Kör det på en träning och [berätta hur det gick](../../issues/new/choose), även när allt
gick bra. [CONTRIBUTING.md](CONTRIBUTING.md) beskriver hur du ändrar i koden. Dokumenten är på engelska.

## Licens

GPL-3.0-or-later: [COPYING](COPYING). Byggt på JudoShiai av Hannu Jokinen och Steve Horvath, se
[NOTICE](NOTICE).
