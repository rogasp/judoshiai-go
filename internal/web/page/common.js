// SPDX-License-Identifier: GPL-3.0-or-later
// What the pages share: texts, menus, dialogs, the lamp. Follows JudoShiai, see NOTICE.
export const $ = (id) => document.getElementById(id);
export const store = (where, key, value) => {
  try {
    if (value === undefined) return where.getItem(key);
    where.setItem(key, value);
  } catch { /* private window: works, forgets */ }
  return value ?? null;
};
export const make = (tag, props = {}, ...inside) => {
  const { aria, ...rest } = props;
  const e = Object.assign(document.createElement(tag), rest);
  for (const [k, v] of Object.entries(aria ?? {})) e.setAttribute(k, v);
  e.append(...inside);
  return e;
};

const langs = await (await fetch("texts.json" + new URL(import.meta.url).search)).json();
export let lang = langs[0];
// Our own texts, for what JudoShiai does not have.
const ours = { sv: {
  // competition systems of one's own
  "identifier": "ett namn", "number": "en siffra", "end-of-line": "slut på raden", "end-of-file": "slut på filen", "info": "info",
  "Load Custom Systems": "Läs in egna system", "Messages": "Meddelanden", "* Customized *": "* Eget system *", "* Default *": "* Standard *", "Customized": "Eget system",
  "Choose the folder with the systems. Both .txt and .svg are read.": "Välj mappen med systemen. Både .txt och .svg läses in.",
  "Select all files that belong to the systems, both .txt and .svg.": "Markera alla filer som hör till systemen, både .txt och .svg.", "Choose folder": "Välj mapp...", "Choose files": "Välj filer...",
  "Reading the folder": "Läser mappen", "Reading files:": "Läser filer:", "Reading file %": "Läser filen %", "Line": "Rad", "1 page found": "1 sida hittades", "% pages found": "% sidor hittades",
  "The file % is missing": "Filen % saknas", "Making an example template, %": "Gör en exempelmall, %", "Save the example template": "Spara exempelmallen",
  "There is no competition system among the files.": "Det finns inget tävlingssystem bland filerna.", "The file % is too large": "Filen % är för stor",
  "The file % is not a drawing that can be read": "Filen % är ingen bild som går att läsa", "% has something that is not drawn:": "% har något som inte ritas:", "pictures": "inklistrade bilder", "scripts": "script",
  "shades": "toningar", "cuts": "urklipp", "copies": "kopierade delar", "pages": "bilder i bilden", "The file is not a competition system. It is skipped.": "Filen är inte ett tävlingssystem. Den hoppas över.",
  "A match waits for itself": "En match väntar på sig själv", "Competitor expected": "Här ska det stå en tävlande", "There is nothing called “%”": "Det finns inget som heter ”%”",
  "Too many competitors, max = %": "För många tävlande, högst %", "Wrong info": "Fel i början av filen", "“%” is more than the largest number of competitors": "”%” är fler än det största antalet tävlande",
  "Too many % in %": "För många % i %", "Too many best of three pools, max = %": "För många bäst av tre, högst %", "Too many matches in order, max = %": "För många matcher i ordningen, högst %",
  "Too many matches, max = %": "För många matcher, högst %", "Too many round robin matches, max = %": "För många matcher i en pool, högst %", "Too many round robin pools, max = %": "För många pooler, högst %",
  "Unexpected symbol “%” (expected “%”)": "Här står ”%”, men det ska vara ”%”", "Wrong group index, 1-% are valid": "Fel gruppnummer, 1-% går att använda",
  "Wrong position number, values 1-% are valid": "Fel placering, 1-% går att använda", "Two systems cannot have these short names": "Två system kan inte ha de här korta namnen", "The files could not be read": "Filerna gick inte att läsa", "Too many systems": "För många system",
  // clubs and how names are written
  "Club Name Only": "Endast klubb", "Country Name Only": "Endast land", "Both Club and Country": "Både klubb och land", "Abbreviations in Sheets": "Förkortningar i bladen",
  "Surname Name, Country/Club": "Efternamn Namn, Land/Klubb", "Country/Club,  Surname Name": "Land/Klubb, Efternamn Namn", "Weights Visible": "Visa vikter", "Grade Visible": "Visa grad", "Pool Style 2": "Poolstil 2",
  "Alpha tatami (eg. A, B, etc.)": "Bokstäver för matchområden (A, B, C)", "Example": "Exempel", "Names, clubs and sheets": "Klubbtext, namnform och bladens utseende",
  "Draw a category to see an example here.": "Lotta en klass, så visas ett exempel här.",
  "It counts for the whole competition: the lists, the info boards, the printouts and the web pages. The clock has a choice of its own.": "Gäller hela tävlingen: listorna, infotavlorna, utskrifterna och webbsidorna. Klockan har ett eget val.", "Page": "Sida", "Next page": "Nästa sida",
  "Zoom in": "Zooma in", "Zoom out": "Zooma ut", "Whole sheet": "Hela", "The category is not there any more, or there is no contact.": "Klassen finns inte längre, eller så saknas kontakt med programmet.",
  "Use Belt Colors": "Använd bältesfärger", "Bar code search": "Sök på streckkod", "Type the barcode:": "Streckkod:", "Nobody with that number": "Ingen tävlande hittades",
  "The number is not in this competition. The field is empty and ready for the next card.": "Numret finns inte i den här tävlingen. Rutan är tom och redo för nästa kort.",
  "The weight came from the bar code. It is saved when you press OK.": "Vikten kom från streckkoden. Den sparas när du trycker OK.", "Comment 1": "Kommentar 1", "Comment 2": "Kommentar 2", "Comment 3": "Kommentar 3",
  "Move up": "Flytta upp", "Move down": "Flytta ned", "Move match": "Flytta match", "to tatami": "Till matchområde", "delay": "Försena", "Final": "Final", "Bronze1": "Brons 1", "Bronze2": "Brons 2", "Pool's last": "Poolens sista",
  "No move": "Flytta inte", "matches changed": "matcher ändrade", "competitor": "tävlande", "Clubs": "Klubbar", "Club list": "Klubblista", "Abbreviation": "Förkortning", "Home town": "Hemort", "Is it the same club?": "Är det samma klubb?",
  "Merge into": "Slå ihop till", "competitors were moved from": "tävlande flyttades från", "competitor was moved from": "tävlande flyttades från", "to": "till",
  "Change abbreviations and home towns in the program instead of in a text file. Clubs with almost the same name are shown, and can be merged: a club that is spelled in two ways is not kept apart in the draw.": "Ändra förkortning och hemort direkt i programmet i stället för i en textfil. Klubbar med nästan samma namn visas och kan slås ihop: en klubb som är stavad på två sätt hålls inte isär i lottningen.",
  "There are no clubs yet.": "Det finns inga klubbar än.",
  // reading in and writing: words of our own where the original has none in Swedish (deviation D-174)
  "Read From Directory": "Läs in filer", "Write To File": "Skriv till fil", "First line is header": "Första raden är rubrik", "Quote Character:": "Citattecken:",
  "From this screen": "Från den här skärmen", "Send in files": "Skicka in filer", "Like one in another club": "Liknar en i annan klubb", "Is": "Läge",
  "There already, skipped": "Finns, hoppas över", "There already, added again": "Finns, läggs till igen", "will be added": "läggs till", "skipped": "hoppas över",
  "Nothing is saved yet.": "Inget är sparat än.", "They are in the category ? on the tab Competitors.": "De ligger i klassen ? i fliken Tävlande.", "Add competitors": "Lägg till tävlande", "Add competitor": "Lägg till tävlande",
  "Update weights": "Uppdatera vikter", "weight does not match": "vikt stämmer inte", "weights do not match": "vikter stämmer inte", "Nothing was changed for them.": "Här är inget ändrat.",
  "In the file": "I filen", "Choose from another competition": "Välj från en annan tävling", "Press a row and then the button, or double-click the row.": "Tryck på en rad och sedan på knappen, eller dubbelklicka på raden.", "Copy the competitor": "Kopiera den tävlande",
  "Copy the whole category": "Kopiera hela klassen", "of them fought already": "av dem redan avgjorda", "The competitor is in the category ?.": "Den tävlande ligger i klassen ?.", "The competitor is in the category ? with the weight.": "Den tävlande ligger i klassen ? och vikten följde med.", "Nobody was added": "Inget lades till",
  "The column for the last name or the first name is missing in every line. Check the columns and the column separator.": "Kolumnen för efternamn eller namn saknas på varje rad. Kontrollera kolumnerna och kolumnseparatorn.", "Nothing was read": "Inget lästes in", "The files are read": "Filerna är inlästa", "weight changed": "vikt ändrad",
  "weights changed": "vikter ändrade", "Added to the category _NEW": "Tillagda i klassen _NEW", "No new competitor was added.": "Ingen ny tävlande lades till.", "without a number, an ID or a name were skipped": "utan nummer, ID eller namn hoppades över",
  "Not in the competition. Add?": "Finns inte i tävlingen. Ska den läggas till?", "Add all": "Lägg till alla", "Skip": "Hoppa över", "copied": "har kopierats",
  "New": "Ny", "Add": "Lägg till", "Close": "Stäng", "Here": "Här",
  "matches": "matcher", "Show before import": "Visa före import", "When everybody from another competition or a text file is added, a list is shown first: who is new, who is there already, and who has the same name as someone in another club.": "När alla från en annan tävling eller en textfil läggs till visas först en lista: vilka som är nya, vilka som redan finns och vilka som heter som någon i en annan klubb.", "Competitors added": "Tävlande tillagda",
  "Weights updated": "Vikter uppdaterade", "Competitor copied": "Tävlande kopierad", "Category copied": "Klass kopierad", "JSON read": "JSON inläst",
  "Competitor exists": "Tävlande fanns redan", "The draw has someone who is not in the category": "Lottningen har någon som inte finns i klassen",
  // the results on the web (deviation D-79)
  // the properties
  // teams
  "New": "Ny", "is added": "har lagts till", "Change competitor": "Byt tävlande", "There are no weight classes": "Det finns inga viktklasser", "A category with teams cannot be copied": "En lagklass kan inte kopieras",
  "Draw was done from categories": "Lottat bland klasserna", "Drawn category:": "Lottad klass:", "Easier teams": "Enklare lag",
  "The window for a new team is emptied after every team. When somebody is changed in a match, those in the same team come first.": "Fönstret för nya lag töms efter varje lag. När någon byts i en match visas lagets egna tävlande först.",
  "Explain the rules": "Förklara reglerna", "In the properties of the competition there is a question mark at the rules of 2017, 2018 and 2025. It tells what they mean in the program.": "I tävlingens egenskaper finns ett frågetecken vid reglerna 2017, 2018 och 2025. Det berättar vad de innebär i programmet.",
  "There is no yuko.": "Yuko finns inte.", "There is yuko.": "Yuko finns.", "Two waza-ari make an ippon.": "Två waza-ari blir ippon.", "Two waza-ari do not make an ippon.": "Två waza-ari blir inte ippon.",
  "A hold: waza-ari after 10 seconds, ippon after 20.": "Fasthållning: waza-ari efter 10 sekunder, ippon efter 20.", "A hold: waza-ari after 10 seconds, ippon after 20. It ends at waza-ari for the one who already has one.": "Fasthållning: waza-ari efter 10 sekunder, ippon efter 20. Den avslutas vid waza-ari för den som redan har en.",
  "A hold: yuko after 5 seconds, waza-ari after 10, ippon after 20. It ends at waza-ari for the one who already has one.": "Fasthållning: yuko efter 5 sekunder, waza-ari efter 10, ippon efter 20. Den avslutas vid waza-ari för den som redan har en.",
  "The clock counts leg grabs. Each of them is a shido too, and the second one loses the match.": "Klockan räknar bengrepp. Varje bengrepp är också en shido, och den som gör ett andra förlorar matchen.", "The third shido loses the match.": "Den som får en tredje shido förlorar matchen.", "Fewer shido does not win a match.": "Färre shido ger inte vinst.",
  "When the scores are equal, the one with fewer shido wins. In golden score, the one who gets a shido and then has the most loses at once.": "Vid lika poäng vinner den som har färst shido. I golden score förlorar den som får en shido och då har flest direkt.",
  "The time a category takes is estimated to be a sixth longer.": "Tiden för en klass beräknas bli en sjättedel längre.",
  "The times of a hold are set for each age group, under Categories, Properties. Reset to Defaults there gives those of the year. Up to 10 years they are always 5, 10 and 15 seconds.": "Tiderna för fasthållning ställs in för varje åldersgrupp, under Kategorier, Egenskaper. Återställ standard där ger årets tider. Upp till 10 år är de alltid 5, 10 och 15 sekunder.",
  "The clock has a choice of rules of its own, in its menu. Choose the same year there.": "Klockan har ett eget val av regler i sin meny. Välj samma år där.",
  "Date format:": "Datumformat:", "Rules": "Regler", "Team event": "Lagtävling", "Color": "Färg", "Show Colors": "Visa färger", "Init Colors": "Initiera färger", "New age group": "Ny åldersgrupp",
  "Seeded don't get automatic byes:": "Seedade får inte automatisk walkover:", "Use the first places only:": "Använd bara de första platserna:", "2017 Rules:": "2017 regler:", "2018 Rules:": "2018 regler:", "2025 Rules:": "2025 regler:", "Use configuration 2:": "Använd inställning 2:",
  "Ippon value:": "Ippon värde:", "Waza-ari value:": "Waza-ari värde:", "Yuko value:": "Yuko värde:", "Hantei value:": "Hantei värde:", "Secondary settings to be used with category definitions.": "Andra inställningar, för de klasser som använder inställning 2.",
  "Resolve 3-way ties by score type:": "Skilj lika poängtal med typ av poäng:", "Tie-breaker draw is Golden Score:": "Avgörande omlottad match är Golden Score:", "Mix pool matches into rounds:": "Blanda poolmatcher i omgångarna:", "Switch gis in 'Best of 3' draws:": "Byt dräkt i Bäst av 3:", "Keep loser's points": "Behåll förlorarens poäng",
  "Add extra match in teams points tie:": "Lägg till en extra match vid lika i lag:", "Only wins count, ignore match points:": "Bara vinster räknas, inte matchpoäng:", "The first team reaching the majority\nof wins is declared the winner.\nThe remaining contests will not be fought:": "Det lag som först når majoritet\nav vinster har vunnit.\nResten av matcherna körs inte:",
  "The athletes in the drawn category will\nrefight a golden score contest:": "De tävlande i den lottade klassen\nmöts igen i Golden Score:", "Draw for extra match is done from\nall categories regardless\nif the team has a player or not:": "Extra matchen lottas bland alla klasser,\näven om laget saknar en tävlande:", "Yes": "Ja", "No": "Nej",
  "'Switch gis in Best of 3 draws:' can only be changed if 'Best of 3' draw(s) don't exist.": "Byt dräkt i Bäst av 3 kan bara ändras när ingen klass är lottad som Bäst av 3. Resten är sparat.", "Not a value that can be used": "Värdet går inte att använda", "The time is not right": "Tiden är inte rätt", "The name is too long": "Namnet är för långt", "No room for more age groups": "Det får inte plats fler åldersgrupper", "Edit": "Redigera", "Save it first.": "Spara den först.",
  "Show the results on the web": "Visa resultat på nätet",
  "The competition is shown at an address at CompDesk while it goes on. Nothing is sent before you have chosen what is shown and pressed Publish.": "Tävlingen visas på en adress hos CompDesk medan den pågår. Inget skickas förrän ni har valt vad som ska synas och tryckt på Publicera.",
  "Show on the web": "Visa på nätet", "Now Show on the web... is in the menu Results.": "Nu finns Visa på nätet... i menyn Resultat.", "Open it": "Öppna den", "Account": "Konto", "Look": "Utseende", "Publish": "Publicera",
  "Prepare": "Förbered", "Continue": "Fortsätt", "Back": "Tillbaka", "Wait...": "Vänta...", "Try again": "Försök igen", "Mail address": "Mejladress", "Code": "Kod", "Send the code": "Skicka koden",
  "Six digits from the mail": "Sex siffror från mejlet", "Another address": "En annan adress",
  "CompDesk sends a code to it. The competition is not sent anywhere yet.": "CompDesk skickar en kod dit. Tävlingen skickas inte någonstans än.",
  "We accept CompDesk's terms and the data processing agreement.": "Vi godkänner CompDesks villkor och personuppgiftsbiträdesavtalet.", "Terms": "Villkor", "Data processing agreement": "Personuppgiftsbiträdesavtal",
  "Privacy": "Integritet", "Club or association": "Klubb eller förening", "Only the first time.": "Bara första gången.", "Accept the terms to go on": "Godkänn villkoren för att fortsätta",
  "This address cannot publish for a club. Write to CompDesk if that is wrong.": "Adressen kan inte publicera för någon klubb. Skriv till CompDesk om det är fel.",
  "The competitions at CompDesk could not be read.": "Tävlingarna hos CompDesk kunde inte läsas.", "It is run at CompDesk, and cannot be shown from here.": "Den körs i CompDesk och kan inte visas härifrån.",
  "It is shown from the hall already.": "Den visas redan från hallen.", "No, make a new one": "Nej, gör en ny", "Is it one of these?": "Är det någon av de här?",
  "You have these at CompDesk on the same day.": "Ni har de här hos CompDesk samma dag.", "What may the audience see?": "Vad ska publiken få se?", "The next matches on every mat": "Nästa matcher på varje matta",
  "Brackets and pools": "Tävlingsträd", "In the list of competitions on live.compdesk.app": "I listan över tävlingar på live.compdesk.app", "Children under %d": "Barn under %d år", "Only the first name": "Bara förnamn",
  "The whole name": "Hela namnet", "No name": "Inget namn",
  "Whoever has no year of birth is shown as a child. The limits under Results, GDPR count too, and the strictest one is used.": "Den som saknar födelseår visas som barn. Gränserna under Resultat, GDPR gäller också, och den strängaste används.",
  "Choose which competition it is": "Välj vilken tävling det är", "Choose something to show": "Välj något att visa", "How is the page to look?": "Hur ska sidan se ut?", "The standard pages": "Standardsidorna",
  "As JudoShiai makes them. Coming later.": "Som JudoShiai gör dem. Kommer senare.", "CompDesk's live page": "CompDesks livesida",
  // deviation D-80
  "As JudoShiai makes them. Without grade, country and the coaches' page.": "Som JudoShiai gör dem. Utan grad, land och coachsidan.", "You can change it at any time. Whoever has the old address is sent on to the new one.": "Ni kan byta när som helst. Den som har den gamla adressen skickas vidare till den nya.",
  "The standard pages cannot be chosen right now": "Standardsidorna går inte att välja just nu", "CompDesk's terms have changed since the page was published.": "CompDesks villkor har ändrats sedan sidan publicerades.",
  "Made for the phone.": "Gjord för mobilen.",
  "We organise the competition and let CompDesk show competitors and results for it.": "Vi arrangerar tävlingen och låter CompDesk visa deltagare och resultat för den.",
  "Send from here instead. Close the other program first.": "Skicka härifrån i stället. Stäng det andra programmet först.", "We look at your club": "Vi tittar på er klubb",
  "is new to us and has to be approved before the page can be published. We write to your mail when it is done. You can prepare everything and look at the page now.": "är ny hos oss och måste godkännas innan sidan kan publiceras. Vi skriver till er mejl när det är klart. Ni kan förbereda allt och titta på sidan redan nu.",
  "Read all of it": "Läs hela", "Accept the agreement to go on": "Godkänn avtalet för att fortsätta", "Another program already sends this competition": "Ett annat program skickar redan tävlingen",
  "Is this the same competition?": "Är det här samma tävling?",
  "The file has another name or date than when it was published. Nothing is sent before you have answered.": "Filen har ett annat namn eller datum än när den publicerades. Inget skickas förrän ni har svarat.",
  "Yes, it is the same": "Ja, det är samma", "No, it is a new one": "Nej, det är en ny", "of": "av", "matches are done.": "matcher är klara.", "Last sent": "Skickat senast",
  "results wait and are sent by themselves.": "resultat väntar och skickas av sig själva.", "What is new is sent by itself when the internet is back.": "Det som är nytt skickas av sig självt när internet är tillbaka.",
  "Another program sends": "Ett annat program skickar", "Another program has begun to send the same competition, so this one has stopped.": "Ett annat program har börjat skicka samma tävling, så det här har slutat.",
  "No longer connected": "Inte kopplad längre", "CompDesk no longer takes anything from this computer. Publish the competition again.": "CompDesk tar inte emot något från den här datorn längre. Publicera tävlingen igen.",
  "The competition is not shown from the hall any more. Publish it again.": "Tävlingen visas inte från hallen längre. Publicera den igen.", "Off": "Av", "The function is off.": "Funktionen är avstängd.",
  "The function is off": "Funktionen är avstängd", "Waiting for internet": "Väntar på internet", "The competition goes on as usual.": "Tävlingen fortsätter som vanligt.", "Sending": "Skickar",
  "Everything is being sent for the first time.": "Allt skickas nu första gången.", "Shown live": "Visar live", "Waits for approval": "Väntar på godkännande",
  "Your club has not been approved yet. We will write to you.": "Er klubb är inte godkänd än. Vi skriver till er.", "The audience cannot see the page. You can open it again.": "Publiken kan inte se sidan. Ni kan öppna den igen.",
  "Copy": "Kopiera", "Copied": "Kopierad", "Look at it": "Titta", "Close the page": "Stäng sidan", "Open the page": "Öppna sidan", "Send from here instead": "Skicka härifrån i stället", "Publish again": "Publicera igen",
  "categories could not be shown.": "kategorier kunde inte visas.", "Sign in to change this.": "Logga in för att ändra det här.", "This address may not change the page.": "Den här adressen får inte ändra sidan.",
  "Nothing more is sent from here, but the audience can still see the page as it was.": "Inget mer skickas härifrån, men publiken kan fortfarande se sidan som den var.", "Close it too?": "Ska den stängas också?",
  "This is a trial with made-up athletes. Nothing is sent from it.": "Det här är en provkörning med påhittade tävlande. Inget skickas från den.", "The code is wrong or too old": "Koden är fel eller för gammal",
  "You have already asked for a club. We will answer by mail.": "Ni har redan ansökt för en klubb. Vi svarar via mejl.", "The agreement has changed. Read it and accept it again.": "Avtalet har ändrats. Läs det och godkänn igen.",
  "The terms have changed. Read them and accept them again.": "Villkoren har ändrats. Läs dem och godkänn igen.", "Pages cannot be published yet": "Sidor kan inte publiceras än",
  "That competition is drawn at CompDesk and cannot be shown from here": "Den tävlingen är lottad i CompDesk och kan inte visas härifrån",
  "The competition is not shown from the hall any more": "Tävlingen visas inte från hallen längre", "No contact with CompDesk. Is the internet working?": "Ingen kontakt med CompDesk. Fungerar internet?",
  "Too many attempts. Wait a while.": "För många försök. Vänta en stund.", "Sign in first": "Logga in först", "CompDesk could not do it": "CompDesk kunde inte göra det", "Write your mail address": "Skriv er mejladress",
  "Wait, the last press is not done yet": "Vänta, det förra trycket är inte klart", "Write the name of the club and choose the country": "Skriv klubbens namn och välj land", "Choose a club": "Välj en klubb",
  "Not understood": "Gick inte att förstå", "Another competition was opened meanwhile. Start again.": "En annan tävling öppnades under tiden. Börja om.",
  "Everything has not been sent yet. Open the page when it has.": "Allt är inte skickat än. Öppna sidan när det är klart.", "The competition has not been published": "Tävlingen är inte publicerad",
  "Another program sends this competition to the web. This one has stopped sending.": "Ett annat program skickar tävlingen till nätet. Det här har slutat skicka.",
  "The results are no longer sent to the web. Open Results, Show on the web...": "Resultaten skickas inte längre till nätet. Öppna Resultat, Visa på nätet...",
  "Folder:": "Mapp:", "The folder is on the computer that runs the program, and can only be changed there.": "Mappen finns på datorn där programmet körs, och kan bara ändras där.",
  "Writing the pages...": "Skriver sidorna...", "files are written to the folder": "filer är skrivna till mappen", "They are written again when something changes.": "De skrivs om när något ändras.", "Open": "Öppna",
  "categories and": "kategorier och", "more names are hidden on the web pages. Sheets printed on paper are not changed.": "namn till döljs på webbsidorna. Blad som skrivs ut på papper ändras inte.",
  "The web pages from before are still in the folder and have not been changed. Choose Print All (Web And PDF) again.": "Webbsidorna från tidigare ligger kvar i mappen och är inte ändrade. Välj Skriv ut alla (Web och PDF) igen.",
  "There are other files in the folder. Choose another one.": "Det finns andra filer i mappen. Välj en annan.", "The folder has to be written in full": "Mappen måste skrivas med hela sökvägen", "The folder can only be changed on the computer itself": "Mappen kan bara ändras på själva datorn", "The link has to begin with https://": "Länken måste börja med https://",
  "The web pages could not be written": "Webbsidorna kunde inte skrivas", "New page with the results": "Ny resultatsida", "The web pages get a new page with results, medals and next matches, made for phones too. The link Mobile leads to it.": "Webbsidorna får en ny sida med resultat, medaljer och nästa matcher, gjord även för mobilen. Länken Mobile leder dit.",
  // the scale, deviations D-110 to D-116. The first ones are JudoShiai's, which it has no Swedish for.
  "Scale Correction Table": "Rättelsetabell för vågen", "No manual edit": "Ingen manuell ändring", "Automatic send": "Automatisk sändning", "Print label": "Skriv ut etikett", "No margins": "Inga marginaler", "Fit page": "Anpassa till sidan",
  "Corrected:": "Korrigerad:", "Id:": "Id:", "Used now": "Används nu", "No template": "Ingen mall", "Choose a file": "Välj en fil",
  "That is not an SVG file, or there is a script in it": "Det är ingen SVG-fil, eller så finns det ett skript i den", "There is no room for that file": "Filen får inte plats",
  "The label could not be printed. Choose another template.": "Etiketten kunde inte skrivas ut. Välj en annan mall.",
  "That is not the name of a serial port. On Windows it is COM1, COM2 and so on, on Linux /dev/ttyUSB0 or /dev/ttyS0.": "Det är inte namnet på en serieport. I Windows heter de COM1, COM2 och så vidare, i Linux /dev/ttyUSB0 eller /dev/ttyS0.",
  "The scale can only be chosen on the computer it is connected to, or with the password if there is one.": "Vågen kan bara väljas på datorn den är kopplad till, eller med lösenordet om det finns ett.", "The trial has no scale.": "Provkörningen har ingen våg.",
  "Write the password": "Skriv lösenordet", "Looking for the scale": "Letar efter vågen", "No contact with the scale. Is the cable in?": "Ingen kontakt med vågen. Sitter kabeln i?",
  "The port cannot be used. Another program may have it, or this user is not allowed to.": "Porten går inte att använda. Ett annat program kan ha den, eller så får den här användaren inte använda den.",
  "That port cannot be used for a scale": "Den porten går inte att använda för en våg", "Another screen uses the scale now": "En annan skärm använder vågen nu",
  "Clear the weight when the scale is empty": "Töm vikten när vågen är tom", "The weight on the button goes away when the scale shows 5 kg or less, so that the next one does not get it. What is already in the field stays.": "Vikten på knappen försvinner när vågen visar 5 kg eller mindre, så att nästa person inte får den. Det som redan står i rutan är kvar.",
  "Change competitors at the scale": "Ändra tävlande vid vågen", "A tab where a competitor can be found, corrected or added. Asks for the password, if there is one, once on each screen.": "En flik där man söker fram en tävlande, rättar uppgifter eller lägger till någon. Frågar efter lösenordet, om det finns ett, en gång på varje skärm.",
  "No answer from JudoShiai. Nothing may have been saved: look for the competitor again.": "Inget svar från JudoShiai. Det är inte säkert att något är sparat: sök fram den tävlande igen.",
  "Sent, but JudoShiai has something else. Look for the competitor again.": "Skickat, men JudoShiai har något annat. Sök fram den tävlande igen.",
  "ID / Name:": "ID / Namn:", "Extra functions": "Extra funktioner", "Search by last name": "Sök på efternamn",
  "Type the start of the last name in the ID field and choose in the list.": "Skriv början av efternamnet i fältet ID och välj i listan.",
  "Nothing extra is on: just like JudoShiai.": "Inget extra är på: precis som JudoShiai.", "Extra functions are on.": "Extra funktioner är på.",
  "Turn all off": "Stäng av alla", "Nobody found": "Ingen hittades",
  "New layout": "Ny layout", "The match that is on is the largest, then those who should get ready.": "Matchen på tur syns störst, sedan de som ska göra sig redo.",
  "Flags": "Flaggor", "The flag of the country at the name.": "Landets flagga vid namnet.",
  "Approximate time": "Ungefärlig tid", "Counted from how long the matches have taken so far.": "Räknas från hur lång tid matcherna har tagit hittills.",
  "Highlight a club": "Framhäv en klubb", "None": "Ingen", "This screen": "Den här skärmen", "The screens may use": "Skärmarna får använda",
  "The organiser has not turned on any extra functions.": "Arrangören har inte slagit på några extra funktioner.",
  "Mat": "Matta", "Winner": "Vinnare", "Now": "På tur", "Get ready": "Gör er redo", "rest": "vila", "about": "ca", "Not known yet": "Inte klart än", "No matches yet": "Inga matcher än",
  "This is done on the computer in the hall.": "Det görs på datorn i hallen.", "Not possible in this browser.": "Det går inte i den här webbläsaren.",
  "The matches of the first mat shown, as a file that is always up to date:": "Matcherna på den första mattan som visas, som en fil som alltid är aktuell:",
  "Weigh-in": "Invägning", "Info board": "Infotavla",
  // the judogi control, and the clock that waits for it (deviations D-86 and D-87)
  "ID or name:": "ID eller namn:", "left to approve": "kvar att godkänna", "Everyone is approved": "Alla är godkända",
  "Nobody has that number or name.": "Ingen med det numret eller namnet.", "Choose who it is": "Välj vem det är", "Touch the name": "Tryck på namnet",
  "Choose in the list instead of scanning, or search by name. Larger buttons, signs as well as colours, and how many are left.": "Välj i listan i stället för att skanna, eller sök på namn. Större knappar, tecken utöver färgerna och hur många som är kvar.",
  "They are the same for all the screens.": "De gäller alla skärmar.",
  "Choose the mats under Preferences. Scan or write the ID, and press OK or NOK when the name is shown.": "Välj mattorna under Inställningar. Skanna eller skriv ID och tryck OK eller NOK när namnet visas.",
  "The mark belongs to the match: the judogi is checked again before the next one. Scan again to correct a mark.": "Svaret gäller matchen: dräkten kontrolleras igen inför nästa. Skanna igen för att rätta ett svar.",
  "The right button on the matches asks for all of them again.": "Högerklicka på matcherna för att hämta alla igen.",
  "Public screen": "Publikskärm", "A choice in the menu opens the board for the audience on screen 2.": "Ett val i menyn öppnar tavlan för publiken på skärm 2.",
  "Open public screen": "Öppna publikskärm", "Press here for full screen": "Klicka här för helskärm", "This screen only shows. The clock is run in the other window.": "Skärmen visar bara. Klockan sköts i det andra fönstret.",
  "The keys do not reach the clock. Press here.": "Tangenterna når inte klockan. Klicka här.", "Open this address on the screen that the audience sees:": "Öppna den här adressen på skärmen som publiken ser:",
  "Then press the board there for full screen.": "Tryck sedan på tavlan där för helskärm.", "The browser does not let it be closed from here. Close its window.": "Webbläsaren låter den inte stängas härifrån. Stäng dess fönster.",
  "The browser stopped the window. Press Open, or allow windows from this address.": "Webbläsaren stoppade fönstret. Klicka på Öppna, eller tillåt fönster från den här adressen.",
  "The clock waits for the judogi control": "Klockan väntar på dräktkontrollen", "A match does not start until both judogi are approved. It can always be started anyway.": "Matchen startar inte förrän båda dräkterna är godkända. Den går alltid att starta ändå.",
  "The judogi has not been checked:": "Dräkten är inte kontrollerad:", "Start anyway": "Starta ändå", "Started without judogi control:": "Startad utan dräktkontroll:", "Judogi not approved": "Dräkten är inte godkänd",
  "Control panel": "Styrpanel", "Large buttons instead of the board, on tablets and phones.": "Stora knappar i stället för tavlan, på platta och mobil.",
  "New board": "Ny tavla", "Large names, shido as cards and a bar for the hold.": "Stora namn, shido som kort och en stapel för fasthållningen.",
  "Undo": "Ångra", "Takes back the last press. Ctrl+Z on a computer.": "Tar tillbaka det senaste trycket. Ctrl+Z på dator.",
  "They are the same for all the clocks.": "De gäller alla klockor.", "Which mat is this screen for?": "Vilken matta är skärmen för?",
  "Take over the clock": "Ta över klockan", "Take over": "Ta över", "Another screen runs this clock. This one follows it.": "En annan skärm styr klockan. Den här följer med.",
  "The screen that ran this clock has not been heard for a while.": "Skärmen som styrde klockan har inte hörts på ett tag.",
  "Then this screen runs the clock, from where it is now, and the other one follows.": "Då styr den här skärmen klockan, från där den är nu, och den andra följer med.",
  "Follows": "Följer", "Silent": "Tyst", "Another screen has taken over the clock.": "En annan skärm har tagit över klockan.", "Result not sent": "Resultatet är inte skickat",
  "JudoShiai has not got this result from here. Send it only if the other screen has not.": "JudoShiai har inte fått det här resultatet härifrån. Skicka det bara om den andra skärmen inte har gjort det.",
  "Send": "Skicka", "Throw away": "Kasta", "white": "vit", "blue": "blå", "to": "till", "removed": "borttagen", "hold": "fasthållning", "Hold": "Fasthållning", "against": "mot",
  "Release": "Släpp", "White holds": "Vit håller", "Blue holds": "Blå håller", "To white": "Till vit", "To blue": "Till blå", "Next match": "Nästa match",
  "Touch to start": "Tryck för att starta", "Touch to stop": "Tryck för att stoppa", "min": "min", "Technique": "Teknik", "Pin time": "Fasthållning",
  "Press a digit to give a point. Hold the finger on it, press it with the right button or hold Shift to take one away.": "Tryck på en siffra för att ge en poäng. Håll kvar fingret, högerklicka eller håll Shift för att ta bort en.",
  "Press the clock to start and stop it, and the digits below it for a hold. The question marks say who holds.": "Tryck på klockan för att starta och stoppa, och på siffrorna under den för en fasthållning. Frågetecknen säger vem som håller.",
  "Keys: Space clock, Enter hold, up and down who holds, F1 to F4 the first, F5 to F8 the second, 0 next match, 9 golden score, Ctrl+M hides the menu.": "Tangenter: mellanslag klockan, Enter fasthållning, upp och ner vem som håller, F1 till F4 den första, F5 till F8 den andra, 0 nästa match, 9 golden score, Ctrl+M döljer menyn.", "Hide the menu: Ctrl+M, or touch the name of a mat.": "Dölj menyn: Ctrl+M, eller tryck på mattans namn.",
  "Round": "Omgång", "Round Robin": "Poolmatch", "Repechage": "Återkval", "Silver medal match": "Silvermatch", "At most eight are shown. Type more letters.": "Högst åtta visas. Skriv fler bokstäver.",
  "The category is on now and cannot be moved": "Kategorin pågår och kan inte flyttas", "Delayed": "Fördröjd", "categories drawn": "kategorier lottade", "Cannot be drawn by this program yet": "Kan inte lottas av det här programmet än", "This drawing can only be made in JudoShiai, so it is not removed here": "Den här lottningen kan bara göras i JudoShiai, så den tas inte bort här", "Nothing to draw": "Det finns inget att lotta", "Place to one Tatami": "Placera på en matta", "Place to %d Tatamis": "Placera på %d mattor", "Three-way tie detected!": "Tre står lika!", "Tie-breaker draw is Golden Score!": "Omlottningen avgörs med golden score!", "Not built yet.": "Inte byggt än.", "No competition is open": "Ingen tävling är öppen", "Type a last name": "Skriv ett efternamn",
  "Last name is missing": "Efternamn saknas", "saved": "sparad", "moved to": "flyttad till",
  "No such category": "Kategorin finns inte", "The competitor is no longer there": "Den tävlande finns inte längre", "Matches exist. Undo the drawing first.": "Det finns matcher. Ta bort lottningen först.",
  "The name is missing": "Namnet saknas", "No such system": "Systemet finns inte", "No such file": "Filen finns inte",
  "No room for more categories": "Det får inte plats fler kategorier", "No room for more competitors": "Det får inte plats fler tävlande", "Not saved": "Inte sparat",
  "The date is not right": "Datumet är inte rätt", "The number of mats is not right": "Antalet mattor är inte rätt", "Cannot move": "Kan inte flytta",
  "JudoShiai is running on this computer. Close it first.": "JudoShiai är igång på den här datorn. Stäng det först.", "The file cannot be opened": "Filen kan inte öppnas", "The file cannot be read": "Filen kan inte läsas",
  "Opened": "Öppnad", "Closed": "Stängd", "Weight not saved": "Vikten är inte sparad", "Judogi control not saved": "Dräktkontrollen är inte sparad",
  "The file was changed by another program and has been read again": "Filen ändrades av ett annat program och har lästs in igen", "Send in a file": "Skicka in en fil", "The files are in the program's folder on the computer in the hall. From another computer or tablet you can send in a file.": "Filerna ligger i programmets mapp på halldatorn. Från en annan dator eller platta kan du skicka in en fil.",
  "There are no files here yet.": "Det finns inga filer här än.", "the rules change when you press OK. The ages and weights are reset under Categories, Properties.": "reglerna ändras när du trycker OK. Åldrar och vikter återställs under Kategorier, Egenskaper.", "Apply": "Verkställ", "Not built yet: changing them one by one.": "Inte byggt än: att ändra dem en och en.", "Add up golden scores": "Lägg ihop golden score", "The time of a match with several golden scores is all of it, not only the last one.": "Tiden för en match med flera golden score är hela tiden, inte bara den sista.",
  "Close the competition? Then JudoShiai can open the file.": "Stänga tävlingen? Då kan JudoShiai öppna filen.", "without a weight removed. They can be restored.": "utan vikt togs bort. De kan återställas.", "removed. They can be restored.": "borttagna. De kan återställas.",
  "restored": "återställda", "Nobody to restore": "Ingen att återställa", "Delete those who are removed for good?": "Ta bort de borttagna för alltid?",
  "deleted": "raderade", "empty categories removed": "tomma kategorier borttagna", "got a category": "fick en kategori",
  "Not changed": "Inte ändrade", "Print": "Skriv ut", "Remove Competitors": "Ta bort tävlande", "Move Competitors to Category": "Flytta tävlande till kategori", "Extra functions...": "Extra funktioner...", "Search bar and filter": "Sökrad och filter",
  "Search name, club, country and category while typing, and show only those without a weight.": "Sök på namn, klubb, land och kategori medan du skriver, och visa bara dem som saknar vikt.", "Count the weighed": "Räkna vägda", "Every category shows how many are weighed.": "Varje kategori visar hur många som är vägda.",
  "Moved": "Flyttad",
  "Rest time in Matches": "Vilotid i Matcher", "The time that is left of the rest is counted down at the next match on each mat.": "Den tid som är kvar av vilan räknas ned vid nästa match på varje matta.",
  "The browser stopped the new window. Allow it and try again.": "Webbläsaren stoppade det nya fönstret. Tillåt det och försök igen.", "Page Size": "Pappersstorlek", "Schedule": "Tidtabell",
  "Accreditation cards": "Ackrediteringskort", "Medals": "Medaljer", "GDPR": "GDPR",
  "Move to": "Flytta till", "Place": "Plats", "Sec": "Sek", "Another match has been fought since": "En annan match har gått sedan dess", "The category has changed. Start again.": "Kategorin har ändrats. Börja om.", "The match cannot be moved there": "Matchen kan inte flyttas dit", "No such match": "Matchen finns inte", "The score is not right": "Poängen är inte rätt", "The time is not right": "Tiden är inte rätt", "The system of this category cannot be run yet": "Systemet för den här kategorin kan inte köras än",
  "Placing": "Placering", "Placing in a column of its own": "Placering i egen kolumn", "The place is shown in a column that can be sorted, not after the last name.": "Placeringen visas i en kolumn som går att sortera, i stället för efter efternamnet.",
  "Right category at the weigh-in": "Rätt kategori vid invägningen", "The scale asks when a weight is not right for the category: move or stay. The list gets a column that shows who is weighed right, who has moved and who has to. Everyone who has moved is remembered, with from where, to where and when.": "Vågen frågar när en vikt inte stämmer med kategorin: flytta eller stanna. Listan får en kolumn som visar vilka som är rätt vägda, vilka som har flyttats och vilka som måste flyttas. Alla flyttar sparas, med varifrån, vart och när.", "Status": "Status", "Weighed, right category": "Vägd, rätt kategori", "Wrong weight for the category": "Fel vikt för kategorin", "Not weighed": "Inte vägd", "Weighed, but the limits of the category are not known": "Vägd, men kategorins gränser är inte kända", "Has been moved": "Har flyttats", "Has to be moved": "Behöver flyttas", "Has not been moved.": "Har inte flyttats.", "Nobody has been moved.": "Ingen har flyttats.", "Moved competitors": "Flyttade tävlande", "Name": "Namn", "When": "När", "From": "Från", "To": "Till", "Where": "Var", "stayed in": "stannade i", "The scale": "Vågen", "Main window": "Huvudprogrammet", "Right category": "Rätt kategori", "No category fits the weight": "Ingen kategori passar vikten", "Entered in": "Anmäld till", "is now in": "är nu i", "Stayed": "Stannade", "The weight is not right for the category": "Vikten stämmer inte med kategorin", "weighs": "väger", "and is in": "och är i", "The weight is saved.": "Vikten är sparad.", "over": "över", "at most": "högst", "Move to": "Flytta till", "Stay in": "Stanna i", "Right for the weight": "Rätt för vikten", "Whoever runs the competition sees it in the list and decides": "Ledningen ser det i listan och bestämmer", "Move to another category": "Flytta till en annan kategori", "drawn": "lottad", "The competitor has a match and cannot be moved until the drawing is removed.": "Den tävlande har en match och kan inte flyttas förrän lottningen är borttagen.", "The right category is drawn, so nobody can be moved to it.": "Rätt kategori är lottad, så ingen kan flyttas dit.", "The extra function is off": "Extrafunktionen är avstängd", "Someone else has changed this competitor": "Någon annan har ändrat den här tävlande", "nothing to decide": "Det finns inget att välja längre",
  "weighed": "vägda", "Search name, club, country, category": "Sök namn, klubb, land, kategori", "No weight": "Saknar vikt",
  "competitors": "tävlande", "Time": "Tid", "Class": "Klass",
  "Message": "Meddelande", "Open": "Öppna", "Log in": "Logga in",
  "Wrong password!": "Fel lösenord!", "Too many attempts. Wait a minute.": "För många försök. Vänta en minut.", "At least 6 characters": "Minst 6 tecken",
  "Write the password for the main program.": "Skriv lösenordet för huvudprogrammet.", "To use the main program from here, someone has to set a password for it on the computer in the hall: Preferences, Password.": "För att använda huvudprogrammet härifrån måste någon ange ett lösenord för det på datorn i hallen: Inställningar, Lösenord.", "Other computers, tablets and phones need it to open the main program. Leave it empty to allow only this computer.": "Andra datorer, plattor och mobiler behöver det för att öppna huvudprogrammet. Lämna det tomt för att bara tillåta den här datorn.",
  "Double click a row to open it, or touch it on a tablet or phone. The right button, or a finger held on the row, gives more to choose from. Everything is saved at once.": "Dubbelklicka på en rad för att öppna den, eller tryck på den på platta och mobil. Högerknappen, eller fingret kvar på raden, ger fler val. Allt sparas direkt.", "already exists!": "finns redan!", "Remove drawing first": "Ta bort lottningen först",
  // the backups, the check and the log, deviations D-143 to D-150
  "The folder can only be changed on the computer itself": "Mappen kan bara ändras på datorn själv", "Gender": "Kön", "Highest age": "Högsta ålder", "Id": "Id",
  "Cannot save the backup": "Kan inte spara säkerhetskopian", "Cannot save the backup.": "Kan inte spara säkerhetskopian.", "The folder does not answer": "Mappen svarar inte.",
  "The folder is not there. Is the memory stick in?": "Mappen finns inte. Sitter USB-minnet i?", "The folder cannot be written to, or it is full": "Det går inte att skriva i mappen, eller så är den full.",
  "The backups work again": "Säkerhetskopiorna fungerar igen", "Not in the trial": "Inte i provkörningen",
  "This is a trial with made-up athletes. Nothing is saved.": "Det här är en provkörning med påhittade tävlande. Inget sparas.", "The whole path of the folder is needed": "Mappen måste skrivas med hela sökvägen",
  "There is no such folder": "Mappen finns inte", "The backups are off": "Säkerhetskopiorna är avstängda", "The backups are on": "Säkerhetskopiorna är på",
  "The program then only saves a copy when the competition is opened.": "Programmet sparar då bara en kopia när tävlingen öppnas.", "Ready": "Redo",
  "The first copy is saved when you press OK.": "Den första kopian sparas när du trycker OK.", "The last copy was saved": "Senaste kopian sparades",
  "No copy has been saved since the program started.": "Ingen kopia har sparats sedan programmet startade.", "It is tried again by itself.": "Nya försök görs av sig själva.", "The last copy": "Senaste kopian",
  "The latest 15 are in the folder.": "De 15 senaste finns i mappen.", "Up": "Upp", "Memory stick": "USB-minne", "free": "ledigt", "Documents": "Dokument", "Desktop": "Skrivbord",
  "There are no folders in it.": "Det finns inga mappar i den.", "Choose a folder": "Välj en mapp",
  "The folder is on the computer that runs the program, and can only be chosen there.": "Mappen finns på datorn där programmet körs, och kan bara väljas där.",
  "Category %s: seeding %s defined %s times.": "Kategori %s: seedning %s angiven %s gånger.", "Club %s: seeding %s defined %s times.": "Klubb %s: seedning %s angiven %s gånger.",
  "Category %s is not defined.": "Kategori %s är inte definierad.", "Category typing errors:": "Skrivfel i kategorier:", "Competitor profile different for same Judo Association ID:": "Olika uppgifter för samma ID:",
  "Corrupted category data:": "Skadad kategoridata:", "Suspicious draws that are not balanced:": "Misstänkt ojämna lottningar:",
  "Too many competitors from %s (%s) %s in category %s": "För många tävlande från %s (%s) %s i kategori %s", "club": "klubb", "country": "land", "in Pool": "i pool",
  "in group %s of %s versus %s competitor groupings": "i grupp %s av %s mot %s tävlande", "One warning.": "En varning.", "%d warnings.": "%d varningar.", "Extended log": "Utökad logg",
  "Everything that is changed is written down: from what to what, in which program and on which screen. With search, filters and sorting, on the tab Log.": "Allt som ändras antecknas: från vad till vad, i vilket program och på vilken skärm. Med sök, filter och sortering, på fliken Logg.",
  "Open from the check": "Öppna från kontrollen", "In Validate Database, press a warning to open the competitor.": "Tryck på en varning i Validera databas för att öppna den tävlande.",
  "Search name, category, club, screen": "Sök namn, kategori, klubb, skärm", "All programs": "Alla program", "All mats": "Alla mattor", "All events": "Alla händelser", "Show all": "Visa alla", "Source": "Källa",
  "Change": "Ändring", "changes": "ändringar", "Show more": "Visa fler", "The computer in the hall": "Datorn i hallen", "Main program": "Huvudprogrammet", "Scale": "Våg", "Clock": "Klocka", "Judogi control": "Dräktkontroll",
  "Another program": "Ett annat program", "Result": "Resultat", "Order": "Ordning", "Judogi": "Dräkt", "Settings": "Inställning", "Error": "Fel", "on": "på", "off": "av", "opened": "öppnad", "closed": "stängd", "new": "ny",
  "another competitor": "annan tävlande", "added": "tillagd", "deleted for good": "raderade för alltid", "drawn again": "lottad igen", "the drawing was removed": "lottningen borttagen", "points": "resultat", "delayed": "försenad",
  "no longer delayed": "inte längre försenad", "matches moved to another tatami": "matcher flyttade till ett annat matchområde", "the order of matches": "matchernas ordning, antal flyttade", "Hide name": "Dölj namn",
  "Coach Id": "Tränar-id", "System": "System", "Control": "Kontroll", "Result not saved": "Resultatet är inte sparat", "Colors": "Färger", "CatOpts": "Val för kategorier", "brought back": "återställd",
  // several main programs, deviations D-151 to D-154
  "Several main programs": "Flera huvudprogram", "Connect to the main computer": "Anslut till huvuddator", "Connected computers": "Anslutna datorer", "The main computer": "Huvuddatorn",
  "Several computers work in the same competition at the same time. One of them is the main computer and has the file. The others show the same, and what is done there is saved on the main computer. Every connected computer also gets the copies, so that it can take over if the main computer stops. That never happens by itself.": "Flera datorer arbetar i samma tävling samtidigt. En av dem är huvuddator och har filen. De andra visar samma sak, och det man gör där sparas på huvuddatorn. Varje ansluten dator får också kopiorna, så att den kan ta över om huvuddatorn strular. Det sker aldrig av sig självt.",
  "Address:": "Adress:", "Password:": "Lösenord:", "This computer then shows the competition of the main computer. What you do here is saved there.": "Den här datorn visar då huvuddatorns tävling. Det du gör här sparas där.",
  "The competition that is open here is closed. Its file stays.": "Tävlingen som är öppen här stängs. Filen finns kvar.", "The password is the one chosen on the main computer under Preferences, Password.": "Lösenordet är det som har valts på huvuddatorn under Inställningar, Lösenord.",
  "Connect": "Anslut", "Disconnect": "Koppla från", "Connected to %s": "Ansluten till %s", "It is the same competition.": "Det är samma tävling.", "The latest copy came here %s.": "Senaste kopian hit: %s.", "No copy has come here yet.": "Ingen kopia har kommit hit än.",
  "%s has not answered since %s": "%s svarar inte sedan %s", "%s does not answer": "%s svarar inte", "You can look at what has been shown, but not change.": "Det går att titta på det som redan har visats, men inte ändra.", "The latest copy is from %s.": "Senaste kopian är från %s.",
  "%s has no competition open": "%s har ingen tävling öppen", "%s runs the competition now": "%s kör tävlingen nu", "%s wants the password again": "%s vill ha lösenordet igen", "Write the password again": "Skriv lösenordet igen",
  "Take over": "Ta över", "Take over the competition?": "Ta över tävlingen?", "Only do it if %s has stopped. If both run you get two different competitions.": "Gör det bara om %s har stannat. Är båda igång får ni två olika tävlingar.", "%s is turned off": "%s är avstängd",
  "The password of %s is then the password here too.": "Lösenordet för %s gäller sedan här också.", "This computer runs the competition": "Den här datorn kör tävlingen",
  "Opened from the copy of %s. Compare with the protocols at the mats: results after that time may have to be written in.": "Öppnad från kopian %s. Jämför med protokollen vid mattorna: resultat efter den tiden kan behöva skrivas in.",
  "Screens that had opened pages from %s have to open them from here": "Skärmar som hade öppnat sidor från %s måste öppna dem härifrån", "JudoTimer and JudoWeight find this computer by themselves. Start them again if they do not.": "JudoTimer och JudoWeight hittar hit själva. Starta om dem om de inte gör det.",
  "Results on the web have to be turned on again here.": "Resultaten på nätet måste slås på igen härifrån.",
  "Connected computers: %s": "Anslutna datorer: %s", "%s works in the same competition and has the latest copy, %s.": "%s arbetar i samma tävling och har senaste kopian, %s.", "%s works in the same competition and is getting a copy.": "%s arbetar i samma tävling och får just en kopia.", "%s does not answer. Its copy is from %s.": "%s svarar inte. Dess kopia är från %s.",
  "The only file is here. Everything done on the other computers is saved here.": "Här finns den enda filen. Allt som görs på de andra datorerna sparas här.", "Nobody is connected.": "Ingen är ansluten.",
  "On the other computer choose Tournament, Connect to the main computer, and write this address": "Välj Tävling, Anslut till huvuddator på den andra datorn, och skriv den här adressen", "Choose a password first: Preferences, Password.": "Välj ett lösenord först: Inställningar, Lösenord.",
  "Start this program with --lan first: the other computers have to reach it": "Starta det här programmet med --lan först: de andra datorerna måste kunna nå det", "%s has taken over the competition": "%s har tagit över tävlingen",
  "The competition is closed here, so that there is only one. The file %s is still here, but it may lack what was done afterwards.": "Tävlingen är stängd här, så att det bara finns en. Filen %s finns kvar, men den kan sakna det som gjordes efteråt.", "Connect to %s": "Anslut till %s", "Show": "Visa",
  "That is done on the main computer": "Det görs på huvuddatorn", "This is done on the computer itself": "Det görs på datorn själv", "Another computer runs this competition now": "En annan dator kör den här tävlingen nu", "No competition is open there": "Ingen tävling är öppen där",
  "That is this computer": "Det är den här datorn", "Several main programs is not turned on there": "Flera huvudprogram är inte påslaget där", "The program there was started without --lan": "Programmet där startades utan --lan",
  "That computer is itself connected to another one": "Den datorn är själv ansluten till en annan", "The computers do not have the same version of the program": "Datorerna har inte samma version av programmet", "Write the address of the main computer": "Skriv huvuddatorns adress",
  "There is no computer with that address": "Det finns ingen dator med den adressen", "There is no JudoShiaiGO that can be connected to at that address": "Det finns inget JudoShiaiGO att ansluta till på den adressen", "No contact with that address": "Ingen kontakt med den adressen",
  "Choose a password on the main computer first: Preferences, Password": "Välj först ett lösenord på huvuddatorn: Inställningar, Lösenord", "There is no copy of the competition here": "Det finns ingen kopia av tävlingen här",
  "The main computer still runs the competition. Close it there first.": "Huvuddatorn kör fortfarande tävlingen. Stäng den där först.", "No contact with the main computer. Nothing was changed.": "Ingen kontakt med huvuddatorn. Inget ändrades.",
  "The main computer did not answer. Look if it was saved.": "Huvuddatorn svarade inte. Titta efter om det sparades.", "What was saved here just before may be missing on %s. Compare with the protocols at the mats.": "Det som sparades här strax innan kan saknas på %s. Jämför med protokollen vid mattorna.",
  "This file is older than the competition on another computer": "Den här filen är äldre än tävlingen på en annan dator", "Open the older file?": "Öppna den äldre filen?", "%s lacks what was done on %s after it took over the competition.": "%s saknar det som gjordes på %s efter att den tog över tävlingen.",
  "Connect to %s instead, or open the file there, if you can.": "Anslut hellre till %s, eller öppna filen där, om det går.", "Go on with the older file": "Fortsätt med den äldre filen", "Taken over from": "Övertagen från", "taken over": "övertagen", "connected": "ansluten" } };
