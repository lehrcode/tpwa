{ Teil von system.pas (Interface, Etappe 59): Pfade bis 4095 Byte fuer die
  Units Dos und WinDos. Eingebunden mit $I, damit die Zeilen von system.pas
  gleich bleiben.

  Pfade sind UTF-8 mit hoechstens _PathMax Bytes (auch nach dem Aufloesen
  gegen das aktuelle Verzeichnis), Namen von Verzeichniseintraegen
  hoechstens _NameMax Bytes (255 UTF-16-Einheiten unter Windows). Name und
  Len sind ein Zeiger und eine Laenge in Bytes (auch @S[1], Length(S)
  eines string); Dest bekommt hoechstens Max Bytes und #0, bei einem
  Fehler nur #0. Ergebnisse sind DOS-Fehlernummern: 0, 2, 3 (Pfad nicht
  gefunden, auch zu lang), 5, 18 (keine weiteren Eintraege). }
const
  _PathMax = 4095;
  _NameMax = 765;

type
  _TPathBuf = array[0.._PathMax] of Char;
  { Eintrag aus _FindFirstP/_FindNextP: Attr wie in Dos (Directory,
    Hidden), Size 0 bei Verzeichnissen, MTime in Nanosekunden UTC }
  _TFound = record
    Attr: Byte;
    Size: LongInt;
    MTime: Real;
    Name: array[0.._NameMax] of Char
  end;

{ vollstaendiger Pfad wie FExpand }
function _FExpandP(Name: PChar; Len: Integer; Dest: PChar; Max: Integer): Integer;
{ Name, sonst der erste Ordner aus List (";" getrennt), in dem Name eine
  Datei ist, wie FSearch; nicht gefunden: Dest leer, Ergebnis 0 }
function _FSearchP(Name: PChar; Len: Integer; List: PChar; ListLen: Integer; Dest: PChar; Max: Integer): Integer;
{ Laenge von Ordner (samt letztem Trenner) und Name ohne Endung wie FSplit;
  der Rest ab dem letzten Punkt ist die Endung }
procedure _FSplitP(Path: PChar; Len: Integer; var DirLen, NameLen: Integer);
{ Attribute wie GetFAttr }
function _FileAttrP(Name: PChar; Len: Integer; var Attr: Word): Integer;
{ Suche wie FindFirst/FindNext; Eintraege mit Namen ueber MaxName Bytes
  zaehlen nicht. State zeigt auf den Zustand im Heap, nil nach dem letzten
  Eintrag (Ergebnis 18) oder einem Fehler. }
function _FindFirstP(Path: PChar; Len: Integer; Attr: Word; MaxName: Integer; var State: Pointer; var F: _TFound): Integer;
function _FindNextP(var State: Pointer; var F: _TFound): Integer;
{ Verzeichnisse wie GetDir, ChDir, MkDir, RmDir, aber mit Ergebnis statt
  InOutRes }
function _GetDirP(Drive: LongInt; Dest: PChar; Max: Integer): Integer;
function _ChDirP(Dir: PChar; Len: Integer): Integer;
function _MkDirP(Dir: PChar; Len: Integer): Integer;
function _RmDirP(Dir: PChar; Len: Integer): Integer;
