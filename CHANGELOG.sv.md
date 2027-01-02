# Vad är nytt

[In English](CHANGELOG.md)

Alla ändringar som någon i hallen kan märka, den senaste först. Det finns ingen numrerad version än: rubrikerna är dagarna då
ändringarna kom hit. Det som skiljer sig från JudoShiai har ett nummer, till exempel D-87, i [docs/deviations.md](docs/deviations.md) (på engelska).
**Extra** betyder en funktion som JudoShiai inte har. Den är av tills arrangören slår på den.

## 2027-01-02

### Rättat

- *Bladen* och infotavlan visar matcherna för en kategori med ett eget system. Där fanns bara rubriken.
- Systemet för en kategori kan inte ändras i dess fönster när den är lottad, som i JudoShiai. Ta bort lottningen först.
- *Bladen* visar rubriken för en kategori som inte är lottad, som i JudoShiai. Det var tomt.

### Nytt

- **Läs in egna system** i menyn *Tävling*: välj en mapp, eller filer på platta och mobil. Systemen finns sedan i listorna med system, både för en kategori och under *Standard systemen*. De lottas av programmet eller för hand.
- **Egna blad** i SVG fylls i och skrivs ut. Saknar ett system blad görs ett, som du kan spara och ändra. *Meddelanden* visar vad som lästes in och vad som är fel, med radnummer (D-197, D-198, D-199, D-200, D-201, D-202, D-203, D-204, D-205, D-206, D-207, D-208, D-209, D-210, D-211, D-212, D-213, D-214, D-215, D-216, D-217).
- **Ny lagklass och Nytt lag** i menyn *Kategorier*. Du väljer viktklasser och lägger sedan till ett lag i taget.
- **Byt tävlande** i en lagmatch: högerklicka på namnet, eller håll fingret på matchen. *Hikiwake* är en knapp i *Ställ poäng*.
- **Lagtävlingar:** viktklasserna går en och en, och lagen får sitt resultat av dem. En extra match lottas när två lag står lika (D-176, D-177, D-178, D-179, D-180, D-181, D-182, D-183, D-184, D-185, D-186, D-187, D-188, D-189, D-190, D-191, D-192, D-193, D-194, D-196).
- **Alla från en annan tävling** kan läggas till, med eller utan vikter, eller bara de som är vägda. Dubbletter kan städas bort samtidigt (D-166).
- **Vikter från en annan tävling**, för den som väger in på en egen dator. Vikter som inte stämmer visas i en lista och ändras inte (D-167).
- **Välj från en annan tävling:** en tävlande, eller en hel klass med lottning, matcher och resultat (D-168, D-172).
- **Tävlande från en textfil**, till exempel från ett kalkylprogram. Du väljer vilken kolumn som är vad, och valen ligger kvar (D-169, D-170, D-171, D-174).
- **JSON:** vikter och tävlande läses in från filer, och alla tävlande kan skrivas till en fil (D-173).
- En säkerhetskopia av tävlingen tas innan något läses in, utom för en enda tävlande.

### Extra

- **Publikskärm** i klockan: *Inställningar*, *Öppna publikskärm* öppnar tavlan för publik och domare på skärm 2, utan meny. Den visar bara. Samma val stänger den (D-218).
- **Enklare lag:** fönstret för nya lag töms efter varje lag, och vid ett byte visas lagets egna tävlande först (D-195).
- **Visa före import:** en lista över vilka som är nya, vilka som redan finns och vilka som heter som någon i en annan klubb, innan något sparas (D-175).

## 2027-01-01

### Rättat

- **Placeringar och medaljer.** Äldre tävlingsfiler räknade andra poäng i en pool än JudoShiai. Filens inställningar förs nu över till dagens när den öppnas, och en säkerhetskopia tas först.
- *Medalj endast om match vunnits* följer nu även ett undantag för en enda åldersgrupp.
- Med två brons i pool står de fyra första med i resultatlistan även utan vinst, som i JudoShiai.
- Medaljbladet stämmer efter dubbel hansoku-make och efter walkover.
- "Tre matcher för två" i en äldre fil ger nu Bäst av 3.
- Alla får den vilotid mellan matcherna som är inställd. JudoShiai glömmer den för en del tävlande (D-95).
- *Ta bort lottning* rör inte lag och egna system, eftersom programmet inte kan lotta om dem än (D-90).
- Under *Fördröjd* i *Matcher* står omgången, och det matchområde som matchen är flyttad till, till exempel "T1:Final", som i JudoShiai.
- Infotavlan får träd och flaggor från det här programmet, och långa namn slutar vid sin egen ruta (D-130 till D-135).

### Nytt