// JudoShiai's own words only: English where it has no translation.
export const own = (text) => lang.texts[text] ?? text;
export const _ = (text) => lang.texts[text] ?? ours[lang.code]?.[text] ?? text;
// A system in a list, where one's own has the name that is written in its file. The stars are not in the original's own words.
export const system = ({ name, table }) => table ? name : _(name) === name && name.startsWith("* ") ? `* ${_(name.slice(2, -2))} *` : _(name);
// The words on the sheets. deviation D-48: in the language of the screen.
export const sheetText = (text) => lang.sheet[text] ?? text;
export async function send(path, body) {
  const r = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  return { ok: r.ok, ...(await r.json().catch(() => ({}))) };
}

/* the settings of the computer in the hall, the same for all the pages */
export const settings = {};
export async function load() {
  Object.assign(settings, await fetch("settings").then((r) => r.json()).catch(() => ({})));
  $("trial").hidden = !settings.demo;
}
let rev = 0;
export function follow(now, then) { // someone changed them on another page
  if (now === rev) return;
  rev = now;
  load().then(then);
}

/* the lamp */
export function lamp(is, waiting = 0) {
  $("lamp").dataset.is = is;
  $("queue").textContent = waiting > 0 ? waiting : "";
  const say = { ok: "Connected to JudoShiai", wait: "Looking for JudoShiai, or waiting for its answer", down: "No contact with JudoShiai" }[is];
  $("lamp").title = say;
  $("lamp").setAttribute("aria-label", say + (waiting ? ` (${waiting})` : ""));
}

