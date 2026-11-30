# Objekte in TPWA

TPWA kennt die objektorientierte Programmierung von Turbo Pascal 6.0: die
Objekte aus TP 5.5 mit `inherited`, `private` und `Fail` aus TP 6.0, dazu
`public` aus TP 7. Objekte sind Werttypen wie Records: Sie
liegen als Variable im Speicher oder über einen Zeiger auf dem Heap. Es
gibt keine Klassen im Stil von Delphi.

## Beispiel

```pascal
program Figuren;
type
  PFigur = ^TFigur;
  TFigur = object
    X, Y: Integer;
    constructor Init(AX, AY: Integer);
    destructor Done; virtual;
    procedure Zeige; virtual;
  end;

  PKreis = ^TKreis;
  TKreis = object(TFigur)
    R: Integer;
    constructor Init(AX, AY, AR: Integer);
    procedure Zeige; virtual;
  end;

constructor TFigur.Init(AX, AY: Integer);
begin
  X := AX;
  Y := AY
end;

destructor TFigur.Done;
begin
end;

procedure TFigur.Zeige;
begin
  WriteLn('Figur bei ', X, ',', Y)
end;

constructor TKreis.Init(AX, AY, AR: Integer);
begin
  inherited Init(AX, AY);
  R := AR
end;

procedure TKreis.Zeige;
begin
  inherited Zeige;
  WriteLn('  Radius ', R)
end;

var
  F: PFigur;
begin
  F := New(PKreis, Init(1, 2, 3));
  F^.Zeige;            { ruft TKreis.Zeige }
  Dispose(F, Done)
end.
```

## Objekttypen

- `object [(Vorfahr)] … end` steht nur in einer Typdeklaration auf
  oberster Ebene eines Programms oder einer Unit, nicht lokal in einer
  Routine (Error 148).
- Erst die Felder, dann die Köpfe der Methoden (`procedure`, `function`,
  `constructor`, `destructor`). Ein Feld nach einer Methode desselben
  Abschnitts ist ein Syntaxfehler.
- Ein Nachfahr erbt alle Felder und Methoden. Felder des Vorfahren dürfen
  nicht neu deklariert werden (Error 4), Methoden dürfen überdeckt werden.
- Methoden werden als `procedure Typ.Name(…)` implementiert, in einer Unit
  im Implementation-Teil. Die Parameterliste darf bei der Implementierung
  fehlen; steht sie da, muss sie mit dem Kopf übereinstimmen (Error 131).
  Eine Methode ohne Implementierung ist Error 59.
- Im Rumpf einer Methode sind Felder und Methoden ohne Präfix sichtbar,
  nach den lokalen Bezeichnern der Methode. `Self` ist der implizite
  `var`-Parameter mit dem Objekt; `with Self do` und `Self` als Argument
  gehen. Parameter und lokale Bezeichner dürfen nicht wie ein Feld oder eine
  Methode heißen (Error 4).

## Virtuelle Methoden

- `virtual` hinter dem Kopf macht eine Methode virtuell: Der Aufruf geht
  über die VMT des tatsächlichen Typs. Eine virtuelle Methode bleibt in
  allen Nachfahren virtuell; dort muss sie mit gleicher Art und Signatur
  und wieder `virtual` überschrieben werden (Error 131 bzw. 149).
- Jeder Objekttyp mit virtuellen Methoden braucht einen Konstruktor, auch
  einen geerbten (Error 913). Konstruktoren sind nie virtuell (Error 151),
  Destruktoren dürfen es sein.
- Ein virtueller Aufruf auf einem Objekt, dessen Konstruktor nie lief,
  ergibt **Laufzeitfehler 210** (immer geprüft; TP nur mit `{$R+}`). Das
  gilt auch für Objekte, die als Variable statt auf dem Heap liegen.
- Statisch (ohne VMT) rufen `inherited Name(…)` (die Methode des direkten
  Vorfahren) und `Vorfahr.Name(…)` (Schreibweise von TP 5.5) auf.

## Konstruktoren und Destruktoren

- Ein Konstruktor setzt das VMT-Feld, bevor sein Rumpf läuft. Als Funktion
  liefert er `Boolean`: `True`, außer nach `Fail`.
- `X.Init(…)` gibt dem Objekt die VMT des statischen Typs von `X`.
  `inherited Init` und ein Aufruf ohne Präfix in einer Methode lassen das
  VMT-Feld unverändert.
