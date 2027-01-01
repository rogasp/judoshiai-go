<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

[English](README.md) · [Svenska](README.sv.md) · **Suomi**

Hoida judokilpailu miltä tahansa näytöltä: tietokoneelta, tabletilta tai puhelimelta. Yksi ohjelma toimii
salin tietokoneella. Kaikki näytöt ovat verkkosivuja, joten muihin laitteisiin ei tarvitse asentaa mitään.

![Tatamin 1 kello](docs/images/clock.png)

> [!WARNING]
> **Tämä on alfaversio niille, jotka haluavat testata.** Toistaiseksi ohjelma pitää rakentaa itse, joten
> komentorivin ja Dockerin (tai Go:n) täytyy olla tuttuja. Näin ei tule olemaan jatkossa: tavoitteena on
> **yksi ladattava ja käynnistettävä tiedosto**, eikä mitään muuta tarvitse asentaa.
>
> Mitään ei ole vielä käytetty oikeassa kilpailussa, joten älä vie kilpailua läpi pelkästään tällä.

Vaakaa, infotaulua, kelloa ja judogin tarkastusta voi kokeilla yhdessä [JudoShiain](https://judoshiai.sourceforge.io) versioiden
4.3.1-4.4.2 kanssa (kokeiltu versiolla 4.4.2). Pääohjelmaa rakennetaan.

## Mitä on valmiina

| Osa | Sivu | Nyt |
| --- | --- | --- |
| [Vaaka](docs/scale.md) | `/weight` | Kokeiltavissa |
| [Infotaulu](docs/info-board.md) | `/info` | Kokeiltavissa |
| [Kello](docs/timer.md) | `/timer` | Kokeiltavissa |
| [Judogin tarkastus](docs/judogi.md) | `/judogi` | Kokeiltavissa |
| [Kilpailijat, arvonta ja kaaviot](docs/main.md) | `/main` | Kokeiltavissa |
| [Tulostus ja tulosten verkkosivut](docs/results.md) | `/main` | Kokeiltavissa |
| Joukkueet ynnä muut | | Rakenteilla |

Voit vaihtaa yhden näytön kerrallaan. Uudet toiminnot ovat **aluksi pois päältä**.

## Kokeile

Toistaiseksi rakentamiseen tarvitset
[Dockerin](https://docs.docker.com/get-started/get-docker/) tai [Go](https://go.dev/dl/) 1.26:n.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .
./judoshiai-go --demo                       # keksittyjä kilpailijoita, mitään ei tallenneta
./judoshiai-go                              # löytää JudoShiain verkosta itse
./judoshiai-go --lan                        # myös tabletit ja puhelimet voivat avata sivut
```

Avaa <http://localhost:4390>. Valinnassa `--lan` ei ole kirjautumista, paitsi pääohjelmassa, joka vaatii salasanan. Käytä sitä
vain järjestäjän omassa verkossa. Portit: [docs/network.md](docs/network.md). Muut ohjeet ovat englanniksi.

## Lisenssi

GPL-3.0-or-later: [COPYING](COPYING). Perustuu JudoShiaihin, tekijät Hannu Jokinen ja Steve Horvath, katso
[NOTICE](NOTICE).