/* What the server says, all the time. It speaks every five seconds: silence means this screen has lost
   it, whatever the lamp said. */
// deviation D-03
export function listen(address, show, lost) {
  let events, heard = 0;
  const start = () => {
    events?.close();
    heard = Date.now();
    events = new EventSource(address);
    events.onmessage = (e) => { heard = Date.now(); show(JSON.parse(e.data)); };
    events.onerror = lost;
  };
  setInterval(() => { if (Date.now() - heard > 12000) { lost(); start(); } }, 2000);
  document.addEventListener("visibilitychange", () => { if (!document.hidden && Date.now() - heard > 6000) { lost(); start(); } });
  start();
}

/* menus. An item is [text, what it does, ticked, one of several, key] */
const BAR = [...document.querySelectorAll("nav button[aria-haspopup=menu]")].map((b) => b.id);
let menus = {};
export function setMenus(m) { menus = m; }
export const notYet = (title) => box(title, [make("p", { textContent: _("Not built yet.") })]);
export function closeMenu() {
  $("menu").hidden = true;
  for (const b of BAR) $(b).setAttribute("aria-expanded", "false");
}
async function openMenu(id) {
  const was = !$("menu").hidden && $(id).getAttribute("aria-expanded") === "true";
  closeMenu();
  if (was) return;
  await load();
  const at = $(id).getBoundingClientRect();
  $(id).setAttribute("aria-expanded", "true");
  showMenu(menus[id](), document.dir === "rtl" ? innerWidth - at.right : at.left, at.bottom, innerHeight - at.bottom - 4);
}
// showMenu puts it this far from the side where lines start. Without a height it moves up to fit.
export function showMenu(items, side, top, height) {
  $("menu").replaceChildren(...items.map((item) => {
    if (!item) return make("hr");
    const [text, act, checked, one, key] = item;
    const tick = checked !== undefined;
    return make("button", { textContent: text, className: act.later ? "later" : "", aria: { role: tick ? (one ? "menuitemradio" : "menuitemcheckbox") : "menuitem", ...(tick ? { "aria-checked": String(!!checked) } : {}) },
      onclick: () => { closeMenu(); act(); } }, ...(key ? [make("kbd", { textContent: key })] : []));
  }));
  const m = $("menu");
  m.style.maxHeight = `${height ?? innerHeight - 8}px`;
  m.style.insetInlineStart = "0";
  m.hidden = false;
  if (!height) top = Math.max(4, Math.min(top, innerHeight - m.offsetHeight - 4));
  m.style.top = `${top + scrollY}px`;
  m.style.insetInlineStart = `${Math.max(0, Math.min(side, document.documentElement.clientWidth - m.offsetWidth - 2))}px`;
  m.querySelector("button").focus({ preventScroll: true });
}
for (const id of BAR) $(id).onclick = () => openMenu(id);
document.addEventListener("pointerdown", (e) => { if (!e.target.closest("#menu,nav button[aria-haspopup=menu]")) closeMenu(); });
document.addEventListener("keydown", (e) => {
  if ($("menu").hidden) return;
  const all = [...$("menu").querySelectorAll("button")], at = all.indexOf(document.activeElement);
  if (e.key === "Escape") closeMenu();
  else if (e.key === "ArrowDown") all[(at + 1) % all.length].focus();
  else if (e.key === "ArrowUp") all.at(at - 1).focus();
  else return;
  e.preventDefault();
});

