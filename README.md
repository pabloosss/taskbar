# Szlak Rycerza

Małe RPG na Windows x64. Uruchom SzlakRycerza.exe. Okno pozostaje nad innymi aplikacjami. Przeciągnij je za krajobraz. Otwarcie ekwipunku przywraca położenie nad paskiem zadań.

Rycerz walczy sam. Każdy z pięciu etapów ma cztery walki. Na końcu czeka Król Cieni. Po porażce rycerz regeneruje siły i ponawia walkę. W ekwipunku zakładaj lepsze łupy i wydawaj złoto w kuźni. Ulepszenia zostają przy zmianie sprzętu. Po zwycięstwie dwukrotnie kliknij przycisk nowej gry, aby zacząć od zera.

Gra zapisuje postęp co dwie sekundy i przy zamknięciu w %AppData%\SzlakRycerza\save.json. Po zamknięciu walka ustaje.

## Kompilacja w Go 1.24.4

Na Windows uruchom w katalogu projektu

    go build -ldflags="-H windowsgui -s -w" -o SzlakRycerza.exe .

Na Linuksie uruchom testy i kompilację

    go test
    GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o SzlakRycerza.exe .

Licencje bibliotek i fontu Go Bold zawiera plik NOTICE.txt.

## Ekwipunek

Kliknij przedmiot w plecaku, aby porównać statystyki, założyć go lub sprzedać. Sprzedaż jest natychmiastowa. Kliknij ikonę przy rycerzu, aby ulepszyć wybrane miejsce w kuźni. Plecak mieści 15 różnych łupów. Duplikaty pomijamy. Przycisk „Załóż najlepsze” wybiera najwyższą rangę każdego rodzaju. Zapis z poprzedniej wersji jest wczytywany automatycznie.
