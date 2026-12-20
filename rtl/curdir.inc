{ Teil von system.pas (wasip1 und Linux, Etappe 59): das aktuelle
  Verzeichnis CurDir (relativ zur Wurzel, bis _PathMax - 1 Bytes).
  Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit gleich
  bleiben. }

{ ChDir: ein Verzeichnis, das sich oeffnen laesst, wird CurDir (unter Linux
  auch das des Prozesses, damit Kindprozesse es erben); Ergebnis 0 oder 3 }
function ChDirCore(Name: PChar; Len: Integer): Integer;
var
  P: _TPathBuf;
  L, Fd: Integer;
  Err: LongInt;
begin
  ChDirCore := 3;
  if NormPathP(Name, Len, False, P, L) <> 0 then
    Exit;
  if L = 0 then
    Err := SysOpenP('.', 2, 0, 0, Fd)   { O_DIRECTORY, ohne Rechte }
  else
    Err := SysOpenP(@P, 2, 0, 0, Fd);
  if Err <> 0 then
    Exit;
  if SysClose(Fd) <> 0 then;
  Move(P, CurDir, L + 1);
  CurLen := L {$IFDEF GNULINUX}; LxChDir(@CurDir, CurLen) {$ENDIF};
  ChDirCore := 0
end;

{ aktuelles Verzeichnis mit "/" davor nach Dest; Laenge, -1 (Dest leer),
  wenn es nicht in Max Bytes passt }
function GetDirCore(Drive: LongInt; Dest: PChar; Max: Integer): Integer;
begin
  GetDirCore := -1;
  Dest[0] := #0;
  if CurLen + 1 > Max then
    Exit;
  Dest[0] := '/';
  Move(CurDir, Dest[1], CurLen);
  Dest[CurLen + 1] := #0;
  GetDirCore := CurLen + 1
end;
