{ Teil von system.pas (Linux, Etappe 56): Ortszeit je Zeitpunkt.
  Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit gleich bleiben.

  _TzOffsetAt liefert den Abstand der Ortszeit von UTC in Minuten (oestlich
  positiv) zu einem Zeitpunkt in Sekunden seit 1970 (UTC). Woher die Zone
  kommt, steht beim ersten Aufruf fest, in dieser Reihenfolge:
    UTC_OFFSET_MIN  fester Abstand in Minuten (wie unter wasip1, fuer Tests)
    TZ              leer = UTC; ":Pfad" bzw. "/Pfad" oder ein Name unter
                    /usr/share/zoneinfo (TZif); sonst eine POSIX-Regel wie
                    "CET-1CEST,M3.5.0,M10.5.0/3"; Ungueltiges = UTC
    /etc/localtime  TZif-Datei der Zone des Systems
    sonst UTC.
  TZif (RFC 8536, Version 1 bis 4): ab Version 2 der Teil mit 64-Bit-Zeiten,
  Uebergaenge binaer gesucht, nach dem letzten gilt die POSIX-Regel der
  Fusszeile, vor dem ersten die Zeitart 0. }
const
  TzZoneDir = '/usr/share/zoneinfo/';

type
  { POSIX-Regel: Abstaende in Sekunden oestlich von UTC; Beginn und Ende der
    Sommerzeit je Jahr: Art 0 = Jn (1..365 ohne 29. 2.), 1 = n (0..365),
    2 = Mm.w.d; Zeit in Sekunden Ortszeit (auch negativ oder ueber 24 h) }
  TzRule = record
    StdOff, DstOff: LongInt;
    HasDst: Boolean;
    Kind, Day, Week, Month, Time: array[0..1] of LongInt;
  end;
  TzInt64s = array[0..$FFFFFF] of Int64;
  TzBytes = array[0..$FFFFFF] of Byte;
  PTzInt64s = ^TzInt64s;
  PTzBytes = ^TzBytes;

var
  TzState: Byte;      { 0 noch nicht bestimmt, 1 fest, 2 Regel, 3 TZif }
  TzFixed: LongInt;   { fester Abstand in Sekunden }
  TzR: TzRule;        { Regel aus TZ oder der Fusszeile }
  TzHasRule: Boolean;
  TzCount: LongInt;   { Uebergaenge der TZif-Datei }
  TzTimes: PTzInt64s;
  TzIdx: PTzBytes;
  TzOffs: array[0..255] of LongInt;

{ Tage seit dem 1. 1. 1970 zu einem Datum (H. Hinnant, days_from_civil) }
function TzDays(Y, M, D: LongInt): LongInt;
var
  Era, Yoe, Doy, Doe: LongInt;
begin
  if M <= 2 then
    Dec(Y);
  if Y >= 0 then
    Era := Y div 400
  else
    Era := (Y - 399) div 400;
  Yoe := Y - Era * 400;
  if M > 2 then
    Doy := (153 * (M - 3) + 2) div 5 + D - 1
  else
    Doy := (153 * (M + 9) + 2) div 5 + D - 1;
  Doe := Yoe * 365 + Yoe div 4 - Yoe div 100 + Doy;
  TzDays := Era * 146097 + Doe - 719468
end;

{ Jahr zum Tag seit dem 1. 1. 1970 (H. Hinnant, civil_from_days) }
function TzYear(Days: Int64): LongInt;
var
  Z, Era, Doe, Yoe, Doy, Mp, Y: Int64;
begin
  Z := Days + 719468;
  if Z >= 0 then
    Era := Z div 146097
  else
    Era := (Z - 146096) div 146097;
  Doe := Z - Era * 146097;
  Yoe := (Doe - Doe div 1460 + Doe div 36524 - Doe div 146096) div 365;
  Y := Yoe + Era * 400;
  Doy := Doe - (365 * Yoe + Yoe div 4 - Yoe div 100);
  Mp := (5 * Doy + 2) div 153;
  if Mp >= 10 then
    Inc(Y);
  TzYear := LongInt(Y)
end;