/* dialogs. ok gives a text when something is wrong, then the dialog stays */
let onOK = null;
export function box(title, body, ok = null) {
  $("box-title").textContent = title;
  $("box-body").replaceChildren(...body);
  $("box-note").textContent = "";
  $("box-cancel").hidden = !ok;
  $("box-ok").hidden = false;
  $("box-extra").hidden = true;
  onOK = ok;
  if (!$("box").open) $("box").showModal();
}
$("box").querySelector("form").addEventListener("submit", async (e) => {
  if (e.submitter?.value === "cancel" || !onOK) return;
  e.preventDefault();
  const wrong = await onOK().catch(() => "No contact");
  if (wrong) $("box-note").textContent = wrong;
  else $("box").close();
});
// Enter would press the first button, and that is Cancel.
$("box").addEventListener("keydown", (e) => {
  if (e.key !== "Enter" || e.target.tagName !== "INPUT") return;
  e.preventDefault();
  if (!$("box-ok").hidden) $("box-ok").click();
});
export const field = (label, props = {}) => {
  const input = make("input", { autocomplete: "off", ...props });
  return [input, make("label", { className: "row" }, make("span", { textContent: label }), input)];
};
/* language */
$("lang").onclick = () => {
  box(_("Language"), [make("div", { className: "langs" }, ...langs.map((l) => make("button", { type: "button", lang: l.code.replace("_", "-"), onclick: () => { $("box").close(); speak(l); } }, make("img", { src: `flags/${l.flag}.png`, alt: "" }), l.own)))]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
};
let texts = {}, spoken = () => {};
export function speak(l) {
  lang = l;
  store(localStorage, "language", l.code);
  document.documentElement.lang = l.code.replace("_", "-");
  document.dir = l.code === "he" || l.code === "fa" ? "rtl" : "ltr";
  $("flag").src = `flags/${l.flag}.png`;
  $("lang").setAttribute("aria-label", `${_("Language")}: ${l.own}`);
  for (const [id, text] of Object.entries({ "box-cancel": "Cancel", ...texts })) $(id).textContent = _(text);
  spoken();
}
// Starts in the language chosen before, or the browser's own.
export function speakFirst(ids, then) {
  texts = ids;
  spoken = then;
  const wanted = store(localStorage, "language") ?? navigator.language.slice(0, 2);
  speak(langs.find((l) => l.code === wanted) ?? langs.find((l) => l.code === "en"));
}

/* the dialogs all the programs have */
export async function node() {
  await load();
  const [ip, row] = field(_("IP address:"), { value: settings.node, placeholder: settings.address, disabled: !!settings.demo });
  const state = make("p", { textContent: $("lamp").dataset.is === "ok" ? _("(Connection OK)") : _("(Connection broken)") });
  box(_("Address of the communication node"), [row, state], async () => (settings.demo || (await send("node", { node: ip.value })).ok ? "" : _("ERROR")));
}
export async function ownAddresses() {
  await load();
  box(_("Own IP addresses"), (settings.own ?? []).map((a) => make("p", { className: "mid", textContent: a })));
}
export const about = (name) => box(_("About"), [make("div", { className: "mid" }, make("img", { src: "icon.svg", alt: "" }),
  ...[`${name} ${settings.version ?? ""}`, "Free and open: GPL-3.0-or-later, without any warranty.", "Copyright 2026 Roger Aspelin and contributors", "Built on JudoShiai, Copyright 2006-2026 Hannu Jokinen, 2023-2025 Steve Horvath"].map((t) => make("p", { textContent: t })))]);
