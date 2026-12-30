<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

[English](README.md) · [Svenska](README.sv.md) · **Suomi**

[JudoShiai](https://judoshiai.sourceforge.io) kirjoitettuna uudelleen Go-kielellä: samat toiminnot ja sama
tapa työskennellä, tietokoneella, tabletilla ja puhelimella. Yksi ohjelma toimii salin tietokoneella. Kaikki
näytöt ovat verkkosivuja, joten muihin laitteisiin ei tarvitse asentaa mitään.

![Tatamin 1 kello](docs/images/clock.png)

**Alkuvaihe.** Vaaka, infotaulu ja kello toimivat yhdessä oikean JudoShiai 4.4.2:n kanssa. Pääohjelmaa,
jolla itse kilpailu viedään läpi, rakennetaan parhaillaan: kilpailijat ja punnitus ovat jo mukana. Mitään tästä ei ole vielä käytetty oikeassa
kilpailussa, joten pidä JudoShiain omat ohjelmat saatavilla.

> JudoShiaiGO on oma hankkeensa. Se ei ole JudoShiain tekijöiden tekemä eikä liity heihin, eikä se ole
> JudoShiain seuraava versio.

## Mitä on valmiina

| Osa | Sivu | JudoShiaissa | Nyt |
| --- | --- | --- | --- |
| [Vaaka](docs/scale.md) | `/weight` | JudoWeight | Kokeiltavissa |
| [Infotaulu](docs/info-board.md) | `/info` | JudoInfo | Kokeiltavissa |
| [Kello](docs/timer.md) | `/timer` | JudoTimer | Kokeiltavissa |
| [Kilpailijat ja tiedosto](docs/main.md) | `/main` | JudoShiai | Kokeiltavissa |
| Arvonta, ottelut, tulokset | | JudoShiai | Rakenteilla |

Ohjelma käyttää JudoShiain omaa protokollaa, joten voit vaihtaa yhden näytön kerrallaan. Protokolla on
sama JudoShiain versioissa 4.3.1-4.4.2. Olemme kokeilleet versiolla 4.4.2. Toiminnot, joita JudoShiaissa ei ole, ovat **aluksi pois päältä**.

## Kokeile

Valmista ladattavaa tiedostoa ei vielä ole. Rakentamiseen tarvitset
[Dockerin](https://docs.docker.com/get-started/get-docker/) tai [Go](https://go.dev/dl/) 1.26:n.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .
./judoshiai-go --demo                       # keksittyjä kilpailijoita, mitään ei tallenneta
./judoshiai-go                              # löytää JudoShiain verkosta itse
./judoshiai-go --lan                        # myös tabletit ja puhelimet voivat avata sivut
```

Avaa <http://localhost:4390>. Valinnassa `--lan` ei ole kirjautumista, kuten ei JudoShiaissakaan, paitsi
pääohjelmassa, joka vaatii salasanan. Käytä sitä
vain järjestäjän omassa verkossa. Portit: [docs/network.md](docs/network.md). Muut ohjeet ovat englanniksi.

## Lisenssi

GPL-3.0-or-later, sama kuin JudoShiailla: [COPYING](COPYING). JudoShiai: Copyright 2006-2026 Hannu Jokinen ja
2023-2025 Steve Horvath. Katso [NOTICE](NOTICE).