function TzLeap(Y: LongInt): Boolean;
begin
  TzLeap := (Y mod 4 = 0) and ((Y mod 100 <> 0) or (Y mod 400 = 0))
end;

{ Abrunden von T / 86400 auf ganze Tage }
function TzFloorDays(T: Int64): Int64;
begin
  if T >= 0 then
    TzFloorDays := T div 86400
  else
    TzFloorDays := -((-T + 86399) div 86400)
end;

{ Beginn (I = 0) bzw. Ende (I = 1) der Sommerzeit im Jahr Y in Sekunden
  seit 1970, gerechnet in der Ortszeit vor dem Wechsel }
function TzTransition(const R: TzRule; I: Integer; Y: LongInt): Int64;
const
  MonthLen: array[1..12] of Byte = (31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31);
var
  D, First, Dow, Len: LongInt;
begin
  case R.Kind[I] of
    0:
      begin
        D := TzDays(Y, 1, 1) + R.Day[I] - 1;
        if TzLeap(Y) and (R.Day[I] >= 60) then
          Inc(D)
      end;
    1:
      D := TzDays(Y, 1, 1) + R.Day[I]
  else
    begin
      First := TzDays(Y, R.Month[I], 1);
      Dow := ((First mod 7) + 11) mod 7;   { 0 = Sonntag; der 1. 1. 1970 war ein Donnerstag }
      D := First + (R.Day[I] - Dow + 7) mod 7 + (R.Week[I] - 1) * 7;
      Len := MonthLen[R.Month[I]];
      if (R.Month[I] = 2) and TzLeap(Y) then
        Inc(Len);
      while D >= First + Len do
        D := D - 7
    end
  end;
  TzTransition := Int64(D) * 86400 + R.Time[I]
end;

{ Abstand in Sekunden nach der Regel zum Zeitpunkt T (UTC) }
function TzRuleOffset(const R: TzRule; T: Int64): LongInt;
var
  Y: LongInt;
  S, E: Int64;
  Dst: Boolean;
begin
  TzRuleOffset := R.StdOff;
  if not R.HasDst then
    Exit;
  Y := TzYear(TzFloorDays(T + R.StdOff));
  S := TzTransition(R, 0, Y) - R.StdOff;
  E := TzTransition(R, 1, Y) - R.DstOff;
  if S < E then
    Dst := (T >= S) and (T < E)
  else
    Dst := not ((T >= E) and (T < S));
  if Dst then
    TzRuleOffset := R.DstOff
end;

