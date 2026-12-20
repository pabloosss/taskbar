# Szlak Rycerza 4

Polskie RPG na Windows x64, które działa w małym oknie nad paskiem zadań. Rozpakuj paczkę i uruchom **SzlakRycerza-v4.exe**. Gra działa lokalnie i nie wymaga instalacji. Przeciągnij krajobraz, aby zmienić położenie okna. Otwarcie lub zamknięcie panelu przywraca położenie w prawym dolnym rogu.

![Walka i wyposażenie](assets/postac.png)

## Pierwsza wyprawa

Rycerz rusza automatycznie. Przy nowej grze otwórz **Postać** i załóż startowe przedmioty z plecaka. Włącz autozakładanie, jeśli chcesz, żeby rycerz sam wybierał mocniejszy sprzęt z plecaka i zakładał nowe, lepsze łupy. Przycisk **Załóż najlepsze** robi to jednorazowo. Przedmioty odłożone do skrytki zostają tam do ręcznego wyjęcia.

Każdy z 25 etapów składa się z pięciu walk. Po porażce rycerz regeneruje siły i ponawia starcie. Za zwycięstwo zdobywa złoto, doświadczenie i sprzęt. Duplikaty automatycznie zamieniają się w złoto. Na końcu każdej krainy czeka boss. Z mapy możesz wrócić na odkryte etapy. Potwierdzenie podróży rozpoczyna wybrany etap od pierwszej walki. Za kolejne przejścia wypadają inne rodzaje sprzętu.

![Mapa pięciu krain](assets/mapa.png)

## Ekwipunek

Osiem miejsc na sprzęt obejmuje miecz, pancerz, amulet, hełm, tarczę, buty, pierścień i rękawice. Każdy rodzaj ma 15 rang łupów. Kliknij ikonę, aby porównać statystyki. Przeciągnij przedmiot na właściwe miejsce przy rycerzu lub kliknij go prawym przyciskiem w panelu postaci. Sprzedaż wymaga drugiego kliknięcia przycisku z koszem.

**Skrytka** mieści 96 przedmiotów na czterech stronach. Przeciągaj ikony między oknami lub klikaj je prawym przyciskiem. Możesz również zamienić dwa zajęte pola miejscami. Gdy plecak jest pełny, nowe łupy trafiają do skrytki. Przycisk „Sortuj” porządkuje cały wybrany magazyn według rangi od najwyższej.

**Kuźnia** ulepsza wybrane miejsce na postaci. Wybierz ikonę po lewej i sprawdź koszt oraz zmianę statystyk po prawej. Bonus zostaje po wymianie sprzętu.

## Sterowanie

| Klawisz | Działanie |
| --- | --- |
| E | Postać i plecak |
| S | Skrytka |
| K | Kuźnia |
| M | Mapa |
| T | Tempo 1× lub 2× |
| Spacja | Pauza lub wznowienie |
| Esc | Zwiń panel |

Przytrzymaj wskaźnik nad ikoną, aby przeczytać podpowiedź. Po zminimalizowaniu okna walka trwa. Zamknięcie gry zatrzymuje postęp.

## Zapis

Gra zapisuje stan mniej więcej co dwie sekundy, po operacjach na sprzęcie i przy zamknięciu. Plik zapisu to `%AppData%\SzlakRycerza\save-v4.json`. Przy pierwszym uruchomieniu wersja 4 może wczytać poprzedni plik `save.json` z tego samego katalogu. Zostawia oryginał bez zmian. Zachowuje doświadczenie, złoto, sprzęt i odblokowane etapy. Przelicza poziom i statystyki według nowych zasad oraz zaczyna bieżącą walkę od początku. Po zwycięstwie w wersji 3 wyprawa trwa od etapu 6.

## Budowanie

Wymagany Go 1.24.4 lub nowszy. Polecenie `go generate` pobiera narzędzie go-winres i osadza ikonę oraz informacje o wersji. Na Windows x64 użyj poleceń

    go generate .
    go test ./...
    go build -trimpath -ldflags="-H windowsgui -s -w" -o SzlakRycerza-v4.exe .

Na Linuksie ostatnie polecenie ma postać

    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o SzlakRycerza-v4.exe .

Licencje bibliotek i fontu Go Bold zawiera plik NOTICE.txt.
