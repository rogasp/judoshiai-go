<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

[English](README.md) · **Svenska** · [Suomi](README.fi.md)

Sköt en judotävling från vilken skärm som helst: dator, platta eller mobil. Ett program körs på en dator i
hallen. Alla skärmar är webbsidor, så på de andra behöver inget installeras.

![Klockan på matta 1](docs/images/clock.png)

> [!WARNING]
> **Det här är en alfa, för dig som gillar att testa.** I dag bygger du programmet själv, så du behöver vara
> van vid kommandoraden och Docker (eller Go). Så ska det inte förbli: målet är **en fil att ladda ner och
> starta**, utan att något annat behöver installeras.
>
> Inget har använts på en riktig tävling än, så kör inte en tävling på enbart detta.

Vågen, infotavlan, klockan och dräktkontrollen går att prova, ihop med [JudoShiai](https://judoshiai.sourceforge.io) 4.3.1
till 4.4.2 (provat med 4.4.2). Huvudprogrammet byggs.

## Vad som finns

| Del | Sida | Nu |
| --- | --- | --- |
| [Vågen](docs/scale.md) | `/weight` | Går att prova |
| [Infotavlan](docs/info-board.md) | `/info` | Går att prova |
| [Klockan](docs/timer.md) | `/timer` | Går att prova |
| [Dräktkontrollen](docs/judogi.md) | `/judogi` | Går att prova |
| [Tävlande, lottning och blad](docs/main.md) | `/main` | Går att prova |
| [Utskrift och webbsidor med resultat](docs/results.md) | `/main` | Går att prova |
| Lag med mera | | Byggs |

Byt en skärm i taget: börja med vågen och behåll resten.

[Vad är nytt](CHANGELOG.sv.md) har alla ändringar, dag för dag.

Nya funktioner, som att söka på efternamn vid vågen eller stora knappar för klockan, är **avstängda från
början**. Slå på dem under Inställningar, *Extra funktioner...*

## Prova

Just nu behöver du
[Docker](https://docs.docker.com/get-started/get-docker/) eller [Go](https://go.dev/dl/) 1.26 för att bygga.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .    # Go i en container. Med eget Go: go build -o judoshiai-go .
./judoshiai-go --demo
```

Öppna <http://localhost:4390>. Provläget har påhittade tävlande och matcher som spelas av sig själva, och
sparar inget. Prova ID T-1, T-2, T-3, T-42 och T-81 vid vågen. I dräktkontrollen: välj först en matta under Inställningar.

I hallen:

```bash
./judoshiai-go                              # hittar JudoShiai på nätet av sig självt
./judoshiai-go --judoshiai 192.168.1.10     # eller säg var det finns
./judoshiai-go --lan                        # plattor och mobiler kan också öppna sidorna
```

`--lan` har ingen inloggning, utom i huvudprogrammet, som kräver lösenord. Använd det på arrangörens eget nät, aldrig på
publikens. Alla portar står i [docs/network.md](docs/network.md).

## Hjälp till

Kör det på en träning och [berätta hur det gick](../../issues/new/choose), även när allt
gick bra. [CONTRIBUTING.md](CONTRIBUTING.md) beskriver hur du ändrar i koden. Dokumenten är på engelska.

## Licens

GPL-3.0-or-later: [COPYING](COPYING). Byggt på JudoShiai av Hannu Jokinen och Steve Horvath, se
[NOTICE](NOTICE).