{ POSIX-Regel S nach R; False, wenn S keine gueltige Regel ist }
function TzParseRule(const S: string; var R: TzRule): Boolean;
var
  I: Integer;

  function Name: Boolean;
  var
    K: Integer;
  begin
    Name := False;
    if I > Length(S) then
      Exit;
    if S[I] = '<' then
    begin
      K := I + 1;
      while (K <= Length(S)) and (S[K] <> '>') do
        Inc(K);
      if (K > Length(S)) or (K - I - 1 < 3) then
        Exit;
      I := K + 1
    end
    else
    begin
      K := I;
      while (I <= Length(S)) and (UpCase(S[I]) >= 'A') and (UpCase(S[I]) <= 'Z') do
        Inc(I);
      if I - K < 3 then
        Exit
    end;
    Name := True
  end;

  function Number(var V: LongInt; MaxDigits: Integer): Boolean;
  var
    N: Integer;
  begin
    V := 0;
    N := 0;
    while (I <= Length(S)) and (S[I] >= '0') and (S[I] <= '9') and (N < MaxDigits) do
    begin
      V := V * 10 + Ord(S[I]) - Ord('0');
      Inc(I);
      Inc(N)
    end;
    Number := N > 0
  end;

  { [+|-]hh[:mm[:ss]] in Sekunden }
  function Clock(var Secs: LongInt): Boolean;
  var
    Neg: Boolean;
    H, M, Sec: LongInt;
  begin
    Clock := False;
    Neg := False;
    if (I <= Length(S)) and ((S[I] = '+') or (S[I] = '-')) then
    begin
      Neg := S[I] = '-';
      Inc(I)
    end;
    if not Number(H, 3) or (H > 167) then
      Exit;
    M := 0;
    Sec := 0;
    if (I <= Length(S)) and (S[I] = ':') then
    begin
      Inc(I);
      if not Number(M, 2) or (M > 59) then
        Exit;
      if (I <= Length(S)) and (S[I] = ':') then
      begin
        Inc(I);
        if not Number(Sec, 2) or (Sec > 59) then
          Exit
      end
    end;
    Secs := H * 3600 + M * 60 + Sec;
    if Neg then
      Secs := -Secs;
    Clock := True
  end;

  function Date(K: Integer): Boolean;
  begin
    Date := False;
    if I > Length(S) then
      Exit;
    R.Week[K] := 0;
    R.Month[K] := 0;
    if S[I] = 'J' then
    begin
      Inc(I);
      R.Kind[K] := 0;
      if not Number(R.Day[K], 3) or (R.Day[K] < 1) or (R.Day[K] > 365) then
        Exit
    end
    else if S[I] = 'M' then
    begin
      Inc(I);
      R.Kind[K] := 2;
      if not Number(R.Month[K], 2) or (R.Month[K] < 1) or (R.Month[K] > 12) then
        Exit;
      if (I > Length(S)) or (S[I] <> '.') then
        Exit;
      Inc(I);
      if not Number(R.Week[K], 1) or (R.Week[K] < 1) or (R.Week[K] > 5) then
        Exit;
      if (I > Length(S)) or (S[I] <> '.') then
        Exit;
      Inc(I);
      if not Number(R.Day[K], 1) or (R.Day[K] > 6) then
        Exit
    end
    else
    begin
      R.Kind[K] := 1;
      if not Number(R.Day[K], 3) or (R.Day[K] > 365) then
        Exit
    end;
    R.Time[K] := 7200;
    if (I <= Length(S)) and (S[I] = '/') then
    begin
      Inc(I);
      if not Clock(R.Time[K]) then
        Exit
    end;
    Date := True
  end;

var
  O: LongInt;
begin
  TzParseRule := False;
  I := 1;
  if not Name or not Clock(O) or (Abs(O) > 25 * 3600) then
    Exit;
  R.StdOff := -O;
  R.DstOff := R.StdOff;
  R.HasDst := False;
  if I > Length(S) then
  begin
    TzParseRule := True;
    Exit
  end;
  if not Name then
    Exit;
  R.HasDst := True;
  R.DstOff := R.StdOff + 3600;
  if (I <= Length(S)) and (S[I] <> ',') then
  begin
    if not Clock(O) or (Abs(O) > 25 * 3600) then
      Exit;
    R.DstOff := -O
  end;
  if I > Length(S) then
  begin
    { ohne Regel: wie in den USA seit 2007 (M3.2.0,M11.1.0) }
    R.Kind[0] := 2; R.Month[0] := 3; R.Week[0] := 2; R.Day[0] := 0; R.Time[0] := 7200;
    R.Kind[1] := 2; R.Month[1] := 11; R.Week[1] := 1; R.Day[1] := 0; R.Time[1] := 7200;
    TzParseRule := True;
    Exit
  end;
  if S[I] <> ',' then
    Exit;
  Inc(I);
  if not Date(0) then
    Exit;
  if (I > Length(S)) or (S[I] <> ',') then
    Exit;
  Inc(I);
  if not Date(1) then
    Exit;
  TzParseRule := I > Length(S)
end;

{ Ganzzahl mit Vorzeichen, gross-endian, N Byte ab P }
function TzBE(P: Cardinal; N: Integer): Int64;
var
  V: Int64;
  K: Integer;
begin
  V := 0;
  for K := 0 to N - 1 do
    V := (V shl 8) or LxPByte(Ptr(0, P + Cardinal(K)))^;
  if (N = 4) and (V >= 2147483648) then
    V := V - 4294967296;
  TzBE := V
end;

