{ Teil von system.pas (Windows, Etappe 38): Ausgabe in eine Konsole ueber
  WriteConsoleW. Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit
  gleich bleiben. Die Konsole von Windows 7 meldet nach WriteFile mit
  Codepage 65001 die Zahl der Zeichen statt der Bytes; WriteConsoleW mit
  UTF-16 haengt weder davon noch von der Codepage ab. In Dateien und Pipes
  schreibt SysWrite weiter mit WriteFile. }
function WriteConsoleW(Handle: Integer; Buf: Cardinal; Len: LongWord; Done, Reserved: Cardinal): LongInt;
  external 'kernel32.dll' name 'WriteConsoleW';

var
  ConPend: array[1..2, 0..3] of Byte;   { unvollstaendige UTF-8-Folge vom letzten Aufruf }
  ConPendN: array[1..2] of LongInt;

{ Laenge der UTF-8-Folge, die mit dem Byte B beginnt; Folgebytes und
  ungueltige Bytes zaehlen einzeln (MultiByteToWideChar macht U+FFFD daraus) }
function ConSeqLen(B: Byte): LongInt;
begin
  if B >= $F0 then
    ConSeqLen := 4
  else if B >= $E0 then
    ConSeqLen := 3
  else if B >= $C0 then
    ConSeqLen := 2
  else
    ConSeqLen := 1
end;

{ ConWrite schreibt Len Byte UTF-8 ab Buf auf Fd (1 oder 2), wenn das eine
  Konsole ist, und meldet dann True; sonst False, ohne zu schreiben. Eine am
  Ende unvollstaendige UTF-8-Folge (Text in mehreren Write-Aufrufen) wartet
  in ConPend auf den naechsten Aufruf und zaehlt schon als geschrieben. }
function ConWrite(Fd: Integer; Buf, Len: Cardinal; var Done: LongWord): Boolean;
var
  Src: array[0..1023] of Byte;
  Dst: array[0..1023] of WideChar;
  H: Integer;
  M, N, K, I, J, W: LongInt;
  Pos: Cardinal;
begin
  ConWrite := False;
  if (Fd < 1) or (Fd > 2) then
    Exit;
  { je Aufruf geprueft: SetStdHandle kann das Handle wechseln }
  H := OsHandle(Fd);
  if GetConsoleMode(H, Cardinal(@M)) = 0 then
    Exit;
  ConWrite := True;
  Done := 0;
  Pos := 0;
  while Pos < Len do
  begin
    { Rest vom letzten Mal, dann bis zu 1020 Byte aus Buf }
    N := ConPendN[Fd];
    for I := 0 to N - 1 do
      Src[I] := ConPend[Fd, I];
    if Len - Pos > 1020 then
      K := 1020
    else
      K := Len - Pos;
    Move(PChar(Ptr(0, Buf + Pos))^, Src[N], K);
    Pos := Pos + K;
    N := N + K;
    { unvollstaendige Folge am Ende zurueckhalten }
    I := N - 1;
    while (I > 0) and (I > N - 4) and ((Src[I] and $C0) = $80) do
      Dec(I);
    if (Src[I] >= $C0) and (I + ConSeqLen(Src[I]) > N) then
      J := I
    else
      J := N;
    ConPendN[Fd] := N - J;
    for I := J to N - 1 do
      ConPend[Fd, I - J] := Src[I];
    if J > 0 then
    begin
      W := MultiByteToWideChar(65001, 0, Cardinal(@Src), J, Cardinal(@Dst), 1024);
      I := 0;
      while I < W do
      begin
        K := 0;
        if (WriteConsoleW(H, Cardinal(@Dst[I]), W - I, Cardinal(@K), 0) = 0) or (K <= 0) then
        begin
          ConPendN[Fd] := 0;
          Exit   { Done = bisher Geschriebenes; 0 meldet WriteBytes als Fehler }
        end;
        I := I + K
      end
    end;
    Done := Pos
  end
end;