- **Flytta medalmatcher** skickar finaler, bronsmatcher och poolens sista match till valfritt matchområde, eller låter dem vänta (D-165).
- **Sök på streckkod** öppnar den tävlande på kortet, eller korten för en coachs tävlande. Rutan är direkt redo för nästa kort (D-162).
- **Kolumnerna** i listan går att flytta, och det finns tre för kommentarer (D-163).
- **Klubbarna föreslås** medan namnet skrivs (D-156).
- **Hur namn och klubbar skrivs:** klubb, land eller båda, tre ordningar för namnet, och förkortningar från en fil *clubs.txt*. Även vikter, grad och *Poolstil 2* på bladen. Ett fönster visar hur det blir, och det gäller i listorna, på infotavlorna, på papper och på nätet (D-155, D-157, D-158, D-161).
- **Blad i egna fönster**, flera samtidigt, med utskrift och zoom. De följer matcherna av sig själva (D-159, D-160).
- **Bokstäver för matchområdena** (A, B, C), och *Spegla matchområdordning* för den som sitter på andra sidan.
- **Tävlingens säkerhetskopia:** en kopia i en mapp, helst på ett USB-minne, efter varje resultat och vikt. De 15 senaste sparas. Mappen blir ihågkommen, och lampan blir gul om minnet är ur (D-143, D-144, D-145, D-148).
- **Validera databas** letar efter dubbla tävlande och seedningar, skrivfel, konstiga vikter och ojämna lottningar (D-146).
- **En loggfil** bredvid tävlingen (D-147).
- **Alla egenskaper för tävlingen** går att ändra: datumformat, regler, poäng, pooler, lagtävling, standardsystem, grader och färger. *Avbryt* ångrar det som *Verkställ* fyllde i. Lagtävling sparas, men lag går inte att köra än (D-137, D-140).
- **Åldersgrupper, tider och vikter** går att ändra, under *Kategorier, Egenskaper* och med *Redigera* i fönstret för en klass. Damer och herrar med samma ålderstext finns båda kvar, och klockan får nya tider direkt (D-136, D-138, D-139).
- **Färger** på klasserna och omgångarna: *Visa färger* och *Initiera färger* i menyn *Kategorier*, och *Färg...* i radmenyn (D-141).
- **Dräktkontroll**, på `/judogi`: skanna eller skriv numret, sedan OK eller NOK. En skylt blinkar på klockan för den som inte är godkänd (D-81 till D-89).
- **Vågen med kabel**, för de fyra typer som JudoWeight kan. Sidan säger till när kabeln är ur, och hittar vågen igen av sig själv (D-110 till D-113). Bara provat med en låtsasvåg.
- **Etiketter efter invägningen**, enkla eller från en SVG-mall (D-114, D-115).
- **Hela programmet jämfört med JudoShiai**, rad för rad: [docs/parity.md](docs/parity.md) (på engelska).

### Extra

- *Klubblista*: ändra förkortning och hemort i programmet, och slå ihop en klubb som är stavad på två sätt (D-164).
- Klockan väntar på dräktkontrollen. Bara ett klick på *Starta ändå* startar då matchen, aldrig en tangent (D-87).
- Tryck på namnet i stället för att skanna, i dräktkontrollen (D-86).
- Ändra tävlande vid vågen (D-116).
- Töm vikten när vågen är tom (D-118).
- *Förklara reglerna*: ett frågetecken vid 2017, 2018 och 2025 berättar vad reglerna innebär, och påminner om att klockan har ett eget val (D-142).
- *Utökad logg*: allt som ändras, från vad till vad, i vilket program och från vilken enhet. Med sök, filter och sortering (D-149).
- *Öppna från kontrollen*: tryck på en varning i *Validera databas* för att öppna den tävlande (D-150).
- *Flera huvudprogram*: flera datorer arbetar i samma tävling. En är huvuddator och har filen, de andra får kopior hela tiden och kan ta över om den stannar. Det sker aldrig av sig självt, och den gamla huvuddatorn stänger tävlingen när den kommer tillbaka (D-151 till D-154).
- Visa resultaten på nätet medan tävlingen pågår, på CompDesks livesida. Kräver ett konto (D-79). Standardsidor som ser ut som JudoShiais är förberedda men går inte att välja än (D-80).

## 2026-12-31

### Nytt

- **Huvudprogrammet**, på `/main`: öppna eller skapa en tävling, tävlande, klasser och invägning.
- **Lottning och matcher:** pooler, dubbla och fyrdubbla pooler, Bäst av 3, och utslagning med återkval. Blad och placeringar.
- **Tävlingsdagen:** rätta ett resultat, flytta och skjut upp matcher, lotta för hand.
- **Resultat:** utskrift till PDF och PNG, webbsidor med resultaten och en tidtabell.

### Rättat

- Efter en vila visar klockan matchens tid direkt (D-56).

### Extra

- Placeringen som egen kolumn i listan över tävlande.
- Vågen frågar vad som ska hända när vikten inte stämmer med klassen (D-09).

## 2026-12-30

Den första versionen.

- **Vågen**, på `/weight`, **infotavlan**, på `/info`, och **klockan**, på `/timer`. De fungerar tillsammans med JudoShiai.
- **Extra:** sök på efternamn vid vågen, ny layout, flaggor, väntade tider och den egna klubben på infotavlan, och stora namn, kontrollpanel, ångra och flaggor på klockan.