- `Fail` (nur in Konstruktoren, sonst Error 154) beendet den Konstruktor
  mit `False`. Bei `New` wird der Speicher dann wieder freigegeben und das
  Ergebnis ist `nil`. Ein Konstruktor, der über `inherited` einen
  scheiternden Konstruktor ruft, prüft das selbst:
  `if not inherited Init(…) then Fail`.

## New und Dispose

| Aufruf | Wirkung |
| --- | --- |
| `New(P, Init(…))` | Speicher für den Typ von `P^` holen, `Init` mit dessen VMT aufrufen, `P` setzen (`nil` nach `Fail`). |
| `P := New(PTyp, Init(…))` | Dasselbe als Funktion; `PTyp` ist der Zeigertyp. |
| `Dispose(P, Done)` | Destruktor aufrufen (virtuell, falls er es ist), dann so viel Speicher freigeben, wie die VMT des tatsächlichen Typs angibt. |
| `New(P)`, `Dispose(P)` | Wie bei anderen Zeigern, ohne Konstruktor bzw. Destruktor; das VMT-Feld bleibt ungesetzt. |

Das zweite Argument muss ein Konstruktor (Error 152) bzw. Destruktor
(Error 153) des Typs von `P^` sein.

## Sichtbarkeit

Abschnitte `private` (TP 6.0) und `public` (TP 7) dürfen sich beliebig oft
abwechseln; in jedem stehen erst die Felder, dann die Methoden. Ohne
Abschnitt am Anfang ist alles `public`.

- `private` ist nur in der Unit bzw. dem Programm sichtbar, in der der Typ
  deklariert ist, auch für andere Typen und Routinen dort (keine Schranke je
  Typ, wie TP). Außerhalb ist ein privates Feld oder eine private Methode
  unbekannt (Error 3), auch in Methoden von Nachfahren in anderen Units.
- Eine überschriebene virtuelle Methode darf ihre Sichtbarkeit nicht
  verringern (Error 912).
- `private` und `public` sind Standarddirektiven, keine reservierten
  Wörter.

## Zuweisung und Parameter

- Ein Nachfahr ist zuweisungsverträglich mit dem Vorfahren, ein Zeiger auf
  den Nachfahren mit einem Zeiger auf den Vorfahren, ein Nachfahr als
  `var`-Argument für einen Vorfahren-Parameter. Nicht umgekehrt (Error 26).
- Eine Wertzuweisung und ein Wertparameter kopieren so viele Bytes, wie der
  Zieltyp groß ist, samt VMT-Feld.

## TypeOf und SizeOf

- `TypeOf(Typ)` ist die Adresse der VMT des Typs, `TypeOf(X)` der Inhalt des
  VMT-Felds von `X` (als `Pointer`); nur für Typen mit VMT (Error 147).
  `TypeOf(P^) = TypeOf(TKreis)` prüft den tatsächlichen Typ.
- `SizeOf(Typ)` ist die statische Größe. `SizeOf(X)` und `SizeOf(Self)`
  lesen bei Typen mit VMT die Größe des tatsächlichen Typs aus der VMT
  (ohne gesetztes VMT-Feld die statische Größe).

## Typisierte Konstanten und Anfangswerte

Typisierte Konstanten und initialisierte Variablen eines Objekttyps
schreiben die Felder wie bei Records, `(X: 1; Y: 2)`. Das VMT-Feld setzt
der Compiler, virtuelle Methoden gehen also ohne Konstruktor. Methoden
dürfen auch auf typisierten Konstanten aufgerufen werden.

## Speicherlayout

- Felder wie bei Records mit natürlicher Ausrichtung, die des Vorfahren
  zuerst; jeder Vorfahr ist ein Präfix seiner Nachfahren.
- Das VMT-Feld (4 Byte, Adresse der VMT) liegt hinter den Feldern des
  ersten Typs der Kette, der virtuelle Methoden oder einen Konstruktor
  einführt; Nachfahren hängen ihre Felder dahinter an.
- Die VMT liegt schreibgeschützt am Anfang des Datensegments: Größe der
  Instanz, negierte Größe, danach je virtueller Methode ein Index in die
  Funktionstabelle (unter `win32` die Code-Adresse), Vorfahren zuerst, neue
  virtuelle Methoden angehängt.
- Virtuelle Methoden eines Typs, dessen Konstruktor das Programm nie
  aufruft, kommen nicht ins Modul.

## Nicht enthalten

`protected` und `published` (Delphi), `dynamic` (TP 7), Methodenzeiger,
Methoden als Prozedurvariable, `asm`. Objekte und Methoden sind an
`external` nicht erlaubt (Error 909).