{ Liest die TZif-Datei Path; False, wenn sie fehlt oder kaputt ist }
function TzLoad(const Path: string): Boolean;
var
  Z: LxPath;
  I: Integer;
  Fd, R: Integer;
  Size, Got: Cardinal;
  Buf, P, Data, Footer: Cardinal;
  BufP: Pointer;
  IsUt, IsStd, Leap, Time, Typ, Chars, W: Int64;
  Ver: Char;
  K: LongInt;
  Rule: string;
  Ok: Boolean;

  procedure Counts(H: Cardinal);
  begin
    IsUt := TzBE(H + 20, 4);
    IsStd := TzBE(H + 24, 4);
    Leap := TzBE(H + 28, 4);
    Time := TzBE(H + 32, 4);
    Typ := TzBE(H + 36, 4);
    Chars := TzBE(H + 40, 4)
  end;

  function Magic(H: Cardinal): Boolean;
  begin
    Magic := (H + 44 <= Buf + Size) and (LxPByte(Ptr(0, H))^ = Ord('T')) and
      (LxPByte(Ptr(0, H + 1))^ = Ord('Z')) and (LxPByte(Ptr(0, H + 2))^ = Ord('i')) and
      (LxPByte(Ptr(0, H + 3))^ = Ord('f'))
  end;

begin
  TzLoad := False;
  if Length(Path) > 255 then
    Exit;
  for I := 1 to Length(Path) do
    Z[I - 1] := Path[I];
  Z[Length(Path)] := #0;
  Fd := _Syscall(NrOpenat, LxAtFdCwd, Cardinal(@Z), LxOCloExec);
  if Fd < 0 then
    Exit;
  R := _Syscall(NrLseek, Fd, 0, 2);   { SEEK_END }
  if (R < 44) or (R > 1048576) or (_Syscall(NrLseek, Fd, 0, 0) <> 0) then
  begin
    if _Syscall(NrClose, Fd) = 0 then;
    Exit
  end;
  Size := R;
  GetMem(BufP, Size);
  Buf := Cardinal(BufP);
  Got := 0;
  repeat
    R := _Syscall(NrRead, Fd, Buf + Got, Size - Got);
    if R > 0 then
      Got := Got + Cardinal(R)
  until (R = 0) or ((R < 0) and (R <> LxEIntr)) or (Got = Size);
  if _Syscall(NrClose, Fd) = 0 then;
  Ok := (Got = Size) and Magic(Buf);
  if Ok then
  begin
    Ver := Chr(LxPByte(Ptr(0, Buf + 4))^);
    Counts(Buf);
    W := 4;
    Data := Buf + 44;
    if Ver >= '2' then
    begin
      { Teil mit 64-Bit-Zeiten hinter dem von Version 1 }
      P := Data + Cardinal(Time * 5 + Typ * 6 + Chars + Leap * 8 + IsStd + IsUt);
      Ok := Magic(P);
      if Ok then
      begin
        Counts(P);
        W := 8;
        Data := P + 44
      end
    end
  end;
  Ok := Ok and (Typ >= 1) and (Typ <= 256) and (Time >= 0) and (Time <= 100000) and
    (Chars >= 0) and (Leap >= 0) and (IsStd >= 0) and (IsUt >= 0);
  if Ok then
  begin
    Footer := Data + Cardinal(Time * (W + 1) + Typ * 6 + Chars + Leap * (W + 4) + IsStd + IsUt);
    Ok := Footer <= Buf + Size
  end;
  if Ok then
    for K := 0 to Time - 1 do
      if LxPByte(Ptr(0, Data + Cardinal(Time * W + K)))^ >= Typ then
        Ok := False;
  if Ok then
  begin
    TzCount := Time;
    GetMem(TzTimes, Cardinal(Time) * 8 + 8);
    GetMem(TzIdx, Cardinal(Time) + 1);
    for K := 0 to Time - 1 do
    begin
      TzTimes^[K] := TzBE(Data + Cardinal(K * W), W);
      TzIdx^[K] := LxPByte(Ptr(0, Data + Cardinal(Time * W + K)))^
    end;
    P := Data + Cardinal(Time * (W + 1));
    for K := 0 to Typ - 1 do
      TzOffs[K] := LongInt(TzBE(P + Cardinal(K * 6), 4));
    { Fusszeile: "\n" Regel "\n" (ab Version 2) }
    TzHasRule := False;
    if (W = 8) and (Footer < Buf + Size) and (LxPByte(Ptr(0, Footer))^ = 10) then
    begin
      Rule := '';
      P := Footer + 1;
      while (P < Buf + Size) and (LxPByte(Ptr(0, P))^ <> 10) and (Length(Rule) < 255) do
      begin
        Rule := Rule + Chr(LxPByte(Ptr(0, P))^);
        Inc(P)
      end;
      if Rule <> '' then
        TzHasRule := TzParseRule(Rule, TzR)
    end;
    TzLoad := True
  end;
  FreeMem(BufP, Size)
