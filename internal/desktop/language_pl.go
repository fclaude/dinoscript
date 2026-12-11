package desktop

var polishUI = map[string]string{
	"Language":                             "Język",
	"System language":                      "Język systemu",
	"Examples":                             "Przykłady",
	"Hello, dinosaur!":                     "Cześć, dinozaurze!",
	"Make a decision":                      "Podejmij decyzję",
	"Count with a loop":                    "Policz z pętlą",
	"Fibonacci numbers":                    "Liczby Fibonacciego",
	"Is it prime?":                         "Czy to liczba pierwsza?",
	"Pip Reads Your Mind":                  "Pip czyta w myślach",
	"Rock, Paper, Scissors":                "Kamień, papier, nożyce",
	"Learn":                                "Lekcje",
	"Smaller text":                         "Zmniejsz tekst",
	"Larger text":                          "Powiększ tekst",
	"Go to error":                          "Przejdź do błędu",
	"Ln %d, Col %d":                        "Wiersz %d, kol. %d",
	"My files":                             "Moje pliki",
	"New":                                  "Nowy",
	"Open":                                 "Otwórz",
	"Save":                                 "Zapisz",
	"%s (edited)":                          "%s (ze zmianami)",
	"Untitled.ds":                          "Bez tytułu.ds",
	"Untitled %d.ds":                       "Bez tytułu %d.ds",
	"Close file":                           "Zamknij plik",
	"Run  F5":                              "Uruchom  F5",
	"Stop":                                 "Zatrzymaj",
	"Code":                                 "Kod",
	"Output":                               "Wynik",
	"Clear":                                "Wyczyść",
	"Ready.":                               "Gotowe do uruchomienia.",
	"Run your code to see what it prints.": "Uruchom kod, aby zobaczyć, co wypisze.",
	"Program input":                        "Dane dla programu",
	"That input is too long.":              "Wpisana odpowiedź jest za długa.",
	"This program is too large. Try a smaller file.": "Ten program jest za duży. Spróbuj użyć mniejszego pliku.",
	"Typing": "Pisanie",
	"Couldn't recover this draft automatically. Use Save to keep your work.": "Nie udało się zachować szkicu automatycznie. Użyj przycisku Zapisz, aby zachować swoją pracę.",
	"Running…":                 "Program działa…",
	"Press Enter to continue.": "Naciśnij Enter, aby przejść dalej.",
	"Enter a whole number in Output and press Enter.": "Wpisz liczbę całkowitą w panelu Wynik i naciśnij Enter.",
	"Stopping…":                              "Zatrzymywanie…",
	"Finished.":                              "Program zakończył działanie.",
	"Stopped.":                               "Program został zatrzymany.",
	"Fix the error in Output and run again.": "Sprawdź komunikat w panelu Wynik, popraw błąd i uruchom program ponownie.",
	"Leave this program?":                    "Zamknąć program?",
	"Save it first if you want to keep your changes.": "Jeśli chcesz zachować zmiany, najpierw zapisz plik.",
	"Discard changes":      "Odrzuć zmiany",
	"Cancel":               "Anuluj",
	"Couldn't open %s: %v": "Nie udało się otworzyć pliku %s: %v",
	"Couldn't open %s.":    "Nie udało się otworzyć pliku %s.",
	"Opened %s.":           "Otwarto plik %s.",
	"Opened %s":            "Otwarto przykład: %s",
	"The saved file has changed. Choose where to save a copy.":   "Zapisany plik się zmienił. Wybierz miejsce na kopię.",
	"That file is open in another tab. Choose a different name.": "Ten plik jest otwarty w innej karcie. Wybierz inną nazwę.",
	"Couldn't save %s: %v":                                    "Nie udało się zapisać pliku %s: %v",
	"Couldn't save %s.":                                       "Nie udało się zapisać pliku %s.",
	"Saved %s.":                                               "Zapisano plik %s.",
	"this program is too large to open":                       "program jest za duży, żeby go otworzyć",
	"save the program as UTF-8 text and try again":            "zapisz program jako tekst w UTF-8 i spróbuj ponownie",
	"this file contains characters the editor cannot display": "plik zawiera znaki, których edytor nie może wyświetlić",
	"Couldn't save the language preference.":                  "Nie udało się zapisać ustawienia języka.",
	"Couldn't open the Dinoscript book.":                      "Nie udało się otworzyć zeszytu ćwiczeń Dinoscript.",
	"Choose a lesson":                                         "Wybierz lekcję",
	"Cover":                                                   "Okładka",
	"Previous":                                                "Poprzednia",
	"Next":                                                    "Następna",
	"Try code":                                                "Wypróbuj kod",
	"Save PDF…":                                               "Zapisz PDF…",
	"By %s":                                                   "Autor: %s",
	"Choose **Next** to begin, or pick a lesson from the list.": "Kliknij **Następna**, aby zacząć, albo wybierz lekcję z listy.",
	"Try it":                       "Wypróbuj",
	"Pip's hint":                   "Podpowiedź od Pip",
	"Lesson %d of %d":              "Lekcja %d z %d",
	"Lesson %02d.ds":               "Lekcja %02d.ds",
	"Press F5 to run your lesson.": "Naciśnij F5, aby uruchomić kod z lekcji.",
	"Couldn't save the PDF.":       "Nie udało się zapisać pliku PDF.",
	"Reset":                        "Przywróć",
	"Reset %s.":                    "Przywrócono %s.",
	"Type your answer and press Enter.":       "Wpisz odpowiedź i naciśnij Enter.",
	"Please enter a whole number, such as 7.": "Wpisz liczbę całkowitą, na przykład 7.",
	"Show Pip's hint":                         "Pokaż podpowiedź Pip",
	"Hide Pip's hint":                         "Ukryj podpowiedź Pip",
	"Cheat sheet":                             "Ściągawka",
	"cheat_sheet_markdown": `# Kieszonkowa ściągawka Pip

> Trzymaj to pod ręką, gdy tworzysz własne gry i zagadki!

### Wypisywanie i pytania
` + "```text\n" + `print("Cześć, ", imie, "!")
let n = readint()        # prosi o liczbę całkowitą
let slowo = readtext()   # prosi o tekst
pause()                  # czeka na Enter
let kostka = random(1, 6)# losuje liczbę całkowitą od 1 do 6
` + "```" + `

### Zapamiętywanie wartości z let
` + "```text\n" + `let punkty = 0
let punkty = punkty + 1
` + "```" + `

### Podejmowanie decyzji z if
` + "```text\n" + `if punkty >= 10 then
  print("Wygrana!")
else if punkty >= 5 then
  print("Już blisko!")
else
  print("Spróbuj jeszcze raz!")
end if
` + "```" + `

### Powtarzanie z while i for
` + "```text\n" + `let licznik = 1
while licznik <= 5 do
  print(licznik)
  let licznik = licznik + 1
end while

for n in [2, 4, 6] do
  print(n)
end for
` + "```" + `

### Własna funkcja
` + "```text\n" + `function podwoj(x)
  output x * 2
end function
` + "```" + `

### Przydatne operatory
` + "`+` `-` `*` `/` (ułamkowe) · `//` (dzielenie całkowite) · `%` (reszta) · `=` `!=` `<` `<=` `>` `>=` · `and` `or` `not`",
}