end;

{ Zone aus TZif (Name unter /usr/share/zoneinfo, wenn ohne "/" am Anfang) }
function TzFile(Name: string): Boolean;
var
  Ok: Boolean;
begin
  if (Name <> '') and (Name[1] <> '/') then
    Name := TzZoneDir + Name;
  Ok := TzLoad(Name);
  if Ok then
    TzState := 3;
  TzFile := Ok
end;

{ Wert der Umgebungsvariablen Name (genau so geschrieben); False ohne }
function TzEnv(const Name: string; var Value: string): Boolean;
var
  I: Integer;
  S: string;
begin
  TzEnv := False;
  for I := 1 to _EnvCount do
  begin
    S := _EnvStr(I);
    if (Length(S) > Length(Name)) and (S[Length(Name) + 1] = '=') and
      (Copy(S, 1, Length(Name)) = Name) then
    begin
      Value := Copy(S, Length(Name) + 2, 255);
      TzEnv := True;
      Exit
    end
  end
end;

procedure TzInit;
var
  V: string;
  M: LongInt;
  I: Integer;
  Neg, Ok: Boolean;
begin
  TzState := 1;
  TzFixed := 0;
  if TzEnv('UTC_OFFSET_MIN', V) and (V <> '') then
  begin
    I := 1;
    Neg := V[1] = '-';
    if (V[1] = '-') or (V[1] = '+') then
      I := 2;
    M := 0;
    Ok := I <= Length(V);
    while Ok and (I <= Length(V)) do
    begin
      Ok := (V[I] >= '0') and (V[I] <= '9') and (M < 100000);
      M := M * 10 + Ord(V[I]) - Ord('0');
      Inc(I)
    end;
    if Ok then
    begin
      if Neg then
        M := -M;
      TzFixed := M * 60;
      Exit
    end
  end;
  if TzEnv('TZ', V) then
  begin
    if V = '' then
      Exit;
    if V[1] = ':' then
    begin
      if TzFile(Copy(V, 2, 255)) then;
      Exit
    end;
    if TzParseRule(V, TzR) then
    begin
      TzState := 2;
      Exit
    end;
    if TzFile(V) then;
    Exit
  end;
  if TzFile('/etc/localtime') then;
end;

function _TzOffsetAt(UnixSec: Int64): LongInt;
var
  Lo, Hi, Mid: LongInt;
  O: LongInt;
begin
  if TzState = 0 then
    TzInit;
  case TzState of
    2: O := TzRuleOffset(TzR, UnixSec);
    3:
      if (TzCount = 0) or (UnixSec < TzTimes^[0]) then
      begin
        if (TzCount = 0) and TzHasRule then
          O := TzRuleOffset(TzR, UnixSec)
        else
          O := TzOffs[0]
      end
      else if (UnixSec >= TzTimes^[TzCount - 1]) and TzHasRule then
        O := TzRuleOffset(TzR, UnixSec)
      else
      begin
        { letzter Uebergang <= UnixSec }
        Lo := 0;
        Hi := TzCount;
        while Hi - Lo > 1 do
        begin
          Mid := (Lo + Hi) div 2;
          if TzTimes^[Mid] <= UnixSec then
            Lo := Mid
          else
            Hi := Mid
        end;
        O := TzOffs[TzIdx^[Lo]]
      end
  else
    O := TzFixed
  end;
  _TzOffsetAt := O div 60
end;
